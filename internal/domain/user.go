package domain

import "time"

// Role represents a user group/role.
type Role struct {
	ID          int64
	Code        string
	Name        string
	Description string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// User represents an authenticated application user.
type User struct {
	ID           int64
	Username     string
	PasswordHash string
	FullName     string
	Email        string
	Phone        string
	BioTitle     string
	RoleID       int64
	RoleCode     string
	RoleName     string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// IsSuperadmin returns true if the user's active role is SUPERADMIN.
func (u *User) IsSuperadmin() bool {
	return u != nil && u.RoleCode == RoleSuperadmin
}

// Session represents a stored user session.
type Session struct {
	ID        int64
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}
