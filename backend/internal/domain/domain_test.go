package domain

import (
	"errors"
	"testing"
)

func TestValidCNPJ(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"11222333000181", true},
		{"11.222.333/0001-81", true},
		{"11222333000180", false}, // wrong second digit
		{"11222333000191", false}, // wrong first digit
		{"00000000000000", false},
		{"1122233300018", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := ValidCNPJ(OnlyDigits(tt.in)); got != tt.want {
			t.Errorf("ValidCNPJ(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestMovementDelta(t *testing.T) {
	tests := []struct {
		name    string
		in      MovementInput
		current int
		want    int
		wantErr error
	}{
		{"entrada soma", MovementInput{Type: MovementIn, Quantity: 5}, 10, 5, nil},
		{"saída subtrai", MovementInput{Type: MovementOut, Quantity: 4}, 10, -4, nil},
		{"saída zera", MovementInput{Type: MovementOut, Quantity: 10}, 10, -10, nil},
		{"saída maior que saldo", MovementInput{Type: MovementOut, Quantity: 11}, 10, 0, ErrInsufficientStock},
		{"ajuste para baixo", MovementInput{Type: MovementAdjust, Quantity: 7}, 10, -3, nil},
		{"ajuste para cima", MovementInput{Type: MovementAdjust, Quantity: 12}, 10, 2, nil},
		{"ajuste sem diferença", MovementInput{Type: MovementAdjust, Quantity: 10}, 10, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.Delta(tt.current)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("delta = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMovementValidate(t *testing.T) {
	in := MovementInput{ProductID: 1, Type: MovementAdjust, Quantity: 3}
	var verr *ValidationError
	if err := in.Validate(); !errors.As(err, &verr) || verr.Fields["reason"] == "" {
		t.Fatalf("ajuste sem motivo deveria falhar, got %v", err)
	}
	in.Reason = "contagem mensal"
	if err := in.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckTransition(t *testing.T) {
	tests := []struct {
		from, to OrderStatus
		actor    Role
		wantErr  error
	}{
		{OrderDraft, OrderSubmitted, RoleOperator, nil},
		{OrderSubmitted, OrderApproved, RoleOperator, ErrForbidden},
		{OrderSubmitted, OrderApproved, RoleManager, nil},
		{OrderSubmitted, OrderApproved, RoleAdmin, nil},
		{OrderApproved, OrderReceived, RoleOperator, nil},
		{OrderDraft, OrderReceived, RoleAdmin, ErrInvalidTransition},
		{OrderReceived, OrderCancelled, RoleAdmin, ErrInvalidTransition},
		{OrderCancelled, OrderDraft, RoleAdmin, ErrInvalidTransition},
		{OrderApproved, OrderCancelled, RoleOperator, ErrForbidden},
	}
	for _, tt := range tests {
		err := CheckTransition(tt.from, tt.to, tt.actor)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("%s -> %s as %s: err = %v, want %v", tt.from, tt.to, tt.actor, err, tt.wantErr)
		}
	}
}

func TestOrderInputValidate(t *testing.T) {
	date := "2026-13-40"
	in := OrderInput{
		SupplierID: 3,
		ExpectedAt: &date,
		Items: []OrderItemInput{
			{ProductID: 1, Quantity: 2, UnitCostCents: 990},
			{ProductID: 1, Quantity: 0, UnitCostCents: 990},
		},
	}
	var verr *ValidationError
	if !errors.As(in.Validate(), &verr) {
		t.Fatal("esperava erro de validação")
	}
	for _, field := range []string{"expected_at", "items.1.product_id", "items.1.quantity"} {
		if verr.Fields[field] == "" {
			t.Errorf("faltou erro no campo %s: %v", field, verr.Fields)
		}
	}
}

func TestProductInput(t *testing.T) {
	in := ProductInput{SKU: " par-m8-40 ", Name: "Parafuso sextavado M8x40", Category: "Fixação", Unit: "un"}
	in.Normalize()
	if in.SKU != "PAR-M8-40" || in.Unit != "UN" || in.Active == nil || !*in.Active {
		t.Fatalf("normalização inesperada: %+v", in)
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	in.Unit = "BARRIL"
	if err := in.Validate(); err == nil {
		t.Fatal("unidade inválida deveria falhar")
	}
}

func TestRoleAtLeast(t *testing.T) {
	if !RoleAdmin.AtLeast(RoleManager) || RoleOperator.AtLeast(RoleManager) {
		t.Fatal("hierarquia de perfis incorreta")
	}
	if Role("guest").AtLeast(Role("guest")) {
		t.Fatal("perfil desconhecido não pode ter permissão")
	}
}

func TestNewPage(t *testing.T) {
	p := NewPage(0, 500)
	if p.Number != 1 || p.PerPage != 100 || p.Offset() != 0 {
		t.Fatalf("got %+v", p)
	}
	if NewPage(3, 20).Offset() != 40 {
		t.Fatal("offset incorreto")
	}
}

func TestCanSignIn(t *testing.T) {
	tests := []struct {
		name string
		user User
		want error
	}{
		{"ativo", User{Status: StatusActive, Active: true}, nil},
		{"pendente", User{Status: StatusPending, Active: true}, ErrPendingApproval},
		{"recusado", User{Status: StatusRejected, Active: true}, ErrAccessDenied},
		{"bloqueado", User{Status: StatusActive, Active: false}, ErrAccessDenied},
	}
	for _, tt := range tests {
		if err := tt.user.CanSignIn(); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestCanGrant(t *testing.T) {
	if !CanGrant(RoleManager, RoleOperator) || !CanGrant(RoleManager, RoleManager) {
		t.Fatal("gestor deveria aprovar estoquista e gestor")
	}
	if CanGrant(RoleManager, RoleAdmin) || CanGrant(RoleOperator, RoleOperator) {
		t.Fatal("só admin concede admin; estoquista não aprova")
	}
	if !CanGrant(RoleAdmin, RoleAdmin) {
		t.Fatal("admin concede admin")
	}
}
