package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lastro/internal/domain"
)

const userColumns = `id, name, email, role, active, password_hash, created_at`

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Active, &u.PasswordHash, &u.CreatedAt)
	return u, mapErr(err)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

func (s *Store) UserByID(ctx context.Context, id int64) (domain.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+` FROM users ORDER BY active DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []domain.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

// CreateUser stores a user whose password was already hashed by the caller.
func (s *Store) CreateUser(ctx context.Context, actorID *int64, in domain.UserInput, hash string) (domain.User, error) {
	var u domain.User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4)
			 RETURNING `+userColumns, in.Name, in.Email, hash, in.Role))
		if err != nil {
			return err
		}
		if actorID == nil {
			return nil // bootstrap/seed: no human actor yet
		}
		return audit(ctx, tx, *actorID, "user.created", "user", u.ID, map[string]any{"email": u.Email, "role": u.Role})
	})
	return u, mapErr(err)
}

func (s *Store) UpdateUser(ctx context.Context, actorID, id int64, p domain.UserPatch) (domain.User, error) {
	var u domain.User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`UPDATE users SET role = COALESCE($2, role), active = COALESCE($3, active)
			 WHERE id = $1 RETURNING `+userColumns, id, p.Role, p.Active))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "user.updated", "user", id, p)
	})
	return u, mapErr(err)
}
