package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"lastro/internal/domain"
)

const productSelect = `
	SELECT p.id, p.sku, p.name, p.category, p.unit, p.quantity, p.min_stock, p.cost_cents,
	       p.supplier_id, s.name, p.active, p.created_at, p.updated_at
	FROM products p
	LEFT JOIN suppliers s ON s.id = p.supplier_id`

func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Category, &p.Unit, &p.Quantity, &p.MinStock,
		&p.CostCents, &p.SupplierID, &p.SupplierName, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	return p, mapErr(err)
}

func collectProducts(rows pgx.Rows) ([]domain.Product, error) {
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func productWhere(f domain.ProductFilter) (string, []any) {
	conds := []string{"TRUE"}
	args := []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, likePattern(q))
		n := len(args)
		conds = append(conds, fmt.Sprintf("(lower(p.name) LIKE $%d OR lower(p.sku) LIKE $%d)", n, n))
	}
	if f.Category != "" {
		add("p.category = $%d", f.Category)
	}
	if f.LowOnly {
		conds = append(conds, "p.active AND p.quantity <= p.min_stock")
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func (s *Store) ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error) {
	where, args := productWhere(f)

	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM products p`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit(), f.Offset())
	rows, err := s.pool.Query(ctx, productSelect+where+
		fmt.Sprintf(` ORDER BY p.active DESC, p.name LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := collectProducts(rows)
	return items, total, err
}

// AllProducts streams every product matching the filter, for CSV export.
func (s *Store) AllProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, error) {
	where, args := productWhere(f)
	rows, err := s.pool.Query(ctx, productSelect+where+` ORDER BY p.category, p.name`, args...)
	if err != nil {
		return nil, err
	}
	return collectProducts(rows)
}

func (s *Store) ProductByID(ctx context.Context, id int64) (domain.Product, error) {
	return scanProduct(s.pool.QueryRow(ctx, productSelect+` WHERE p.id = $1`, id))
}

func (s *Store) Categories(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT category FROM products ORDER BY category`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Store) CreateProduct(ctx context.Context, actorID int64, in domain.ProductInput) (domain.Product, error) {
	var id int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO products (sku, name, category, unit, min_stock, cost_cents, supplier_id, active)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			in.SKU, in.Name, in.Category, in.Unit, in.MinStock, in.CostCents, in.SupplierID, *in.Active,
		).Scan(&id)
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "product.created", "product", id, map[string]any{"sku": in.SKU})
	})
	if err != nil {
		return domain.Product{}, mapErr(err)
	}
	return s.ProductByID(ctx, id)
}

func (s *Store) UpdateProduct(ctx context.Context, actorID, id int64, in domain.ProductInput) (domain.Product, error) {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE products SET sku = $2, name = $3, category = $4, unit = $5, min_stock = $6,
			        cost_cents = $7, supplier_id = $8, active = $9, updated_at = now()
			 WHERE id = $1`,
			id, in.SKU, in.Name, in.Category, in.Unit, in.MinStock, in.CostCents, in.SupplierID, *in.Active)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return audit(ctx, tx, actorID, "product.updated", "product", id, in)
	})
	if err != nil {
		return domain.Product{}, mapErr(err)
	}
	return s.ProductByID(ctx, id)
}
