package domain

import (
	"net/mail"
	"strings"
	"time"
)

type Role string

const (
	RoleOperator Role = "operator"
	RoleManager  Role = "manager"
	RoleAdmin    Role = "admin"
)

var roleRank = map[Role]int{RoleOperator: 1, RoleManager: 2, RoleAdmin: 3}

func (r Role) Valid() bool { return roleRank[r] > 0 }

// AtLeast reports whether r has the same or more privileges than min.
// Roles are hierarchical: admin > manager > operator.
func (r Role) AtLeast(min Role) bool {
	return roleRank[r] >= roleRank[min] && roleRank[r] > 0
}

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Role         Role      `json:"role"`
	Active       bool      `json:"active"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type UserInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     Role   `json:"role"`
}

func (in *UserInput) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
}

func (in UserInput) Validate() error {
	v := validator{}
	v.check(len(in.Name) >= 2, "name", "informe o nome")
	_, err := mail.ParseAddress(in.Email)
	v.check(in.Email != "" && err == nil, "email", "e-mail inválido")
	v.check(len(in.Password) >= 8, "password", "a senha precisa de ao menos 8 caracteres")
	v.check(in.Role.Valid(), "role", "perfil inválido")
	return v.err()
}

type UserPatch struct {
	Role   *Role `json:"role"`
	Active *bool `json:"active"`
}

func (p UserPatch) Validate() error {
	v := validator{}
	if p.Role != nil {
		v.check(p.Role.Valid(), "role", "perfil inválido")
	}
	return v.err()
}
