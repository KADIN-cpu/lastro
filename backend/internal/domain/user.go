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

// UserStatus tracks the access-approval workflow. Self-registered and
// first-time SSO users start as pending until a manager reviews them.
type UserStatus string

const (
	StatusPending  UserStatus = "pending"
	StatusActive   UserStatus = "active"
	StatusRejected UserStatus = "rejected"
)

// AuthProvider is where the user's identity comes from.
type AuthProvider string

const (
	ProviderLocal AuthProvider = "local" // e-mail + password stored here
	ProviderLDAP  AuthProvider = "ldap"  // Active Directory / LDAP bind
	ProviderEntra AuthProvider = "entra" // Microsoft Entra ID (OIDC)
)

type User struct {
	ID           int64        `json:"id"`
	Name         string       `json:"name"`
	Email        string       `json:"email"`
	Role         Role         `json:"role"`
	Active       bool         `json:"active"`
	Status       UserStatus   `json:"status"`
	Provider     AuthProvider `json:"provider"`
	AccessNote   string       `json:"access_note"`
	ReviewedAt   *time.Time   `json:"reviewed_at"`
	PasswordHash string       `json:"-"`
	ExternalID   string       `json:"-"`
	CreatedAt    time.Time    `json:"created_at"`
}

// CanSignIn reports why a user with valid credentials still cannot enter.
func (u User) CanSignIn() error {
	switch {
	case u.Status == StatusPending:
		return ErrPendingApproval
	case u.Status != StatusActive, !u.Active:
		return ErrAccessDenied
	}
	return nil
}

// RegisterInput is the public "request access" form.
type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Note     string `json:"note"`
}

func (in *RegisterInput) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Note = strings.TrimSpace(in.Note)
}

func (in RegisterInput) Validate() error {
	v := validator{}
	v.check(len(in.Name) >= 2 && len(in.Name) <= 120, "name", "informe o nome completo")
	_, err := mail.ParseAddress(in.Email)
	v.check(in.Email != "" && err == nil, "email", "e-mail inválido")
	v.check(len(in.Password) >= 8 && len(in.Password) <= 72, "password", "a senha precisa ter entre 8 e 72 caracteres")
	v.check(len(in.Note) <= 280, "note", "use no máximo 280 caracteres")
	return v.err()
}

// ReviewInput is the decision on an access request.
type ReviewInput struct {
	Approve bool `json:"approve"`
	Role    Role `json:"role"`
}

func (in ReviewInput) Validate() error {
	v := validator{}
	if in.Approve {
		v.check(in.Role.Valid(), "role", "escolha o perfil de acesso")
	}
	return v.err()
}

// CanGrant says whether actor may give role to someone. Managers approve
// requests, but only administrators can create other administrators.
func CanGrant(actor, role Role) bool {
	if role == RoleAdmin {
		return actor == RoleAdmin
	}
	return actor.AtLeast(RoleManager)
}

// ExternalIdentity is what a directory (AD, Entra ID) tells us about a user
// after it has verified their credentials.
type ExternalIdentity struct {
	Provider   AuthProvider
	ExternalID string
	Name       string
	Email      string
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
