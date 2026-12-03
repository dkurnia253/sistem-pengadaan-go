package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

const auditPageSize = 50

type AuditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{pool: pool}
}

func (r *AuditRepository) List(ctx context.Context, filter domain.AuditLogFilter) (*domain.AuditLogPage, error) {
	where, args := auditWhere(filter)
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM cdt.audit_log`+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count audit log entries: %w", err)
	}

	totalPages := int((total + auditPageSize - 1) / auditPageSize)
	page := filter.Page
	if totalPages == 0 {
		page = 1
	} else if page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * auditPageSize
	queryArgs := append(append([]any(nil), args...), auditPageSize, offset)
	rows, err := r.pool.Query(ctx, `
		SELECT a.id,a.occurred_at,COALESCE(a.user_id,0),COALESCE(u.username,''),
		       a.action,a.entity_type,COALESCE(a.entity_id,0),COALESCE(a.reason,''),
		       a.before_data,a.after_data,COALESCE(a.ip_address::text,'')
		FROM cdt.audit_log a
		LEFT JOIN cdt.users u ON u.id=a.user_id`+where+`
		ORDER BY a.occurred_at DESC,a.id DESC
		LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2), queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("list audit log entries: %w", err)
	}
	defer rows.Close()

	result := &domain.AuditLogPage{
		Entries: make([]domain.AuditLogEntry, 0, auditPageSize),
		Page: page, PageSize: auditPageSize, TotalCount: total, TotalPages: totalPages, Filter: filter,
	}
	result.Filter.Page = page
	for rows.Next() {
		var entry domain.AuditLogEntry
		if err := rows.Scan(
			&entry.ID, &entry.OccurredAt, &entry.UserID, &entry.Username,
			&entry.Action, &entry.EntityType, &entry.EntityID, &entry.Reason,
			&entry.BeforeData, &entry.AfterData, &entry.IPAddress,
		); err != nil {
			return nil, fmt.Errorf("scan audit log entry: %w", err)
		}
		entry.OccurredAt = entry.OccurredAt.In(db.WIB())
		result.Entries = append(result.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit log entries: %w", err)
	}

	if err := r.loadFilterOptions(ctx, result); err != nil {
		return nil, err
	}
	return result, nil
}

func auditWhere(filter domain.AuditLogFilter) (string, []any) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 5)
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if filter.StartDate != nil {
		add("a.occurred_at >= $%d", filter.StartDate)
	}
	if filter.EndDate != nil {
		add("a.occurred_at < $%d", filter.EndDate.In(db.WIB()).AddDate(0, 0, 1))
	}
	if filter.UserID > 0 {
		add("a.user_id = $%d", filter.UserID)
	}
	if filter.Action != "" {
		add("a.action = $%d", filter.Action)
	}
	if filter.Entity != "" {
		add("a.entity_type = $%d", filter.Entity)
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (r *AuditRepository) loadFilterOptions(ctx context.Context, page *domain.AuditLogPage) error {
	users, err := r.pool.Query(ctx, `
		SELECT DISTINCT a.user_id,u.username
		FROM cdt.audit_log a
		JOIN cdt.users u ON u.id=a.user_id
		ORDER BY u.username`)
	if err != nil {
		return fmt.Errorf("list audit log users: %w", err)
	}
	defer users.Close()
	for users.Next() {
		var user domain.AuditLogUser
		if err := users.Scan(&user.ID, &user.Username); err != nil {
			return fmt.Errorf("scan audit log user: %w", err)
		}
		page.Users = append(page.Users, user)
	}
	if err := users.Err(); err != nil {
		return fmt.Errorf("iterate audit log users: %w", err)
	}

	actions, err := r.pool.Query(ctx, `SELECT DISTINCT action FROM cdt.audit_log ORDER BY action`)
	if err != nil {
		return fmt.Errorf("list audit log actions: %w", err)
	}
	defer actions.Close()
	for actions.Next() {
		var action string
		if err := actions.Scan(&action); err != nil {
			return fmt.Errorf("scan audit log action: %w", err)
		}
		page.Actions = append(page.Actions, action)
	}
	if err := actions.Err(); err != nil {
		return fmt.Errorf("iterate audit log actions: %w", err)
	}

	entities, err := r.pool.Query(ctx, `SELECT DISTINCT entity_type FROM cdt.audit_log ORDER BY entity_type`)
	if err != nil {
		return fmt.Errorf("list audit log entities: %w", err)
	}
	defer entities.Close()
	for entities.Next() {
		var entity string
		if err := entities.Scan(&entity); err != nil {
			return fmt.Errorf("scan audit log entity: %w", err)
		}
		page.Entities = append(page.Entities, entity)
	}
	if err := entities.Err(); err != nil {
		return fmt.Errorf("iterate audit log entities: %w", err)
	}
	return nil
}
