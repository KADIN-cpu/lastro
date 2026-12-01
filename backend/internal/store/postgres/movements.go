package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"lastro/internal/domain"
)

const movementSelect = `
	SELECT m.id, m.product_id, p.sku, p.name, m.type, m.delta, m.balance_after, m.reason,
	       m.purchase_order_id, m.user_id, u.name, m.created_at
	FROM stock_movements m
	JOIN products p ON p.id = m.product_id
	JOIN users u ON u.id = m.user_id`

func scanMovement(row pgx.Row) (domain.Movement, error) {
	var m domain.Movement
	err := row.Scan(&m.ID, &m.ProductID, &m.ProductSKU, &m.ProductName, &m.Type, &m.Delta,
		&m.BalanceAfter, &m.Reason, &m.PurchaseOrderID, &m.UserID, &m.UserName, &m.CreatedAt)
	return m, mapErr(err)
}

func collectMovements(rows pgx.Rows) ([]domain.Movement, error) {
	defer rows.Close()
	out := []domain.Movement{}
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) ListMovements(ctx context.Context, f domain.MovementFilter) ([]domain.Movement, int, error) {
	conds := []string{"TRUE"}
	args := []any{}
	if f.ProductID > 0 {
		args = append(args, f.ProductID)
		conds = append(conds, fmt.Sprintf("m.product_id = $%d", len(args)))
	}
	if f.Type != "" {
		args = append(args, f.Type)
		conds = append(conds, fmt.Sprintf("m.type = $%d", len(args)))
	}
	where := " WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM stock_movements m`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit(), f.Offset())
	rows, err := s.pool.Query(ctx, movementSelect+where+
		fmt.Sprintf(` ORDER BY m.created_at DESC, m.id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := collectMovements(rows)
	return items, total, err
}

// RecordMovement locks the product row, computes the new balance and writes
// the ledger entry in a single transaction. Two operators taking the last
// unit at the same moment cannot both succeed.
func (s *Store) RecordMovement(ctx context.Context, actorID int64, in domain.MovementInput) (domain.Movement, error) {
	var id int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		id, err = applyMovement(ctx, tx, actorID, in, nil)
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "movement.created", "product", in.ProductID,
			map[string]any{"type": in.Type, "quantity": in.Quantity, "reason": in.Reason})
	})
	if err != nil {
		return domain.Movement{}, mapErr(err)
	}
	return scanMovement(s.pool.QueryRow(ctx, movementSelect+` WHERE m.id = $1`, id))
}

func applyMovement(ctx context.Context, tx pgx.Tx, actorID int64, in domain.MovementInput, orderID *int64) (int64, error) {
	var current int
	var active bool
	err := tx.QueryRow(ctx, `SELECT quantity, active FROM products WHERE id = $1 FOR UPDATE`, in.ProductID).
		Scan(&current, &active)
	if err != nil {
		return 0, mapErr(err)
	}
	if !active && in.Type == domain.MovementOut {
		return 0, &domain.ValidationError{Fields: map[string]string{"product_id": "produto inativo"}}
	}
	delta, err := in.Delta(current)
	if err != nil {
		return 0, err
	}
	balance := current + delta
	if _, err := tx.Exec(ctx, `UPDATE products SET quantity = $2, updated_at = now() WHERE id = $1`,
		in.ProductID, balance); err != nil {
		return 0, err
	}
	var id int64
	err = tx.QueryRow(ctx,
		`INSERT INTO stock_movements (product_id, type, delta, balance_after, reason, purchase_order_id, user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		in.ProductID, in.Type, delta, balance, in.Reason, orderID, actorID).Scan(&id)
	return id, err
}
