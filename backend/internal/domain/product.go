package domain

import (
	"regexp"
	"strings"
	"time"
)

var Units = []string{"UN", "CX", "PCT", "KG", "G", "L", "ML", "M", "M2", "RL"}

var skuPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,31}$`)

type Product struct {
	ID           int64     `json:"id"`
	SKU          string    `json:"sku"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	Unit         string    `json:"unit"`
	Quantity     int       `json:"quantity"`
	MinStock     int       `json:"min_stock"`
	CostCents    int64     `json:"cost_cents"`
	SupplierID   *int64    `json:"supplier_id"`
	SupplierName *string   `json:"supplier_name"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// BelowMinimum is true when the product should be reordered.
func (p Product) BelowMinimum() bool { return p.Quantity <= p.MinStock }

// StockValueCents is the inventory value at cost price.
func (p Product) StockValueCents() int64 { return int64(p.Quantity) * p.CostCents }

type ProductInput struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Unit       string `json:"unit"`
	MinStock   int    `json:"min_stock"`
	CostCents  int64  `json:"cost_cents"`
	SupplierID *int64 `json:"supplier_id"`
	Active     *bool  `json:"active"`
}

func (in *ProductInput) Normalize() {
	in.SKU = strings.ToUpper(strings.TrimSpace(in.SKU))
	in.Name = strings.TrimSpace(in.Name)
	in.Category = strings.TrimSpace(in.Category)
	in.Unit = strings.ToUpper(strings.TrimSpace(in.Unit))
	if in.Active == nil {
		t := true
		in.Active = &t
	}
}

func (in ProductInput) Validate() error {
	v := validator{}
	v.check(skuPattern.MatchString(in.SKU), "sku", "use de 3 a 32 caracteres: letras, números e hífen")
	v.check(len(in.Name) >= 2 && len(in.Name) <= 120, "name", "informe um nome entre 2 e 120 caracteres")
	v.check(in.Category != "" && len(in.Category) <= 60, "category", "informe a categoria")
	v.check(contains(Units, in.Unit), "unit", "unidade de medida inválida")
	v.check(in.MinStock >= 0, "min_stock", "o estoque mínimo não pode ser negativo")
	v.check(in.CostCents >= 0, "cost_cents", "o custo não pode ser negativo")
	return v.err()
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

type ProductFilter struct {
	Query    string
	Category string
	LowOnly  bool
	Page
}
