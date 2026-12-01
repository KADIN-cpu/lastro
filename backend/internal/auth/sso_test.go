package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"lastro/internal/domain"
)

func TestNormalizeUsername(t *testing.T) {
	for in, want := range map[string]string{
		"Maria.Silva":            "maria.silva",
		`EMPRESA\maria.silva`:    "maria.silva",
		"maria.silva@empresa.lo": "maria.silva",
		"  joao ":                "joao",
	} {
		if got := normalizeUsername(in); got != want {
			t.Errorf("normalizeUsername(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIdentityFromEntry(t *testing.T) {
	ad := identityFromEntry("maria", "empresa.com", entryAttrs{
		guid: []byte{0xde, 0xad, 0xbe, 0xef}, displayName: "Maria Silva", upn: "Maria@Empresa.local",
	})
	if ad.ExternalID != "guid:deadbeef" || ad.Name != "Maria Silva" || ad.Email != "maria@empresa.local" {
		t.Fatalf("AD entry: %+v", ad)
	}
	bare := identityFromEntry("ana.souza", "", entryAttrs{upn: "ana.souza@lastro.dev"})
	if bare.Name != "Ana Souza" || bare.Email != "ana.souza@lastro.dev" || bare.ExternalID != "uid:ana.souza" {
		t.Fatalf("bind direto sem atributos: %+v", bare)
	}
	plain := identityFromEntry("joao", "empresa.com", entryAttrs{givenName: "João", sn: "Lima"})
	if plain.ExternalID != "uid:joao" || plain.Name != "João Lima" || plain.Email != "joao@empresa.com" {
		t.Fatalf("LDAP entry: %+v", plain)
	}
}

func TestLDAPRejectsEmptyPassword(t *testing.T) {
	d := NewLDAPDirectory(LDAPConfig{URL: "ldap://unused", BaseDN: "dc=x"})
	if _, err := d.Authenticate(context.Background(), "maria", ""); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("senha vazia deveria ser recusada antes do bind, got %v", err)
	}
}

// fakeIdP plays Microsoft's token endpoint.
func fakeIdP(t *testing.T, claims func(nonce string) map[string]any) (*httptest.Server, *string) {
	t.Helper()
	var nonce string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/oauth2/v2.0/token") || r.FormValue("code") != "good-code" ||
			r.FormValue("client_secret") != "s3cret" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		payload, _ := json.Marshal(claims(nonce))
		idToken := "eyJhbGciOiJub25lIn0." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": idToken})
	}))
	t.Cleanup(srv.Close)
	return srv, &nonce
}

func startFlow(t *testing.T, e *Entra) (state string, cookie *http.Cookie, nonce string) {
	t.Helper()
	authURL, cookie := e.AuthURL()
	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("client_id") != "app-id" || q.Get("redirect_uri") != "http://localhost:3000/cb" {
		t.Fatalf("authorize URL incompleta: %s", authURL)
	}
	return q.Get("state"), cookie, q.Get("nonce")
}

func callback(state, code string, cookie *http.Cookie) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/cb?code="+code+"&state="+url.QueryEscape(state), nil)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	return r
}

func TestEntraExchange(t *testing.T) {
	const tenant = "11111111-2222-3333-4444-555555555555"
	var srv *httptest.Server
	srv, nonceRef := fakeIdP(t, func(nonce string) map[string]any {
		return map[string]any{
			"iss": srv.URL + "/" + tenant + "/v2.0", "aud": "app-id", "tid": tenant, "oid": "user-oid",
			"exp": time.Now().Add(time.Hour).Unix(), "nonce": nonce,
			"name": "Maria Silva", "preferred_username": "Maria@Empresa.com",
		}
	})
	e := NewEntra(EntraConfig{TenantID: tenant, ClientID: "app-id", ClientSecret: "s3cret",
		RedirectURL: "http://localhost:3000/cb", Authority: srv.URL}, "jwt-secret")

	state, cookie, nonce := startFlow(t, e)
	*nonceRef = nonce

	id, err := e.Exchange(context.Background(), callback(state, "good-code", cookie))
	if err != nil {
		t.Fatal(err)
	}
	if id.Provider != domain.ProviderEntra || id.ExternalID != tenant+":user-oid" || id.Email != "maria@empresa.com" {
		t.Fatalf("identidade inesperada: %+v", id)
	}

	if _, err := e.Exchange(context.Background(), callback("outro-state", "good-code", cookie)); err == nil {
		t.Fatal("state diferente deveria falhar (CSRF)")
	}
	if _, err := e.Exchange(context.Background(), callback(state, "good-code", nil)); err == nil {
		t.Fatal("callback sem cookie deveria falhar")
	}

	*nonceRef = "nonce-de-outro-login"
	if _, err := e.Exchange(context.Background(), callback(state, "good-code", cookie)); err == nil {
		t.Fatal("nonce diferente deveria falhar (replay)")
	}
}

func TestEntraRejectsForeignTokens(t *testing.T) {
	const tenant = "tenant-a"
	cases := map[string]func(base map[string]any){
		"outro app": func(c map[string]any) { c["aud"] = "outro-app" },
		"outro tenant": func(c map[string]any) {
			c["tid"] = "tenant-b"
			c["iss"] = strings.Replace(c["iss"].(string), tenant, "tenant-b", 1)
		},
		"expirado": func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			var srv *httptest.Server
			srv, nonceRef := fakeIdP(t, func(nonce string) map[string]any {
				c := map[string]any{"iss": srv.URL + "/" + tenant + "/v2.0", "aud": "app-id", "tid": tenant,
					"oid": "x", "exp": time.Now().Add(time.Hour).Unix(), "nonce": nonce}
				mutate(c)
				return c
			})
			e := NewEntra(EntraConfig{TenantID: tenant, ClientID: "app-id", ClientSecret: "s3cret",
				RedirectURL: "http://localhost:3000/cb", Authority: srv.URL}, "jwt-secret")
			state, cookie, nonce := startFlow(t, e)
			*nonceRef = nonce
			if _, err := e.Exchange(context.Background(), callback(state, "good-code", cookie)); !errors.Is(err, ErrSSOFailed) {
				t.Fatalf("esperava ErrSSOFailed, got %v", err)
			}
		})
	}
}
