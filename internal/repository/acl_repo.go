package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/db"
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

func (r *ACLRepository) ListActiveRoles(ctx context.Context) ([]domain.Role, error) {
	const q = `
		SELECT id, code, name, description, is_active, created_at, updated_at
		FROM cdt.roles
		WHERE is_active = TRUE
		ORDER BY id ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list active roles: %w", err)
	}
	defer rows.Close()
	var roles []domain.Role
	for rows.Next() {
		var role domain.Role
		if err := rows.Scan(&role.ID, &role.Code, &role.Name, &role.Description, &role.IsActive, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan active role: %w", err)
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *ACLRepository) IsRoleActive(ctx context.Context, roleID int64) (bool, error) {
	var active bool
	err := r.pool.QueryRow(ctx, `SELECT is_active FROM cdt.roles WHERE id=$1`, roleID).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	return active, err
}

func (r *ACLRepository) CreateRole(ctx context.Context, role *domain.Role, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.roles (code,name,description,is_active,created_by,updated_by)
			VALUES ($1,$2,$3,TRUE,$4,$4)
			RETURNING id,created_at,updated_at`,
			role.Code, role.Name, role.Description, actorID,
		).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "acl.role_created", EntityType: "role", EntityID: role.ID,
			After: map[string]any{"code": role.Code, "name": role.Name, "description": role.Description, "is_active": true},
		})
	})
}

func (r *ACLRepository) UpdateRole(ctx context.Context, role *domain.Role, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var code string
		var beforeName, beforeDescription string
		var active bool
		if err := tx.QueryRow(ctx, `
			SELECT code,name,description,is_active FROM cdt.roles WHERE id=$1 FOR UPDATE`, role.ID).
			Scan(&code, &beforeName, &beforeDescription, &active); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE cdt.roles SET name=$1,description=$2,updated_at=NOW(),updated_by=$3 WHERE id=$4`,
			role.Name, role.Description, actorID, role.ID); err != nil {
			return fmt.Errorf("update role: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "acl.role_updated", EntityType: "role", EntityID: role.ID,
			Before: map[string]any{"code": code, "name": beforeName, "description": beforeDescription, "is_active": active},
			After:  map[string]any{"code": code, "name": role.Name, "description": role.Description, "is_active": active},
		})
	})
}

func (r *ACLRepository) SetRoleActive(ctx context.Context, id int64, active bool, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var code string
		var name, description string
		var beforeActive bool
		if err := tx.QueryRow(ctx, `SELECT code,name,description,is_active FROM cdt.roles WHERE id=$1 FOR UPDATE`, id).
			Scan(&code, &name, &description, &beforeActive); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if !active {
			if code == domain.RoleSuperadmin {
				return fmt.Errorf("role SUPERADMIN tidak dapat dinonaktifkan")
			}
			var activeUsers int
			if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM cdt.users WHERE role_id=$1 AND is_active=TRUE`, id).Scan(&activeUsers); err != nil {
				return err
			}
			if activeUsers > 0 {
				return fmt.Errorf("role masih digunakan oleh %d user aktif", activeUsers)
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE cdt.roles SET is_active=$1,updated_at=NOW(),updated_by=$2 WHERE id=$3`, active, actorID, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "acl.role_status_changed", EntityType: "role", EntityID: id,
			Before: map[string]any{"code": code, "name": name, "description": description, "is_active": beforeActive},
			After:  map[string]any{"code": code, "name": name, "description": description, "is_active": active},
		})
	})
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

func (r *ACLRepository) SaveRolePermissions(ctx context.Context, roleID int64, permissions map[string]domain.PermissionSet, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var lockedRoleID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.roles WHERE id=$1 FOR UPDATE`, roleID).Scan(&lockedRoleID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("lock role before permission update: %w", err)
		}
		before := make(map[string]domain.PermissionSet)
		rows, err := tx.Query(ctx, `
			SELECT module_code,can_create,can_read,can_update,can_cancel,can_delete
			FROM cdt.role_permissions WHERE role_id=$1 ORDER BY module_code FOR UPDATE`, roleID)
		if err != nil {
			return fmt.Errorf("load role permissions before update: %w", err)
		}
		for rows.Next() {
			var module string
			var permission domain.PermissionSet
			if err := rows.Scan(&module, &permission.Create, &permission.Read, &permission.Update, &permission.Cancel, &permission.Delete); err != nil {
				rows.Close()
				return fmt.Errorf("scan role permissions before update: %w", err)
			}
			before[module] = permission
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("iterate role permissions before update: %w", err)
		}
		rows.Close()
		modules := make([]string, 0, len(permissions))
		for moduleCode := range permissions {
			modules = append(modules, moduleCode)
		}
		sort.Strings(modules)
		for _, moduleCode := range modules {
			permission := permissions[moduleCode]
			_, err := tx.Exec(ctx, `
				INSERT INTO cdt.role_permissions (role_id,module_code,can_create,can_read,can_update,can_cancel,can_delete)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
				ON CONFLICT (role_id,module_code) DO UPDATE SET
					can_create=EXCLUDED.can_create,
					can_read=EXCLUDED.can_read,
					can_update=EXCLUDED.can_update,
					can_cancel=EXCLUDED.can_cancel,
					can_delete=EXCLUDED.can_delete`,
				roleID, moduleCode, permission.Create, permission.Read, permission.Update, permission.Cancel, permission.Delete)
			if err != nil {
				return fmt.Errorf("save role permission: %w", err)
			}
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "acl.role_permissions_updated", EntityType: "role", EntityID: roleID,
			Before: before, After: permissions,
		})
	})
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

