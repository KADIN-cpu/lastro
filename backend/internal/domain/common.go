package domain

import (
	"encoding/json"
	"time"
)

// Page is a 1-based pagination request.
type Page struct {
	Number  int
	PerPage int
}

func NewPage(number, perPage int) Page {
	if number < 1 {
		number = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return Page{Number: number, PerPage: perPage}
}

func (p Page) Offset() int { return (p.Number - 1) * p.PerPage }
func (p Page) Limit() int  { return p.PerPage }

type AuditEntry struct {
	ID        int64           `json:"id"`
	UserID    *int64          `json:"user_id"`
	UserName  *string         `json:"user_name"`
	Action    string          `json:"action"`
	Entity    string          `json:"entity"`
	EntityID  int64           `json:"entity_id"`
	Detail    json.RawMessage `json:"detail"`
	CreatedAt time.Time       `json:"created_at"`
}

type Dashboard struct {
	ActiveProducts   int        `json:"active_products"`
	StockValueCents  int64      `json:"stock_value_cents"`
	BelowMinimum     int        `json:"below_minimum"`
	PendingApproval  int        `json:"pending_approval"`
	AwaitingDelivery int        `json:"awaiting_delivery"`
	MovementsToday   int        `json:"movements_today"`
	LowStock         []Product  `json:"low_stock"`
	RecentMovements  []Movement `json:"recent_movements"`
	OutflowByDay     []DayCount `json:"outflow_by_day"`
}

type DayCount struct {
	Day   string `json:"day"`
	Units int    `json:"units"`
}
