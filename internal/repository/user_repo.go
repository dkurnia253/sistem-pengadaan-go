package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("record not found")
var ErrInactiveRole = errors.New("role is inactive")

// UserRepository handles parameterized SQL operations for users and sessions.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a UserRepository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	const q = `
		SELECT u.id, u.username, u.password_hash, u.full_name, u.email, u.phone, u.bio_title,
		       u.role_id, rl.code, rl.name, u.is_active, u.created_at, u.updated_at
		FROM cdt.users u
		JOIN cdt.roles rl ON rl.id = u.role_id
		WHERE u.username = $1
	`
	u := &domain.User{}
	err := r.pool.QueryRow(ctx, q, username).Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.FullName, &u.Email, &u.Phone, &u.BioTitle,
		&u.RoleID, &u.RoleCode, &u.RoleName, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by username: %w", err)
	}
	return u, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	const q = `
		SELECT u.id, u.username, u.password_hash, u.full_name, u.email, u.phone, u.bio_title,
		       u.role_id, rl.code, rl.name, u.is_active, u.created_at, u.updated_at
		FROM cdt.users u
		JOIN cdt.roles rl ON rl.id = u.role_id
		WHERE u.id = $1
	`
	u := &domain.User{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.FullName, &u.Email, &u.Phone, &u.BioTitle,
		&u.RoleID, &u.RoleCode, &u.RoleName, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return u, nil
}

func (r *UserRepository) ListUsers(ctx context.Context) ([]domain.User, error) {
	const q = `
		SELECT u.id, u.username, u.full_name, u.email, u.phone, u.bio_title,
		       u.role_id, rl.code, rl.name, u.is_active, u.created_at, u.updated_at
		FROM cdt.users u
		JOIN cdt.roles rl ON rl.id = u.role_id
		ORDER BY u.id ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID, &u.Username, &u.FullName, &u.Email, &u.Phone, &u.BioTitle,
			&u.RoleID, &u.RoleCode, &u.RoleName, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) CreateUser(ctx context.Context, u *domain.User, actorID int64) (int64, error) {
	const q = `
		INSERT INTO cdt.users (username, password_hash, full_name, email, phone, bio_title, role_id, is_active, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		RETURNING id
	`
	var id int64
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := requireActiveRole(ctx, tx, u.RoleID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, q,
			u.Username, u.PasswordHash, u.FullName, u.Email, u.Phone, u.BioTitle, u.RoleID, u.IsActive, actorID,
		).Scan(&id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "user.created", EntityType: "user", EntityID: id,
			After: userAuditSnapshot(u.Username, u.FullName, u.Email, u.Phone, u.BioTitle, u.RoleID, u.IsActive),
		})
	})
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

func (r *UserRepository) UpdateUserByAdmin(ctx context.Context, id, roleID int64, isActive bool, fullName, email, phone, bioTitle string, actorID int64) error {
	const q = `
		UPDATE cdt.users
		SET role_id = $1, is_active = $2, full_name = $3, email = $4, phone = $5, bio_title = $6,
		    updated_at = NOW(), updated_by = $7
		WHERE id = $8
	`
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := requireActiveRole(ctx, tx, roleID); err != nil {
			return err
		}
		var beforeUsername string
		var beforeRoleID int64
		var beforeActive bool
		var beforeFullName, beforeEmail, beforePhone, beforeBioTitle string
		if err := tx.QueryRow(ctx, `
			SELECT username,role_id,is_active,full_name,email,phone,bio_title
			FROM cdt.users WHERE id=$1 FOR UPDATE`, id).
			Scan(&beforeUsername, &beforeRoleID, &beforeActive, &beforeFullName, &beforeEmail, &beforePhone, &beforeBioTitle); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("load user before update: %w", err)
		}
		ct, err := tx.Exec(ctx, q, roleID, isActive, fullName, email, phone, bioTitle, actorID, id)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "user.updated", EntityType: "user", EntityID: id,
			Before: userAuditSnapshot(beforeUsername, beforeFullName, beforeEmail, beforePhone, beforeBioTitle, beforeRoleID, beforeActive),
			After:  userAuditSnapshot(beforeUsername, fullName, email, phone, bioTitle, roleID, isActive),
		})
	})
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}

