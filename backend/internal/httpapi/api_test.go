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
	created  []domain.ProductInput
	movement domain.MovementInput
	moveErr  error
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
	store := &fakeStore{users: map[string]domain.User{
		"gestor@lastro.dev":  {ID: 2, Name: "Gestor", Email: "gestor@lastro.dev", Role: domain.RoleManager, Active: true, PasswordHash: hash},
		"inativo@lastro.dev": {ID: 3, Name: "Ex", Email: "inativo@lastro.dev", Role: domain.RoleAdmin, Active: false, PasswordHash: hash},
	}}
	tokens := auth.NewTokens("test-secret-test-secret-test-secret", time.Hour)
	return store, tokens, New(store, tokens, Options{AllowedOrigins: []string{"http://localhost:5173"}, LoginLimit: 3})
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
		{"usuário inativo", `{"email":"inativo@lastro.dev","password":"senha-segura"}`, http.StatusUnauthorized},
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
	for i := 0; i < 4; i++ {
		last = do(t, h, http.MethodPost, "/api/v1/auth/login", "", `{"email":"a@b.c","password":"x"}`).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("4ª tentativa deveria ser bloqueada, got %d", last)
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
