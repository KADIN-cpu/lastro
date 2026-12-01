package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"lastro/internal/auth"
	"lastro/internal/domain"
)

// fakeStore embeds the interface so each test only implements what it hits;
// calling anything else panics, which makes unexpected calls obvious.
type fakeStore struct {
	Store
	users    map[string]domain.User
	external map[string]domain.User
	reviewed []domain.ReviewInput
	created  []domain.ProductInput
	movement domain.MovementInput
	moveErr  error
}

func (f *fakeStore) RegisterUser(_ context.Context, in domain.RegisterInput, hash string) (domain.User, error) {
	if _, ok := f.users[in.Email]; ok {
		return domain.User{}, domain.ErrConflict
	}
	u := domain.User{ID: 50, Name: in.Name, Email: in.Email, Status: domain.StatusPending, Provider: domain.ProviderLocal, PasswordHash: hash}
	f.users[in.Email] = u
	return u, nil
}

func (f *fakeStore) FindOrRequestExternal(_ context.Context, id domain.ExternalIdentity) (domain.User, error) {
	if u, ok := f.external[id.ExternalID]; ok {
		return u, nil
	}
	u := domain.User{ID: 60, Name: id.Name, Email: id.Email, Role: domain.RoleOperator, Active: true,
		Status: domain.StatusPending, Provider: id.Provider, ExternalID: id.ExternalID}
	f.external[id.ExternalID] = u
	return u, nil
}

func (f *fakeStore) ReviewAccess(_ context.Context, _, id int64, in domain.ReviewInput) (domain.User, error) {
	f.reviewed = append(f.reviewed, in)
	return domain.User{ID: id, Status: domain.StatusActive, Role: in.Role}, nil
}

// fakeDirectory accepts one AD account.
type fakeDirectory struct{}

func (fakeDirectory) Authenticate(_ context.Context, username, password string) (domain.ExternalIdentity, error) {
	if username == "ana.souza" && password == "Lastro@2026" {
		return domain.ExternalIdentity{Provider: domain.ProviderLDAP, ExternalID: "uid:ana.souza", Name: "Ana Souza", Email: "ana.souza@lastro.dev"}, nil
	}
	if username == "fora.do.ar" {
		return domain.ExternalIdentity{}, auth.ErrDirectoryUnavailable
	}
	return domain.ExternalIdentity{}, domain.ErrInvalidCredentials
}

func (f *fakeStore) UserByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := f.users[email]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) CreateProduct(_ context.Context, _ int64, in domain.ProductInput) (domain.Product, error) {
	f.created = append(f.created, in)
	return domain.Product{ID: 1, SKU: in.SKU, Name: in.Name}, nil
}

func (f *fakeStore) RecordMovement(_ context.Context, _ int64, in domain.MovementInput) (domain.Movement, error) {
	f.movement = in
	return domain.Movement{ID: 9}, f.moveErr
}

func newTestAPI(t *testing.T) (*fakeStore, *auth.Tokens, http.Handler) {
	t.Helper()
	hash, err := auth.HashPassword("senha-segura")
	if err != nil {
		t.Fatal(err)
	}
	active := domain.StatusActive
	store := &fakeStore{
		users: map[string]domain.User{
			"gestor@lastro.dev":   {ID: 2, Name: "Gestor", Email: "gestor@lastro.dev", Role: domain.RoleManager, Active: true, Status: active, PasswordHash: hash},
			"inativo@lastro.dev":  {ID: 3, Name: "Ex", Email: "inativo@lastro.dev", Role: domain.RoleAdmin, Active: false, Status: active, PasswordHash: hash},
			"pendente@lastro.dev": {ID: 4, Name: "Novo", Email: "pendente@lastro.dev", Role: domain.RoleOperator, Active: true, Status: domain.StatusPending, PasswordHash: hash},
			"recusado@lastro.dev": {ID: 5, Name: "Não", Email: "recusado@lastro.dev", Role: domain.RoleOperator, Active: true, Status: domain.StatusRejected, PasswordHash: hash},
		},
		external: map[string]domain.User{},
	}
	tokens := auth.NewTokens("test-secret-test-secret-test-secret", time.Hour)
	return store, tokens, New(store, tokens, Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		LoginLimit:     20,
		Directory:      fakeDirectory{},
		LDAPLabel:      "LASTRO",
	})
}

