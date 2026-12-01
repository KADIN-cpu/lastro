package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"lastro/internal/domain"
)

const orderSelect = `
	SELECT o.id, o.code, o.supplier_id, s.name, o.status, o.notes, o.expected_at,
	       COALESCE(t.total, 0), COALESCE(t.items, 0),
	       o.created_by, cu.name, o.approved_by, au.name, o.approved_at, o.received_at,
	       o.created_at, o.updated_at
	FROM purchase_orders o
	JOIN suppliers s ON s.id = o.supplier_id
	JOIN users cu ON cu.id = o.created_by
	LEFT JOIN users au ON au.id = o.approved_by
	LEFT JOIN LATERAL (
		SELECT sum(i.quantity * i.unit_cost_cents)::bigint AS total, count(*) AS items
		FROM purchase_order_items i WHERE i.order_id = o.id
	) t ON TRUE`

func scanOrder(row pgx.Row) (domain.PurchaseOrder, error) {
	var o domain.PurchaseOrder
	err := row.Scan(&o.ID, &o.Code, &o.SupplierID, &o.SupplierName, &o.Status, &o.Notes, &o.ExpectedAt,
		&o.TotalCents, &o.ItemCount, &o.CreatedBy, &o.CreatedByName, &o.ApprovedBy, &o.ApprovedByName,
		&o.ApprovedAt, &o.ReceivedAt, &o.CreatedAt, &o.UpdatedAt)
	return o, mapErr(err)
}

func (s *Store) ListOrders(ctx context.Context, f domain.OrderFilter) ([]domain.PurchaseOrder, int, error) {
	where, args := " WHERE TRUE", []any{}
	if f.Status != "" {
		args = append(args, f.Status)
		where += " AND o.status = $1"
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM purchase_orders o`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit(), f.Offset())
	rows, err := s.pool.Query(ctx, orderSelect+where+
		fmt.Sprintf(` ORDER BY o.created_at DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.PurchaseOrder{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}

func (s *Store) OrderByID(ctx context.Context, id int64) (domain.PurchaseOrder, error) {
	o, err := scanOrder(s.pool.QueryRow(ctx, orderSelect+` WHERE o.id = $1`, id))
	if err != nil {
		return o, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.product_id, p.sku, p.name, p.unit, i.quantity, i.unit_cost_cents
		FROM purchase_order_items i JOIN products p ON p.id = i.product_id
		WHERE i.order_id = $1 ORDER BY p.name`, id)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	o.Items = []domain.OrderItem{}
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ID, &it.ProductID, &it.ProductSKU, &it.ProductName, &it.Unit,
			&it.Quantity, &it.UnitCostCents); err != nil {
			return o, err
		}
		o.Items = append(o.Items, it)
	}
	return o, rows.Err()
}

func (s *Store) CreateOrder(ctx context.Context, actorID int64, in domain.OrderInput) (domain.PurchaseOrder, error) {
	var id int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO purchase_orders (supplier_id, notes, expected_at, created_by)
			 VALUES ($1, $2, $3, $4) RETURNING id`,
			in.SupplierID, in.Notes, in.ExpectedDate(), actorID).Scan(&id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET code = $2 WHERE id = $1`, id, domain.OrderCode(id)); err != nil {
			return err
		}
		if err := insertItems(ctx, tx, id, in.Items); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "order.created", "purchase_order", id, map[string]any{"items": len(in.Items)})
	})
	if err != nil {
		return domain.PurchaseOrder{}, mapErr(err)
	}
	return s.OrderByID(ctx, id)
}

// UpdateOrder replaces header and items. Only drafts can be edited.
func (s *Store) UpdateOrder(ctx context.Context, actorID, id int64, in domain.OrderInput) (domain.PurchaseOrder, error) {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		status, err := lockOrder(ctx, tx, id)
		if err != nil {
			return err
		}
		if status != domain.OrderDraft {
			return domain.ErrInvalidTransition
		}
		if _, err := tx.Exec(ctx,
			`UPDATE purchase_orders SET supplier_id = $2, notes = $3, expected_at = $4, updated_at = now() WHERE id = $1`,
			id, in.SupplierID, in.Notes, in.ExpectedDate()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM purchase_order_items WHERE order_id = $1`, id); err != nil {
			return err
		}
		if err := insertItems(ctx, tx, id, in.Items); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "order.updated", "purchase_order", id, map[string]any{"items": len(in.Items)})
	})
	if err != nil {
		return domain.PurchaseOrder{}, mapErr(err)
	}
	return s.OrderByID(ctx, id)
}

