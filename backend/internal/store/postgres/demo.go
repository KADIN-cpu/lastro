package postgres

import "context"

// SpreadDemoTimestamps rewrites created_at of movements, orders and audit
// rows so they are distributed backwards over the last `days` days while
// keeping their relative order. Used only by cmd/seed.
func (s *Store) SpreadDemoTimestamps(ctx context.Context, days int) error {
	for _, table := range []string{"stock_movements", "purchase_orders", "audit_logs"} {
		_, err := s.pool.Exec(ctx, `
			WITH ranked AS (
				SELECT id, row_number() OVER (ORDER BY id) AS rn, count(*) OVER () AS total
				FROM `+table+`
			)
			UPDATE `+table+` t
			SET created_at = now() - make_interval(days => $1) * (1 - ranked.rn::float / ranked.total)
			FROM ranked WHERE ranked.id = t.id`, days)
		if err != nil {
			return err
		}
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE purchase_orders SET
			approved_at = CASE WHEN approved_at IS NULL THEN NULL ELSE LEAST(now(), created_at + interval '5 hours') END,
			received_at = CASE WHEN received_at IS NULL THEN NULL ELSE LEAST(now(), created_at + interval '2 days') END,
			updated_at  = created_at`)
	return err
}