func do(t *testing.T, h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func tokenFor(t *testing.T, tokens *auth.Tokens, role domain.Role) string {
	t.Helper()
	raw, _, err := tokens.Issue(domain.User{ID: 7, Name: "Teste", Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestLogin(t *testing.T) {
	_, _, h := newTestAPI(t)

	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"credenciais corretas", `{"email":" Gestor@Lastro.dev ","password":"senha-segura"}`, http.StatusOK},
		{"senha errada", `{"email":"gestor@lastro.dev","password":"x"}`, http.StatusUnauthorized},
		{"usuário bloqueado", `{"email":"inativo@lastro.dev","password":"senha-segura"}`, http.StatusForbidden},
		{"aguardando aprovação", `{"email":"pendente@lastro.dev","password":"senha-segura"}`, http.StatusForbidden},
		{"acesso recusado", `{"email":"recusado@lastro.dev","password":"senha-segura"}`, http.StatusForbidden},
		{"pendente com senha errada não revela status", `{"email":"pendente@lastro.dev","password":"x"}`, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/api/v1/auth/login", "", tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tt.status, rec.Body)
			}
			if tt.status == http.StatusOK {
				var resp loginResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || resp.Token == "" {
					t.Fatalf("resposta sem token: %v", err)
				}
				if strings.Contains(rec.Body.String(), "password_hash") {
					t.Fatal("hash da senha vazou na resposta")
				}
			}
		})
	}
}

func TestLoginRateLimit(t *testing.T) {
	_, _, h := newTestAPI(t)
	var last int
	for i := 0; i < 21; i++ {
		last = do(t, h, http.MethodPost, "/api/v1/auth/login", "", `{"email":"a@b.c","password":"x"}`).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("21ª tentativa deveria ser bloqueada, got %d", last)
	}
}

func TestProtectedRoutes(t *testing.T) {
	store, tokens, h := newTestAPI(t)
	body := `{"sku":"abc-123","name":"Luva","category":"EPI","unit":"cx","min_stock":5,"cost_cents":3890}`

	if rec := do(t, h, http.MethodPost, "/api/v1/products", "", body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token: status %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, "/api/v1/products", "token-falso", body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token falso: status %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, "/api/v1/products", tokenFor(t, tokens, domain.RoleOperator), body); rec.Code != http.StatusForbidden {
		t.Fatalf("operador criando produto: status %d", rec.Code)
	}
	rec := do(t, h, http.MethodPost, "/api/v1/products", tokenFor(t, tokens, domain.RoleManager), body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("gestor criando produto: status %d (%s)", rec.Code, rec.Body)
	}
	if got := store.created[0]; got.SKU != "ABC-123" || got.Unit != "CX" {
		t.Fatalf("entrada não normalizada: %+v", got)
	}
}

func TestValidationErrorShape(t *testing.T) {
	_, tokens, h := newTestAPI(t)
	rec := do(t, h, http.MethodPost, "/api/v1/products", tokenFor(t, tokens, domain.RoleAdmin), `{"sku":"!","unit":"XX"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", rec.Code)
	}
	var body errorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"sku", "name", "category", "unit"} {
		if body.Error.Fields[f] == "" {
			t.Errorf("faltou mensagem para %q: %v", f, body.Error.Fields)
		}
	}
}

func TestMovementInsufficientStock(t *testing.T) {
	store, tokens, h := newTestAPI(t)
	store.moveErr = domain.ErrInsufficientStock
	rec := do(t, h, http.MethodPost, "/api/v1/movements", tokenFor(t, tokens, domain.RoleOperator),
		`{"product_id":4,"type":"out","quantity":50}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "saldo") {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body)
	}
	if store.movement.ProductID != 4 || store.movement.Type != domain.MovementOut {
		t.Fatalf("movimentação não chegou ao store: %+v", store.movement)
	}
}

func TestCORS(t *testing.T) {
	_, _, h := newTestAPI(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/products", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("preflight falhou: %d %v", rec.Code, rec.Header())
	}

	req.Header.Set("Origin", "https://site-malicioso.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("origem não autorizada recebeu CORS")
	}
}

