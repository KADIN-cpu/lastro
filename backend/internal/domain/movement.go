package domain

import (
	"strings"
	"time"
)

type MovementType string

const (
	MovementIn     MovementType = "in"
	MovementOut    MovementType = "out"
	MovementAdjust MovementType = "adjust"
)

type Movement struct {
	ID              int64        `json:"id"`
	ProductID       int64        `json:"product_id"`
	ProductSKU      string       `json:"product_sku"`
	ProductName     string       `json:"product_name"`
	Type            MovementType `json:"type"`
	Delta           int          `json:"delta"`
	BalanceAfter    int          `json:"balance_after"`
	Reason          string       `json:"reason"`
	PurchaseOrderID *int64       `json:"purchase_order_id"`
	UserID          int64        `json:"user_id"`
	UserName        string       `json:"user_name"`
	CreatedAt       time.Time    `json:"created_at"`
}

// MovementInput is what the operator types at the counter.
// For "in" and "out", Quantity is how many units moved.
// For "adjust", Quantity is the physical count found on the shelf.
type MovementInput struct {
	ProductID int64        `json:"product_id"`
	Type      MovementType `json:"type"`
	Quantity  int          `json:"quantity"`
	Reason    string       `json:"reason"`
}

func (in *MovementInput) Normalize() { in.Reason = strings.TrimSpace(in.Reason) }

func (in MovementInput) Validate() error {
	v := validator{}
	v.check(in.ProductID > 0, "product_id", "selecione o produto")
	switch in.Type {
	case MovementIn, MovementOut:
		v.check(in.Quantity > 0, "quantity", "a quantidade precisa ser maior que zero")
	case MovementAdjust:
		v.check(in.Quantity >= 0, "quantity", "a contagem não pode ser negativa")
		v.check(in.Reason != "", "reason", "explique o motivo do ajuste")
	default:
		v.add("type", "tipo de movimentação inválido")
	}
	v.check(len(in.Reason) <= 240, "reason", "use no máximo 240 caracteres")
	return v.err()
}

// Delta computes the signed change to apply over the current balance.
// It refuses anything that would leave the shelf negative.
func (in MovementInput) Delta(current int) (int, error) {
	var delta int
	switch in.Type {
	case MovementIn:
		delta = in.Quantity
	case MovementOut:
		delta = -in.Quantity
	case MovementAdjust:
		delta = in.Quantity - current
	}
	if current+delta < 0 {
		return 0, ErrInsufficientStock
	}
	return delta, nil
}

type MovementFilter struct {
	ProductID int64
	Type      MovementType
	Page
}