func insertItems(ctx context.Context, tx pgx.Tx, orderID int64, items []domain.OrderItemInput) error {
	batch := &pgx.Batch{}
	for _, it := range items {
		batch.Queue(`INSERT INTO purchase_order_items (order_id, product_id, quantity, unit_cost_cents)
			VALUES ($1, $2, $3, $4)`, orderID, it.ProductID, it.Quantity, it.UnitCostCents)
	}
	return tx.SendBatch(ctx, batch).Close()
}

func lockOrder(ctx context.Context, tx pgx.Tx, id int64) (domain.OrderStatus, error) {
	var status domain.OrderStatus
	err := tx.QueryRow(ctx, `SELECT status FROM purchase_orders WHERE id = $1 FOR UPDATE`, id).Scan(&status)
	return status, mapErr(err)
}

// TransitionOrder moves an order through its workflow. Receiving an order
// books one stock entry per item inside the same transaction, so stock and
// order status can never disagree.
func (s *Store) TransitionOrder(ctx context.Context, actorID int64, actorRole domain.Role, id int64, to domain.OrderStatus) (domain.PurchaseOrder, error) {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		from, err := lockOrder(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := domain.CheckTransition(from, to, actorRole); err != nil {
			return err
		}

		switch to {
		case domain.OrderApproved:
			_, err = tx.Exec(ctx, `UPDATE purchase_orders SET status = $2, approved_by = $3, approved_at = now(), updated_at = now() WHERE id = $1`, id, to, actorID)
		case domain.OrderReceived:
			if err = receiveItems(ctx, tx, actorID, id); err == nil {
				_, err = tx.Exec(ctx, `UPDATE purchase_orders SET status = $2, received_at = now(), updated_at = now() WHERE id = $1`, id, to)
			}
		case domain.OrderDraft:
			_, err = tx.Exec(ctx, `UPDATE purchase_orders SET status = $2, approved_by = NULL, approved_at = NULL, updated_at = now() WHERE id = $1`, id, to)
		default:
			_, err = tx.Exec(ctx, `UPDATE purchase_orders SET status = $2, updated_at = now() WHERE id = $1`, id, to)
		}
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "order."+string(to), "purchase_order", id, map[string]any{"from": from, "to": to})
	})
	if err != nil {
		return domain.PurchaseOrder{}, mapErr(err)
	}
	return s.OrderByID(ctx, id)
}

func receiveItems(ctx context.Context, tx pgx.Tx, actorID, orderID int64) error {
	rows, err := tx.Query(ctx, `SELECT product_id, quantity, unit_cost_cents FROM purchase_order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return err
	}
	type line struct {
		productID int64
		qty       int
		cost      int64
	}
	var lines []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.productID, &l.qty, &l.cost); err != nil {
			rows.Close()
			return err
		}
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	code := domain.OrderCode(orderID)
	for _, l := range lines {
		in := domain.MovementInput{ProductID: l.productID, Type: domain.MovementIn, Quantity: l.qty, Reason: "Recebimento " + code}
		if _, err := applyMovement(ctx, tx, actorID, in, &orderID); err != nil {
			return err
		}
		// Last purchase price becomes the reference cost for valuation.
		if _, err := tx.Exec(ctx, `UPDATE products SET cost_cents = $2 WHERE id = $1`, l.productID, l.cost); err != nil {
			return err
		}
	}
	return nil
}
