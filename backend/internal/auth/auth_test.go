package auth

import (
	"testing"
	"time"

	"lastro/internal/domain"
)

func TestTokenRoundTrip(t *testing.T) {
	tokens := NewTokens("test-secret-test-secret-test-secret", time.Hour)
	raw, exp, err := tokens.Issue(domain.User{ID: 42, Name: "Joana", Role: domain.RoleManager})
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(exp) <= 0 {
		t.Fatal("token já nasce expirado")
	}
	claims, err := tokens.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID() != 42 || claims.Role != domain.RoleManager || claims.Name != "Joana" {
		t.Fatalf("claims inesperadas: %+v", claims)
	}
}

func TestTokenRejected(t *testing.T) {
	tokens := NewTokens("test-secret-test-secret-test-secret", time.Hour)
	raw, _, _ := tokens.Issue(domain.User{ID: 1, Role: domain.RoleOperator})

	other := NewTokens("another-secret-another-secret-xx", time.Hour)
	if _, err := other.Parse(raw); err == nil {
		t.Fatal("token assinado com outra chave foi aceito")
	}

	tokens.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := tokens.Parse(raw); err == nil {
		t.Fatal("token expirado foi aceito")
	}

	if _, err := tokens.Parse("nao.e.um.token"); err == nil {
		t.Fatal("token malformado foi aceito")
	}
}

func TestPassword(t *testing.T) {
	hash, err := HashPassword("correta-horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "correta-horse") || CheckPassword(hash, "errada") {
		t.Fatal("verificação de senha incorreta")
	}
}