func requireActiveRole(ctx context.Context, tx pgx.Tx, roleID int64) error {
	var active bool
	err := tx.QueryRow(ctx, `SELECT is_active FROM cdt.roles WHERE id=$1 FOR SHARE`, roleID).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !active {
		return ErrInactiveRole
	}
	return nil
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, id int64, passwordHash string, actorID int64) error {
	const q = `
		UPDATE cdt.users
		SET password_hash = $1, updated_at = NOW(), updated_by = $2
		WHERE id = $3
	`
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, q, passwordHash, actorID, id)
		if err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return ErrNotFound
		}
		action := "user.password_changed"
		if actorID != id {
			action = "user.password_reset"
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: action, EntityType: "user", EntityID: id,
			After: map[string]bool{"password_changed": true},
		})
	})
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id int64, username, fullName, email, phone, bioTitle string) error {
	const q = `
		UPDATE cdt.users
		SET username = $1, full_name = $2, email = $3, phone = $4, bio_title = $5,
		    updated_at = NOW(), updated_by = $6
		WHERE id = $6
	`
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var roleID int64
		var active bool
		var beforeFullName, beforeEmail, beforePhone, beforeBioTitle, beforeUsername string
		if err := tx.QueryRow(ctx, `
			SELECT username,role_id,is_active,full_name,email,phone,bio_title
			FROM cdt.users WHERE id=$1 FOR UPDATE`, id).
			Scan(&beforeUsername, &roleID, &active, &beforeFullName, &beforeEmail, &beforePhone, &beforeBioTitle); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("load profile before update: %w", err)
		}
		if _, err := tx.Exec(ctx, q, username, fullName, email, phone, bioTitle, id); err != nil {
			return fmt.Errorf("update profile: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: id, Action: "user.profile_updated", EntityType: "user", EntityID: id,
			Before: userAuditSnapshot(beforeUsername, beforeFullName, beforeEmail, beforePhone, beforeBioTitle, roleID, active),
			After:  userAuditSnapshot(username, fullName, email, phone, bioTitle, roleID, active),
		})
	})
}

func (r *UserRepository) RotateSession(
	ctx context.Context,
	previousTokenHash string,
	newTokenHash string,
	userID int64,
	expiresAt time.Time,
) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if previousTokenHash != "" {
			if _, err := tx.Exec(ctx, `DELETE FROM cdt.sessions WHERE token_hash = $1`, previousTokenHash); err != nil {
				return fmt.Errorf("delete previous session: %w", err)
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO cdt.sessions (token_hash, user_id, expires_at)
			VALUES ($1, $2, $3)
		`, newTokenHash, userID, expiresAt); err != nil {
			return fmt.Errorf("create rotated session: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: userID, Action: "auth.login_success", EntityType: "user", EntityID: userID,
		})
	})
}

func (r *UserRepository) RecordLoginFailure(ctx context.Context, username string) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return audit.Record(ctx, tx, audit.Entry{
			Action: "auth.login_failed", EntityType: "user",
			After: map[string]string{"username": username},
		})
	})
}

func userAuditSnapshot(username, fullName, email, phone, bioTitle string, roleID int64, active bool) map[string]any {
	return map[string]any{
		"username": username, "full_name": fullName, "email": email, "phone": phone,
		"bio_title": bioTitle, "role_id": roleID, "is_active": active,
	}
}

func (r *UserRepository) FindSessionUser(ctx context.Context, tokenHash string) (*domain.User, error) {
	const q = `
		SELECT u.id, u.username, u.password_hash, u.full_name, u.email, u.phone, u.bio_title,
		       u.role_id, rl.code, rl.name, u.is_active, u.created_at, u.updated_at
		FROM cdt.sessions s
		JOIN cdt.users u ON u.id = s.user_id
		JOIN cdt.roles rl ON rl.id = u.role_id
		WHERE s.token_hash = $1
		  AND s.expires_at > NOW()
		  AND u.is_active = TRUE
		  AND rl.is_active = TRUE
	`
	u := &domain.User{}
	err := r.pool.QueryRow(ctx, q, tokenHash).Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.FullName, &u.Email, &u.Phone, &u.BioTitle,
		&u.RoleID, &u.RoleCode, &u.RoleName, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find session user: %w", err)
	}
	return u, nil
}

func (r *UserRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM cdt.sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *UserRepository) DeleteUserSessions(ctx context.Context, userID int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM cdt.sessions WHERE user_id = $1`, userID)
	return err
}
