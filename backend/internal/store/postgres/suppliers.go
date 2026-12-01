package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lastro/internal/domain"
)

const supplierColumns = `id, name, cnpj, email, phone, contact_name, lead_days, created_at, updated_at`

func scanSupplier(row pgx.Row) (domain.Supplier, error) {
	var s domain.Supplier
	err := row.Scan(&s.ID, &s.Name, &s.CNPJ, &s.Email, &s.Phone, &s.ContactName, &s.LeadDays,
		&s.CreatedAt, &s.UpdatedAt)
	return s, mapErr(err)
}

func (s *Store) ListSuppliers(ctx context.Context, query string) ([]domain.Supplier, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+supplierColumns+` FROM suppliers
		 WHERE $1 = '' OR lower(name) LIKE $2 OR ($3 <> '' AND cnpj LIKE '%' || $3 || '%')
		 ORDER BY name`,
		query, likePattern(query), domain.OnlyDigits(query))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Supplier{}
	for rows.Next() {
		sup, err := scanSupplier(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sup)
	}
	return out, rows.Err()
}

func (s *Store) SupplierByID(ctx context.Context, id int64) (domain.Supplier, error) {
	return scanSupplier(s.pool.QueryRow(ctx, `SELECT `+supplierColumns+` FROM suppliers WHERE id = $1`, id))
}

func (s *Store) CreateSupplier(ctx context.Context, actorID int64, in domain.SupplierInput) (domain.Supplier, error) {
	var sup domain.Supplier
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		sup, err = scanSupplier(tx.QueryRow(ctx,
			`INSERT INTO suppliers (name, cnpj, email, phone, contact_name, lead_days)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+supplierColumns,
			in.Name, in.CNPJ, in.Email, in.Phone, in.ContactName, in.LeadDays))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "supplier.created", "supplier", sup.ID, map[string]any{"cnpj": in.CNPJ})
	})
	return sup, mapErr(err)
}

func (s *Store) UpdateSupplier(ctx context.Context, actorID, id int64, in domain.SupplierInput) (domain.Supplier, error) {
	var sup domain.Supplier
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		sup, err = scanSupplier(tx.QueryRow(ctx,
			`UPDATE suppliers SET name = $2, cnpj = $3, email = $4, phone = $5, contact_name = $6,
			        lead_days = $7, updated_at = now()
			 WHERE id = $1 RETURNING `+supplierColumns,
			id, in.Name, in.CNPJ, in.Email, in.Phone, in.ContactName, in.LeadDays))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "supplier.updated", "supplier", id, in)
	})
	return sup, mapErr(err)
}
