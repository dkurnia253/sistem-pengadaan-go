package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

var ErrInvalidAuditFilter = errors.New("filter audit log tidak valid")

type AuditService struct {
	repo *repository.AuditRepository
}

func NewAuditService(repo *repository.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) List(ctx context.Context, filter domain.AuditLogFilter) (*domain.AuditLogPage, error) {
	filter.Action = strings.TrimSpace(filter.Action)
	filter.Entity = strings.TrimSpace(filter.Entity)
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Page > 1_000_000 || filter.UserID < 0 ||
		len(filter.Action) > 100 || len(filter.Entity) > 100 {
		return nil, ErrInvalidAuditFilter
	}
	if filter.StartDate != nil {
		*filter.StartDate = time.Date(
			filter.StartDate.In(db.WIB()).Year(),
			filter.StartDate.In(db.WIB()).Month(),
			filter.StartDate.In(db.WIB()).Day(),
			0, 0, 0, 0, db.WIB(),
		)
	}
	if filter.EndDate != nil {
		*filter.EndDate = time.Date(
			filter.EndDate.In(db.WIB()).Year(),
			filter.EndDate.In(db.WIB()).Month(),
			filter.EndDate.In(db.WIB()).Day(),
			0, 0, 0, 0, db.WIB(),
		)
	}
	if filter.StartDate != nil && filter.EndDate != nil && filter.StartDate.After(*filter.EndDate) {
		return nil, ErrInvalidAuditFilter
	}
	return s.repo.List(ctx, filter)
}
