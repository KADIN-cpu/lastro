package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lastro/internal/domain"
)

const userColumns = `id, name, email, role, active, status, provider, access_note, reviewed_at,
	COALESCE(password_hash, ''), COALESCE(external_id, ''), created_at`

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Active, &u.Status, &u.Provider, &u.AccessNote,
		&u.ReviewedAt, &u.PasswordHash, &u.ExternalID, &u.CreatedAt)
	return u, mapErr(err)
}

func collectUsers(rows pgx.Rows, err error) ([]domain.User, error) {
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

func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

func (s *Store) UserByID(ctx context.Context, id int64) (domain.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

// ListUsers returns accounts that went through review (approved or refused).
// Pending requests live in ListAccessRequests.
func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	return collectUsers(s.pool.Query(ctx,
		`SELECT `+userColumns+` FROM users WHERE status <> 'pending'
		 ORDER BY status = 'active' DESC, active DESC, name`))
}

func (s *Store) ListAccessRequests(ctx context.Context) ([]domain.User, error) {
	return collectUsers(s.pool.Query(ctx,
		`SELECT `+userColumns+` FROM users WHERE status = 'pending' ORDER BY created_at`))
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

// CreateUser stores an active local account whose password was already
// hashed by the caller (admin screen, bootstrap and seed).
func (s *Store) CreateUser(ctx context.Context, actorID *int64, in domain.UserInput, hash string) (domain.User, error) {
	var u domain.User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`INSERT INTO users (name, email, password_hash, role, reviewed_by, reviewed_at)
			 VALUES ($1, $2, $3, $4, $5, CASE WHEN $5::bigint IS NULL THEN NULL ELSE now() END)
			 RETURNING `+userColumns, in.Name, in.Email, hash, in.Role, actorID))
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

// RegisterUser records a self-service access request. The account exists
// but cannot sign in until someone approves it.
func (s *Store) RegisterUser(ctx context.Context, in domain.RegisterInput, hash string) (domain.User, error) {
	var u domain.User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`INSERT INTO users (name, email, password_hash, role, status, provider, access_note)
			 VALUES ($1, $2, $3, 'operator', 'pending', 'local', $4)
			 RETURNING `+userColumns, in.Name, in.Email, hash, in.Note))
		if err != nil {
			return err
		}
		return auditAnonymous(ctx, tx, "user.registered", "user", u.ID, map[string]any{"email": u.Email})
	})
	return u, mapErr(err)
}

// FindOrRequestExternal returns the local account linked to an identity
// verified by AD or Entra ID. On first sign-in it creates a pending request,
// so a directory account never gets in without someone approving it here.
func (s *Store) FindOrRequestExternal(ctx context.Context, id domain.ExternalIdentity) (domain.User, error) {
	u, err := scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE provider = $1 AND external_id = $2`, id.Provider, id.ExternalID))
	if !errors.Is(err, domain.ErrNotFound) {
		return u, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`INSERT INTO users (name, email, role, status, provider, external_id, access_note)
			 VALUES ($1, $2, 'operator', 'pending', $3, $4, 'Primeiro acesso pelo diretório corporativo')
			 RETURNING `+userColumns, id.Name, id.Email, id.Provider, id.ExternalID))
		if err != nil {
			return err
		}
		return auditAnonymous(ctx, tx, "user.sso_requested", "user", u.ID,
			map[string]any{"email": u.Email, "provider": id.Provider})
	})
	return u, mapErr(err)
}

// ReviewAccess approves (with a role) or refuses a pending request.
func (s *Store) ReviewAccess(ctx context.Context, actorID, id int64, in domain.ReviewInput) (domain.User, error) {
	var u domain.User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var status domain.UserStatus
		if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1 FOR UPDATE`, id).Scan(&status); err != nil {
			return mapErr(err)
		}
		if status != domain.StatusPending {
			return domain.ErrInvalidTransition
		}
		next, action, role := domain.StatusRejected, "user.rejected", domain.RoleOperator
		if in.Approve {
			next, action, role = domain.StatusActive, "user.approved", in.Role
		}
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`UPDATE users SET status = $2, role = $3, reviewed_by = $4, reviewed_at = now()
			 WHERE id = $1 RETURNING `+userColumns, id, next, role, actorID))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, action, "user", id, map[string]any{"role": role})
	})
	return u, mapErr(err)
}

func (s *Store) UpdateUser(ctx context.Context, actorID, id int64, p domain.UserPatch) (domain.User, error) {
	var u domain.User
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx,
			`UPDATE users SET role = COALESCE($2, role), active = COALESCE($3, active)
			 WHERE id = $1 AND status <> 'pending' RETURNING `+userColumns, id, p.Role, p.Active))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "user.updated", "user", id, p)
	})
	return u, mapErr(err)
}