func TestCentsBR(t *testing.T) {
	for in, want := range map[int64]string{0: "0,00", 5: "0,05", 123456: "1234,56", -990: "-9,90"} {
		if got := centsBR(in); got != want {
			t.Errorf("centsBR(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestRegisterCreatesPendingRequest(t *testing.T) {
	store, _, h := newTestAPI(t)
	rec := do(t, h, http.MethodPost, "/api/v1/auth/register", "",
		`{"name":"Bruno Azevedo","email":"Bruno@Lastro.dev","password":"segura123","note":"Almoxarifado filial 2"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	if u := store.users["bruno@lastro.dev"]; u.Status != domain.StatusPending {
		t.Fatalf("cadastro deveria ficar pendente: %+v", u)
	}
	// The new account cannot sign in yet.
	rec = do(t, h, http.MethodPost, "/api/v1/auth/login", "", `{"email":"bruno@lastro.dev","password":"segura123"}`)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "pending_approval") {
		t.Fatalf("login antes da aprovação: %d %s", rec.Code, rec.Body)
	}
	// Duplicate e-mail is reported on the field.
	rec = do(t, h, http.MethodPost, "/api/v1/auth/register", "",
		`{"name":"Outro","email":"gestor@lastro.dev","password":"segura123"}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"email"`) {
		t.Fatalf("e-mail duplicado: %d %s", rec.Code, rec.Body)
	}
}

func TestLDAPLogin(t *testing.T) {
	store, _, h := newTestAPI(t)

	rec := do(t, h, http.MethodPost, "/api/v1/auth/ldap", "", `{"username":"ana.souza","password":"errada"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("senha errada: %d", rec.Code)
	}

	rec = do(t, h, http.MethodPost, "/api/v1/auth/ldap", "", `{"username":"ana.souza","password":"Lastro@2026"}`)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "pending_approval") {
		t.Fatalf("primeiro acesso deveria virar solicitação: %d %s", rec.Code, rec.Body)
	}

	approved := store.external["uid:ana.souza"]
	approved.Status = domain.StatusActive
	store.external["uid:ana.souza"] = approved
	rec = do(t, h, http.MethodPost, "/api/v1/auth/ldap", "", `{"username":"ana.souza","password":"Lastro@2026"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"token"`) {
		t.Fatalf("depois de aprovado deveria entrar: %d %s", rec.Code, rec.Body)
	}

	rec = do(t, h, http.MethodPost, "/api/v1/auth/ldap", "", `{"username":"fora.do.ar","password":"x"}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("AD fora do ar: %d", rec.Code)
	}
}

func TestReviewAccessPermissions(t *testing.T) {
	store, tokens, h := newTestAPI(t)
	path := "/api/v1/access-requests/4/review"

	if rec := do(t, h, http.MethodPost, path, tokenFor(t, tokens, domain.RoleOperator), `{"approve":true,"role":"operator"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("estoquista aprovando: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, path, tokenFor(t, tokens, domain.RoleManager), `{"approve":true,"role":"admin"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("gestor concedendo admin: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, path, tokenFor(t, tokens, domain.RoleManager), `{"approve":true}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("aprovar sem perfil: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, path, tokenFor(t, tokens, domain.RoleManager), `{"approve":true,"role":"manager"}`); rec.Code != http.StatusOK {
		t.Fatalf("gestor aprovando: %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, h, http.MethodPost, path, tokenFor(t, tokens, domain.RoleAdmin), `{"approve":true,"role":"admin"}`); rec.Code != http.StatusOK {
		t.Fatalf("admin concedendo admin: %d", rec.Code)
	}
	if len(store.reviewed) != 2 {
		t.Fatalf("esperava 2 decisões gravadas, got %d", len(store.reviewed))
	}
}

func TestProviders(t *testing.T) {
	_, _, h := newTestAPI(t)
	rec := do(t, h, http.MethodGet, "/api/v1/auth/providers", "", "")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"ldap":{"enabled":true,"label":"LASTRO"}`) ||
		!strings.Contains(body, `"entra":{"enabled":false}`) {
		t.Fatalf("providers: %d %s", rec.Code, body)
	}
	if rec := do(t, h, http.MethodGet, "/api/v1/auth/entra/login", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("entra não configurado deveria dar 404, got %d", rec.Code)
	}
}