func (r *ACLRepository) SaveUserOverrides(ctx context.Context, userID int64, overrides []domain.UserPermissionOverride, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var lockedUserID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.users WHERE id=$1 FOR UPDATE`, userID).Scan(&lockedUserID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("lock user before override update: %w", err)
		}
		before, err := loadOverrideSnapshot(ctx, tx, userID)
		if err != nil {
			return err
		}
		for _, ov := range overrides {
			if ov.Create == nil && ov.Read == nil && ov.Update == nil && ov.Cancel == nil && ov.Delete == nil {
				if _, err := tx.Exec(ctx, `
					DELETE FROM cdt.user_permission_overrides WHERE user_id=$1 AND module_code=$2`,
					userID, ov.ModuleCode); err != nil {
					return fmt.Errorf("delete user permission override: %w", err)
				}
				continue
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.user_permission_overrides
					(user_id,module_code,can_create,can_read,can_update,can_cancel,can_delete)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
				ON CONFLICT (user_id,module_code) DO UPDATE SET
					can_create=EXCLUDED.can_create,can_read=EXCLUDED.can_read,
					can_update=EXCLUDED.can_update,can_cancel=EXCLUDED.can_cancel,can_delete=EXCLUDED.can_delete`,
				userID, ov.ModuleCode, ov.Create, ov.Read, ov.Update, ov.Cancel, ov.Delete); err != nil {
				return fmt.Errorf("upsert user permission override: %w", err)
			}
		}
		after, err := loadOverrideSnapshot(ctx, tx, userID)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "acl.user_overrides_updated", EntityType: "user", EntityID: userID,
			Before: before, After: after,
		})
	})
}

func loadOverrideSnapshot(ctx context.Context, tx pgx.Tx, userID int64) (map[string]map[string]*bool, error) {
	rows, err := tx.Query(ctx, `
		SELECT module_code,can_create,can_read,can_update,can_cancel,can_delete
		FROM cdt.user_permission_overrides WHERE user_id=$1 ORDER BY module_code FOR UPDATE`, userID)
	if err != nil {
		return nil, fmt.Errorf("load user override snapshot: %w", err)
	}
	defer rows.Close()
	result := make(map[string]map[string]*bool)
	for rows.Next() {
		var module string
		var create, read, update, cancel, delete *bool
		if err := rows.Scan(&module, &create, &read, &update, &cancel, &delete); err != nil {
			return nil, fmt.Errorf("scan user override snapshot: %w", err)
		}
		result[module] = map[string]*bool{
			"create": create, "read": read, "update": update, "cancel": cancel, "delete": delete,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user override snapshot: %w", err)
	}
	return result, nil
}
