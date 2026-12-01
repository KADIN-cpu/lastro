package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"lastro/internal/auth"
	"lastro/internal/domain"
)

// ---- sign-in options ----

type providersResponse struct {
	Password     bool          `json:"password"`
	Registration bool          `json:"registration"`
	LDAP         ldapProvider  `json:"ldap"`
	Entra        entraProvider `json:"entra"`
}

type ldapProvider struct {
	Enabled bool   `json:"enabled"`
	Label   string `json:"label"`
}

type entraProvider struct {
	Enabled bool `json:"enabled"`
}

// providers tells the login screen which sign-in methods are configured.
func (a *API) providers(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, providersResponse{
		Password:     true,
		Registration: true,
		LDAP:         ldapProvider{Enabled: a.directory != nil, Label: a.ldapLabel},
		Entra:        entraProvider{Enabled: a.entra != nil},
	})
}

// ---- self-service request ----

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var in domain.RegisterInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		fail(w, r, err)
		return
	}
	if _, err := a.store.RegisterUser(r.Context(), in, hash); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			err = fieldErr("email", "já existe uma conta ou solicitação com este e-mail")
		}
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"status":  string(domain.StatusPending),
		"message": "Solicitação enviada. Você poderá entrar assim que o responsável aprovar.",
	})
}

// ---- Active Directory / LDAP ----

type ldapLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *API) loginLDAP(w http.ResponseWriter, r *http.Request) {
	if a.directory == nil {
		writeError(w, http.StatusNotFound, "not_configured", "Login pelo AD não está configurado.")
		return
	}
	var req ldapLoginRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	identity, err := a.directory.Authenticate(r.Context(), req.Username, req.Password)
	if errors.Is(err, auth.ErrDirectoryUnavailable) {
		slog.WarnContext(r.Context(), "ldap unavailable", "err", err, "request_id", requestID(r))
		writeError(w, http.StatusServiceUnavailable, "directory_unavailable",
			"Não foi possível falar com o servidor do AD. Tente novamente em instantes.")
		return
	}
	if errors.Is(err, domain.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "Usuário ou senha da rede inválidos.")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}

	user, token, err := a.signInExternal(r, identity)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{Token: token.value, ExpiresAt: token.exp, User: user})
}

// ---- Microsoft Entra ID ----

func (a *API) entraLogin(w http.ResponseWriter, r *http.Request) {
	if a.entra == nil {
		writeError(w, http.StatusNotFound, "not_configured", "Login com Microsoft não está configurado.")
		return
	}
	target, cookie := a.entra.AuthURL()
	http.SetCookie(w, cookie)
	http.Redirect(w, r, target, http.StatusFound)
}

// entraCallback finishes the Microsoft flow and hands the session to the
// web app through the URL fragment, which browsers never send to servers
// or write to access logs.
func (a *API) entraCallback(w http.ResponseWriter, r *http.Request) {
	if a.entra == nil {
		writeError(w, http.StatusNotFound, "not_configured", "Login com Microsoft não está configurado.")
		return
	}
	http.SetCookie(w, a.entra.ClearCookie())
	back := a.appURL + "/login/sso"

	identity, err := a.entra.Exchange(r.Context(), r)
	if err != nil {
		slog.WarnContext(r.Context(), "entra sign-in failed", "err", err, "request_id", requestID(r))
		http.Redirect(w, r, back+"?error=failed", http.StatusFound)
		return
	}
	_, token, err := a.signInExternal(r, identity)
	switch {
	case errors.Is(err, domain.ErrPendingApproval):
		http.Redirect(w, r, back+"?error=pending", http.StatusFound)
	case errors.Is(err, domain.ErrAccessDenied):
		http.Redirect(w, r, back+"?error=denied", http.StatusFound)
	case errors.Is(err, domain.ErrConflict):
		http.Redirect(w, r, back+"?error=conflict", http.StatusFound)
	case err != nil:
		slog.ErrorContext(r.Context(), "entra sign-in", "err", err, "request_id", requestID(r))
		http.Redirect(w, r, back+"?error=failed", http.StatusFound)
	default:
		http.Redirect(w, r, back+"#token="+url.QueryEscape(token.value), http.StatusFound)
	}
}

type issuedToken struct {
	value string
	exp   time.Time
}

// signInExternal links a verified directory identity to a local account.
// First-time users become pending requests and get ErrPendingApproval.
func (a *API) signInExternal(r *http.Request, id domain.ExternalIdentity) (domain.User, issuedToken, error) {
	user, err := a.store.FindOrRequestExternal(r.Context(), id)
	if errors.Is(err, domain.ErrConflict) {
		return user, issuedToken{}, fieldErr("email",
			"já existe uma conta com o e-mail "+id.Email+"; peça ao administrador para unificar")
	}
	if err != nil {
		return user, issuedToken{}, err
	}
	if err := user.CanSignIn(); err != nil {
		return user, issuedToken{}, err
	}
	value, exp, err := a.tokens.Issue(user)
	return user, issuedToken{value: value, exp: exp}, err
}

// ---- approval queue ----

func (a *API) listAccessRequests(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListAccessRequests(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listBody[domain.User]{Data: users})
}

func (a *API) reviewAccess(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var in domain.ReviewInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	actor := claimsFrom(r.Context())
	if in.Approve && !domain.CanGrant(actor.Role, in.Role) {
		fail(w, r, fieldErr("role", "só um administrador pode conceder o perfil de administrador"))
		return
	}
	user, err := a.store.ReviewAccess(r.Context(), actor.UserID(), id, in)
	if errors.Is(err, domain.ErrInvalidTransition) {
		err = &domain.ValidationError{Fields: map[string]string{"id": "esta solicitação já foi analisada"}}
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
