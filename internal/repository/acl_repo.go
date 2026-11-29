package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/domain"
)

// ACLRepository handles parameterized SQL operations for roles, modules, and permissions.
type ACLRepository struct {
	pool *pgxpool.Pool
}

// NewACLRepository creates an ACLRepository.
func NewACLRepository(pool *pgxpool.Pool) *ACLRepository {
	return &ACLRepository{pool: pool}
}

func (r *ACLRepository) ListModules(ctx context.Context) ([]domain.Module, error) {
	const q = `
		SELECT code, name, menu_group, sort_order
		FROM cdt.modules
		ORDER BY sort_order ASC, code ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list modules: %w", err)
	}
	defer rows.Close()

	var mods []domain.Module
	for rows.Next() {
		var m domain.Module
		if err := rows.Scan(&m.Code, &m.Name, &m.MenuGroup, &m.SortOrder); err != nil {
			return nil, fmt.Errorf("scan module: %w", err)
		}
		mods = append(mods, m)
	}
	return mods, rows.Err()
}

func (r *ACLRepository) ListRoles(ctx context.Context) ([]domain.Role, error) {
	const q = `
		SELECT id, code, name, description, is_active, created_at, updated_at
		FROM cdt.roles
		ORDER BY id ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	var roles []domain.Role
	for rows.Next() {
		var rl domain.Role
		if err := rows.Scan(&rl.ID, &rl.Code, &rl.Name, &rl.Description, &rl.IsActive, &rl.CreatedAt, &rl.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, rl)
	}
	return roles, rows.Err()
}

// GetEffectivePermissions resolves role permissions merged with per-user overrides.
func (r *ACLRepository) GetEffectivePermissions(ctx context.Context, userID, roleID int64) (map[string]domain.PermissionSet, error) {
	const q = `
		SELECT m.code,
		       COALESCE(o.can_create, rp.can_create, FALSE),
		       COALESCE(o.can_read,   rp.can_read,   FALSE),
		       COALESCE(o.can_update, rp.can_update, FALSE),
		       COALESCE(o.can_cancel, rp.can_cancel, FALSE),
		       COALESCE(o.can_delete, rp.can_delete, FALSE)
		FROM cdt.modules m
		LEFT JOIN cdt.role_permissions rp
		       ON rp.module_code = m.code AND rp.role_id = $1
		LEFT JOIN cdt.user_permission_overrides o
		       ON o.module_code = m.code AND o.user_id = $2
		ORDER BY m.sort_order ASC
	`
	rows, err := r.pool.Query(ctx, q, roleID, userID)
	if err != nil {
		return nil, fmt.Errorf("get effective permissions: %w", err)
	}
	defer rows.Close()

	result := make(map[string]domain.PermissionSet)
	for rows.Next() {
		var code string
		var ps domain.PermissionSet
		if err := rows.Scan(&code, &ps.Create, &ps.Read, &ps.Update, &ps.Cancel, &ps.Delete); err != nil {
			return nil, fmt.Errorf("scan effective permission: %w", err)
		}
		result[code] = ps
	}
	return result, rows.Err()
}

func (r *ACLRepository) GetRolePermissions(ctx context.Context, roleID int64) ([]domain.RolePermission, error) {
	const q = `
		SELECT m.code, m.name, m.menu_group,
		       COALESCE(rp.can_create, FALSE),
		       COALESCE(rp.can_read,   FALSE),
		       COALESCE(rp.can_update, FALSE),
		       COALESCE(rp.can_cancel, FALSE),
		       COALESCE(rp.can_delete, FALSE)
		FROM cdt.modules m
		LEFT JOIN cdt.role_permissions rp
		       ON rp.module_code = m.code AND rp.role_id = $1
		ORDER BY m.sort_order ASC
	`
	rows, err := r.pool.Query(ctx, q, roleID)
	if err != nil {
		return nil, fmt.Errorf("get role permissions: %w", err)
	}
	defer rows.Close()

	var items []domain.RolePermission
	for rows.Next() {
		var item domain.RolePermission
		item.RoleID = roleID
		if err := rows.Scan(
			&item.ModuleCode, &item.ModuleName, &item.MenuGroup,
			&item.Permissions.Create, &item.Permissions.Read, &item.Permissions.Update,
			&item.Permissions.Cancel, &item.Permissions.Delete,
		); err != nil {
			return nil, fmt.Errorf("scan role permission: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ACLRepository) UpsertRolePermission(ctx context.Context, roleID int64, moduleCode string, perms domain.PermissionSet) error {
	const q = `
		INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (role_id, module_code) DO UPDATE SET
			can_create = EXCLUDED.can_create,
			can_read   = EXCLUDED.can_read,
			can_update = EXCLUDED.can_update,
			can_cancel = EXCLUDED.can_cancel,
			can_delete = EXCLUDED.can_delete
	`
	if _, err := r.pool.Exec(ctx, q,
		roleID, moduleCode, perms.Create, perms.Read, perms.Update, perms.Cancel, perms.Delete,
	); err != nil {
		return fmt.Errorf("upsert role permission: %w", err)
	}
	return nil
}

func (r *ACLRepository) GetUserOverrides(ctx context.Context, userID int64) ([]domain.UserPermissionOverride, error) {
	const q = `
		SELECT m.code, m.name, m.menu_group,
		       o.can_create, o.can_read, o.can_update, o.can_cancel, o.can_delete
		FROM cdt.modules m
		LEFT JOIN cdt.user_permission_overrides o
		       ON o.module_code = m.code AND o.user_id = $1
		ORDER BY m.sort_order ASC
	`
	rows, err := r.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("get user overrides: %w", err)
	}
	defer rows.Close()

	var items []domain.UserPermissionOverride
	for rows.Next() {
		var item domain.UserPermissionOverride
		item.UserID = userID
		if err := rows.Scan(
			&item.ModuleCode, &item.ModuleName, &item.MenuGroup,
			&item.Create, &item.Read, &item.Update, &item.Cancel, &item.Delete,
		); err != nil {
			return nil, fmt.Errorf("scan user override: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ACLRepository) UpsertUserOverride(ctx context.Context, ov domain.UserPermissionOverride) error {
	if ov.Create == nil && ov.Read == nil && ov.Update == nil && ov.Cancel == nil && ov.Delete == nil {
		_, err := r.pool.Exec(ctx,
			`DELETE FROM cdt.user_permission_overrides WHERE user_id = $1 AND module_code = $2`,
			ov.UserID, ov.ModuleCode,
		)
		return err
	}
	const q = `
		INSERT INTO cdt.user_permission_overrides (user_id, module_code, can_create, can_read, can_update, can_cancel, can_delete)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, module_code) DO UPDATE SET
			can_create = EXCLUDED.can_create,
			can_read   = EXCLUDED.can_read,
			can_update = EXCLUDED.can_update,
			can_cancel = EXCLUDED.can_cancel,
			can_delete = EXCLUDED.can_delete
	`
	if _, err := r.pool.Exec(ctx, q,
		ov.UserID, ov.ModuleCode, ov.Create, ov.Read, ov.Update, ov.Cancel, ov.Delete,
	); err != nil {
		return fmt.Errorf("upsert user override: %w", err)
	}
	return nil
}
