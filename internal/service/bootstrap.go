package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

// BootstrapSuperadmin creates the initial SUPERADMIN account idempotently.
// If username or password are empty it logs a notice and returns nil (safe to call always).
// The password is never logged.
func BootstrapSuperadmin(ctx context.Context, userRepo *repository.UserRepository, aclRepo *repository.ACLRepository, username, password string) error {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		log.Println("bootstrap: SEED_SUPERADMIN_* not set, skipping initial SUPERADMIN creation")
		return nil
	}

	// Look up SUPERADMIN role.
	roles, err := aclRepo.ListRoles(ctx)
	if err != nil {
		return fmt.Errorf("bootstrap: list roles: %w", err)
	}
	var superRole *domain.Role
	for i := range roles {
		if roles[i].Code == domain.RoleSuperadmin {
			superRole = &roles[i]
			break
		}
	}
	if superRole == nil {
		return fmt.Errorf("bootstrap: role SUPERADMIN not found in cdt.roles — run migrations first")
	}

	// Check if user already exists.
	existing, err := userRepo.FindByUsername(ctx, username)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("bootstrap: find user: %w", err)
	}
	if existing != nil {
		log.Printf("bootstrap: user %q already exists, skipping creation", username)
		return nil
	}

	// Hash password without exposing it.
	hash, err := HashPassword(password)
	if err != nil {
		return fmt.Errorf("bootstrap: hash password: %w", err)
	}

	u := &domain.User{
		Username:     username,
		PasswordHash: hash,
		FullName:     "Super Administrator",
		RoleID:       superRole.ID,
		IsActive:     true,
	}
	id, err := userRepo.CreateUser(ctx, u, 0)
	if err != nil {
		return fmt.Errorf("bootstrap: create superadmin: %w", err)
	}
	log.Printf("bootstrap: SUPERADMIN user %q created (id=%d)", username, id)
	return nil
}
