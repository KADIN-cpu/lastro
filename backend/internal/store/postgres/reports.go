package postgres

import (
	"context"

	"lastro/internal/domain"
)

func (s *Store) Dashboard(ctx context.Context) (domain.Dashboard, error) {
	var d domain.Dashboard
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM products WHERE active),
			(SELECT COALESCE(sum(quantity::bigint * cost_cents), 0)::bigint FROM products WHERE active),
			(SELECT count(*) FROM products WHERE active AND quantity <= min_stock),
			(SELECT count(*) FROM purchase_orders WHERE status = 'submitted'),
			(SELECT count(*) FROM purchase_orders WHERE status = 'approved'),
			(SELECT count(*) FROM stock_movements WHERE created_at >= date_trunc('day', now()))`,
	).Scan(&d.ActiveProducts, &d.StockValueCents, &d.BelowMinimum, &d.PendingApproval,
		&d.AwaitingDelivery, &d.MovementsToday)
	if err != nil {
		return d, err
	}

	rows, err := s.pool.Query(ctx, productSelect+`
		WHERE p.active AND p.quantity <= p.min_stock
		ORDER BY (p.quantity::float / GREATEST(p.min_stock, 1)), p.name LIMIT 8`)
	if err != nil {
		return d, err
	}
	if d.LowStock, err = collectProducts(rows); err != nil {
		return d, err
	}

	rows, err = s.pool.Query(ctx, movementSelect+` ORDER BY m.created_at DESC, m.id DESC LIMIT 8`)
	if err != nil {
		return d, err
	}
	if d.RecentMovements, err = collectMovements(rows); err != nil {
		return d, err
	}

	rows, err = s.pool.Query(ctx, `
		SELECT to_char(day, 'YYYY-MM-DD'), COALESCE(sum(-m.delta), 0)::int
		FROM generate_series(date_trunc('day', now()) - interval '13 days', date_trunc('day', now()), interval '1 day') AS day
		LEFT JOIN stock_movements m ON m.type = 'out' AND date_trunc('day', m.created_at) = day
		GROUP BY day ORDER BY day`)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	d.OutflowByDay = []domain.DayCount{}
	for rows.Next() {
		var dc domain.DayCount
		if err := rows.Scan(&dc.Day, &dc.Units); err != nil {
			return d, err
		}
		d.OutflowByDay = append(d.OutflowByDay, dc)
	}
	return d, rows.Err()
}

func (s *Store) ListAudit(ctx context.Context, p domain.Page) ([]domain.AuditEntry, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.user_id, u.name, a.action, a.entity, a.entity_id, a.detail, a.created_at
		FROM audit_logs a LEFT JOIN users u ON u.id = a.user_id
		ORDER BY a.created_at DESC, a.id DESC LIMIT $1 OFFSET $2`, p.Limit(), p.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.AuditEntry{}
	for rows.Next() {
		var a domain.AuditEntry
		if err := rows.Scan(&a.ID, &a.UserID, &a.UserName, &a.Action, &a.Entity, &a.EntityID,
			&a.Detail, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}
