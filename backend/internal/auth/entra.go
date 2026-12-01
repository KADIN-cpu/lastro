package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"lastro/internal/domain"
)

// EntraConfig holds the app registration from the Azure portal
// (Microsoft Entra ID > App registrations).
type EntraConfig struct {
	TenantID     string // directory (tenant) id, or "organizations"
	ClientID     string
	ClientSecret string
	RedirectURL  string // must match the one registered in Azure
	Authority    string // defaults to https://login.microsoftonline.com
}

func (c EntraConfig) Enabled() bool {
	return c.TenantID != "" && c.ClientID != "" && c.ClientSecret != "" && c.RedirectURL != ""
}

// Entra implements the OpenID Connect authorization code flow against
// Microsoft Entra ID using only the standard library.
type Entra struct {
	cfg    EntraConfig
	key    []byte // signs the state cookie
	client *http.Client
	now    func() time.Time
}

const stateCookie = "lastro_oidc"

var ErrSSOFailed = errors.New("não foi possível concluir o login com a Microsoft")

func NewEntra(cfg EntraConfig, signingKey string) *Entra {
	if cfg.Authority == "" {
		cfg.Authority = "https://login.microsoftonline.com"
	}
	cfg.Authority = strings.TrimRight(cfg.Authority, "/")
	return &Entra{
		cfg:    cfg,
		key:    []byte("entra-state:" + signingKey),
		client: &http.Client{Timeout: 10 * time.Second},
		now:    time.Now,
	}
}

func (e *Entra) endpoint(path string) string {
	return fmt.Sprintf("%s/%s/oauth2/v2.0/%s", e.cfg.Authority, url.PathEscape(e.cfg.TenantID), path)
}

// AuthURL builds the Microsoft sign-in URL and a short-lived cookie that
// ties the callback to this browser (CSRF state + replay-protection nonce).
func (e *Entra) AuthURL() (string, *http.Cookie) {
	state, nonce := randomToken(), randomToken()
	exp := e.now().Add(10 * time.Minute)

	q := url.Values{
		"client_id":     {e.cfg.ClientID},
		"response_type": {"code"},
		"redirect_uri":  {e.cfg.RedirectURL},
		"response_mode": {"query"},
		"scope":         {"openid profile email"},
		"state":         {state},
		"nonce":         {nonce},
	}
	payload := state + "." + nonce + "." + strconv.FormatInt(exp.Unix(), 10)
	cookie := &http.Cookie{
		Name:     stateCookie,
		Value:    payload + "." + e.sign(payload),
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		Secure:   strings.HasPrefix(e.cfg.RedirectURL, "https://"),
		SameSite: http.SameSiteLaxMode,
	}
	return e.endpoint("authorize") + "?" + q.Encode(), cookie
}

// ClearCookie removes the state cookie once the callback is handled.
func (e *Entra) ClearCookie() *http.Cookie {
	return &http.Cookie{Name: stateCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true}
}

// Exchange validates the callback and trades the code for an ID token.
func (e *Entra) Exchange(ctx context.Context, r *http.Request) (domain.ExternalIdentity, error) {
	q := r.URL.Query()
	if q.Get("error") != "" {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: %s", ErrSSOFailed, q.Get("error"))
	}
	c, err := r.Cookie(stateCookie)
	if err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: state cookie missing", ErrSSOFailed)
	}
	state, nonce, ok := e.verifyState(c.Value)
	if !ok || !hmac.Equal([]byte(state), []byte(q.Get("state"))) {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: state mismatch", ErrSSOFailed)
	}

	form := url.Values{
		"client_id":     {e.cfg.ClientID},
		"client_secret": {e.cfg.ClientSecret},
		"grant_type":    {"authorization_code"},
		"code":          {q.Get("code")},
		"redirect_uri":  {e.cfg.RedirectURL},
		"scope":         {"openid profile email"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint("token"), strings.NewReader(form.Encode()))
	if err != nil {
		return domain.ExternalIdentity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := e.client.Do(req)
	if err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: token request: %v", ErrSSOFailed, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: token endpoint returned %d", ErrSSOFailed, res.StatusCode)
	}
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.IDToken == "" {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: no id_token", ErrSSOFailed)
	}
	return e.identityFromIDToken(tok.IDToken, nonce)
}

type idTokenClaims struct {
	Iss               string `json:"iss"`
	Aud               string `json:"aud"`
	Exp               int64  `json:"exp"`
	Nonce             string `json:"nonce"`
	Tid               string `json:"tid"`
	Oid               string `json:"oid"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	PreferredUsername string `json:"preferred_username"`
}

// identityFromIDToken checks the claims that matter. The token came straight
// from Microsoft's token endpoint over TLS in exchange for our client secret,
// which OpenID Connect Core (3.1.3.7) accepts in place of verifying the
// signature; issuer, audience, expiry and nonce are still enforced here.
func (e *Entra) identityFromIDToken(raw, nonce string) (domain.ExternalIdentity, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: malformed id_token", ErrSSOFailed)
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: malformed id_token", ErrSSOFailed)
	}
	var c idTokenClaims
	if err := json.Unmarshal(payload, &c); err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: malformed claims", ErrSSOFailed)
	}

	multiTenant := slices.Contains([]string{"common", "organizations"}, e.cfg.TenantID)
	switch {
	case c.Aud != e.cfg.ClientID:
		return domain.ExternalIdentity{}, fmt.Errorf("%w: wrong audience", ErrSSOFailed)
	case c.Tid == "" || (!multiTenant && c.Tid != e.cfg.TenantID):
		return domain.ExternalIdentity{}, fmt.Errorf("%w: wrong tenant", ErrSSOFailed)
	case c.Iss != fmt.Sprintf("%s/%s/v2.0", e.cfg.Authority, c.Tid):
		return domain.ExternalIdentity{}, fmt.Errorf("%w: wrong issuer", ErrSSOFailed)
	case e.now().Unix() >= c.Exp:
		return domain.ExternalIdentity{}, fmt.Errorf("%w: expired id_token", ErrSSOFailed)
	case c.Nonce == "" || !hmac.Equal([]byte(c.Nonce), []byte(nonce)):
		return domain.ExternalIdentity{}, fmt.Errorf("%w: nonce mismatch", ErrSSOFailed)
	case c.Oid == "":
		return domain.ExternalIdentity{}, fmt.Errorf("%w: missing oid", ErrSSOFailed)
	}

	email := strings.ToLower(c.Email)
	if email == "" {
		email = strings.ToLower(c.PreferredUsername)
	}
	name := c.Name
	if name == "" {
		name = email
	}
	return domain.ExternalIdentity{
		Provider:   domain.ProviderEntra,
		ExternalID: c.Tid + ":" + c.Oid, // stable per user and tenant
		Name:       name,
		Email:      email,
	}, nil
}

func (e *Entra) sign(payload string) string {
	m := hmac.New(sha256.New, e.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (e *Entra) verifyState(value string) (state, nonce string, ok bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 4 {
		return "", "", false
	}
	payload := strings.Join(parts[:3], ".")
	if !hmac.Equal([]byte(e.sign(payload)), []byte(parts[3])) {
		return "", "", false
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || e.now().Unix() > exp {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func randomToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
