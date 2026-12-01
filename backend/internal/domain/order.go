package domain

import (
	"fmt"
	"strings"
	"time"
)

type OrderStatus string

const (
	OrderDraft     OrderStatus = "draft"
	OrderSubmitted OrderStatus = "submitted"
	OrderApproved  OrderStatus = "approved"
	OrderReceived  OrderStatus = "received"
	OrderCancelled OrderStatus = "cancelled"
)

func (s OrderStatus) Valid() bool {
	switch s {
	case OrderDraft, OrderSubmitted, OrderApproved, OrderReceived, OrderCancelled:
		return true
	}
	return false
}

// transitions lists every allowed move and the minimum role needed for it.
// Anything not listed here is rejected.
var transitions = map[OrderStatus]map[OrderStatus]Role{
	OrderDraft: {
		OrderSubmitted: RoleOperator,
		OrderCancelled: RoleOperator,
	},
	OrderSubmitted: {
		OrderApproved:  RoleManager,
		OrderDraft:     RoleManager, // sent back for changes
		OrderCancelled: RoleManager,
	},
	OrderApproved: {
		OrderReceived:  RoleOperator,
		OrderCancelled: RoleManager,
	},
}

// CheckTransition validates both the state machine and who is pushing it.
func CheckTransition(from, to OrderStatus, actor Role) error {
	minRole, ok := transitions[from][to]
	if !ok {
		return ErrInvalidTransition
	}
	if !actor.AtLeast(minRole) {
		return ErrForbidden
	}
	return nil
}

type PurchaseOrder struct {
	ID             int64       `json:"id"`
	Code           string      `json:"code"`
	SupplierID     int64       `json:"supplier_id"`
	SupplierName   string      `json:"supplier_name"`
	Status         OrderStatus `json:"status"`
	Notes          string      `json:"notes"`
	ExpectedAt     *time.Time  `json:"expected_at"`
	TotalCents     int64       `json:"total_cents"`
	ItemCount      int         `json:"item_count"`
	CreatedBy      int64       `json:"created_by"`
	CreatedByName  string      `json:"created_by_name"`
	ApprovedBy     *int64      `json:"approved_by"`
	ApprovedByName *string     `json:"approved_by_name"`
	ApprovedAt     *time.Time  `json:"approved_at"`
	ReceivedAt     *time.Time  `json:"received_at"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	Items          []OrderItem `json:"items,omitempty"`
}

// OrderCode formats a sequential id as a human-friendly reference.
func OrderCode(id int64) string { return fmt.Sprintf("PC-%05d", id) }

type OrderItem struct {
	ID            int64  `json:"id"`
	ProductID     int64  `json:"product_id"`
	ProductSKU    string `json:"product_sku"`
	ProductName   string `json:"product_name"`
	Unit          string `json:"unit"`
	Quantity      int    `json:"quantity"`
	UnitCostCents int64  `json:"unit_cost_cents"`
}

func (i OrderItem) SubtotalCents() int64 { return int64(i.Quantity) * i.UnitCostCents }

type OrderItemInput struct {
	ProductID     int64 `json:"product_id"`
	Quantity      int   `json:"quantity"`
	UnitCostCents int64 `json:"unit_cost_cents"`
}

type OrderInput struct {
	SupplierID int64            `json:"supplier_id"`
	Notes      string           `json:"notes"`
	ExpectedAt *string          `json:"expected_at"` // YYYY-MM-DD
	Items      []OrderItemInput `json:"items"`
}

func (in *OrderInput) Normalize() {
	in.Notes = strings.TrimSpace(in.Notes)
	if in.ExpectedAt != nil && strings.TrimSpace(*in.ExpectedAt) == "" {
		in.ExpectedAt = nil
	}
}

func (in OrderInput) Validate() error {
	v := validator{}
	v.check(in.SupplierID > 0, "supplier_id", "selecione o fornecedor")
	v.check(len(in.Notes) <= 500, "notes", "use no máximo 500 caracteres")
	if in.ExpectedAt != nil {
		_, err := time.Parse(time.DateOnly, *in.ExpectedAt)
		v.check(err == nil, "expected_at", "data inválida")
	}
	if len(in.Items) == 0 {
		v.add("items", "adicione ao menos um item")
	}
	seen := make(map[int64]bool, len(in.Items))
	for i, item := range in.Items {
		field := fmt.Sprintf("items.%d", i)
		switch {
		case item.ProductID <= 0:
			v.add(field+".product_id", "selecione o produto")
		case seen[item.ProductID]:
			v.add(field+".product_id", "produto repetido no pedido")
		}
		seen[item.ProductID] = true
		v.check(item.Quantity > 0, field+".quantity", "quantidade maior que zero")
		v.check(item.UnitCostCents >= 0, field+".unit_cost_cents", "custo inválido")
	}
	return v.err()
}

// ExpectedDate parses the optional delivery date. Call after Validate.
func (in OrderInput) ExpectedDate() *time.Time {
	if in.ExpectedAt == nil {
		return nil
	}
	t, err := time.Parse(time.DateOnly, *in.ExpectedAt)
	if err != nil {
		return nil
	}
	return &t
}

type OrderFilter struct {
	Status OrderStatus
	Page
}
