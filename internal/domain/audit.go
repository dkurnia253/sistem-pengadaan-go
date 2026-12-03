package domain

import (
	"encoding/json"
	"time"
)

type AuditLogFilter struct {
	StartDate *time.Time
	EndDate   *time.Time
	UserID    int64
	Action    string
	Entity    string
	Page      int
}

type AuditLogEntry struct {
	ID         int64
	OccurredAt time.Time
	UserID     int64
	Username   string
	Action     string
	EntityType string
	EntityID   int64
	Reason     string
	BeforeData json.RawMessage
	AfterData  json.RawMessage
	IPAddress  string
}

type AuditLogUser struct {
	ID       int64
	Username string
}

type AuditLogPage struct {
	Entries    []AuditLogEntry
	Users      []AuditLogUser
	Actions    []string
	Entities   []string
	Page       int
	PageSize   int
	TotalCount int64
	TotalPages int
	Filter     AuditLogFilter
}
