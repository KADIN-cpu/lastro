package domain

import (
	"net/mail"
	"strings"
	"time"
)

type Supplier struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	CNPJ        string    `json:"cnpj"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	ContactName string    `json:"contact_name"`
	LeadDays    int       `json:"lead_days"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SupplierInput struct {
	Name        string `json:"name"`
	CNPJ        string `json:"cnpj"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	ContactName string `json:"contact_name"`
	LeadDays    int    `json:"lead_days"`
}

func (in *SupplierInput) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.CNPJ = OnlyDigits(in.CNPJ)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Phone = OnlyDigits(in.Phone)
	in.ContactName = strings.TrimSpace(in.ContactName)
}

func (in SupplierInput) Validate() error {
	v := validator{}
	v.check(len(in.Name) >= 2 && len(in.Name) <= 120, "name", "informe a razão social")
	v.check(ValidCNPJ(in.CNPJ), "cnpj", "CNPJ inválido")
	if in.Email != "" {
		_, err := mail.ParseAddress(in.Email)
		v.check(err == nil, "email", "e-mail inválido")
	}
	if in.Phone != "" {
		v.check(len(in.Phone) >= 10 && len(in.Phone) <= 11, "phone", "telefone com DDD, 10 ou 11 dígitos")
	}
	v.check(in.LeadDays >= 0 && in.LeadDays <= 365, "lead_days", "prazo entre 0 e 365 dias")
	return v.err()
}
