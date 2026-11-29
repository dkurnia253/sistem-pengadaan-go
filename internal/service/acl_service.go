package service

import (
	"context"
	"strings"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

// ACLService manages users, roles, and granular module permissions.
type ACLService struct {
	users *repository.UserRepository
	acl   *repository.ACLRepository
}

// NewACLService creates an ACLService.
func NewACLService(users *repository.UserRepository, acl *repository.ACLRepository) *ACLService {
	return &ACLService{users: users, acl: acl}
}

func (s *ACLService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.users.ListUsers(ctx)
}

func (s *ACLService) GetUser(ctx context.Context, id int64) (*domain.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *ACLService) ListRoles(ctx context.Context) ([]domain.Role, error) {
	return s.acl.ListRoles(ctx)
}

func (s *ACLService) ListModules(ctx context.Context) ([]domain.Module, error) {
	return s.acl.ListModules(ctx)
}

func (s *ACLService) CreateUser(ctx context.Context, username, password, fullName, email, phone, bioTitle string, roleID int64, isActive bool, actorID int64) (int64, error) {
	username = strings.TrimSpace(username)
	if len(username) < 3 {
		return 0, ErrInvalidUsername
	}
	if len(password) < 8 {
		return 0, ErrWeakPassword
	}
	hash, err := HashPassword(password)
	if err != nil {
		return 0, err
	}
	u := &domain.User{
		Username:     username,
		PasswordHash: hash,
		FullName:     strings.TrimSpace(fullName),
		Email:        strings.TrimSpace(email),
		Phone:        strings.TrimSpace(phone),
		BioTitle:     strings.TrimSpace(bioTitle),
		RoleID:       roleID,
		IsActive:     isActive,
	}
	return s.users.CreateUser(ctx, u, actorID)
}

func (s *ACLService) UpdateUser(ctx context.Context, userID, roleID int64, isActive bool, fullName, email, phone, bioTitle string, actorID int64) error {
	if err := s.users.UpdateUserByAdmin(
		ctx,
		userID,
		roleID,
		isActive,
		strings.TrimSpace(fullName),
		strings.TrimSpace(email),
		strings.TrimSpace(phone),
		strings.TrimSpace(bioTitle),
		actorID,
	); err != nil {
		return err
	}
	if !isActive {
		_ = s.users.DeleteUserSessions(ctx, userID)
	}
	return nil
}

func (s *ACLService) ResetPassword(ctx context.Context, userID int64, newPassword string, actorID int64) error {
	if len(newPassword) < 8 {
		return ErrWeakPassword
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePasswordHash(ctx, userID, hash, actorID); err != nil {
		return err
	}
	return s.users.DeleteUserSessions(ctx, userID)
}

func (s *ACLService) GetRolePermissions(ctx context.Context, roleID int64) ([]domain.RolePermission, error) {
	return s.acl.GetRolePermissions(ctx, roleID)
}

func (s *ACLService) SaveRolePermissions(ctx context.Context, roleID int64, perms map[string]domain.PermissionSet) error {
	for moduleCode, ps := range perms {
		if err := s.acl.UpsertRolePermission(ctx, roleID, moduleCode, ps); err != nil {
			return err
		}
	}
	return nil
}

func (s *ACLService) GetUserOverrides(ctx context.Context, userID int64) ([]domain.UserPermissionOverride, error) {
	return s.acl.GetUserOverrides(ctx, userID)
}

func (s *ACLService) SaveUserOverrides(ctx context.Context, userID int64, overrides []domain.UserPermissionOverride) error {
	for _, ov := range overrides {
		ov.UserID = userID
		if err := s.acl.UpsertUserOverride(ctx, ov); err != nil {
			return err
		}
	}
	return nil
}
