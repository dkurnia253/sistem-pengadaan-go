package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

var (
	ErrInvalidRoleCode = errors.New("kode role harus berupa huruf kapital, angka, atau garis bawah dan diawali huruf")
	ErrRoleInactive    = errors.New("role tidak aktif")
	roleCodePattern    = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,49}$`)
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

func (s *ACLService) ListActiveRoles(ctx context.Context) ([]domain.Role, error) {
	return s.acl.ListActiveRoles(ctx)
}

func (s *ACLService) CreateRole(ctx context.Context, role *domain.Role, actorID int64) error {
	if err := normalizeRole(role); err != nil {
		return err
	}
	role.IsActive = true
	return s.acl.CreateRole(ctx, role, actorID)
}

func normalizeRole(role *domain.Role) error {
	role.Code = strings.TrimSpace(role.Code)
	role.Name = strings.TrimSpace(role.Name)
	role.Description = strings.TrimSpace(role.Description)
	if !roleCodePattern.MatchString(role.Code) {
		return ErrInvalidRoleCode
	}
	if role.Name == "" {
		return ErrEmptyName
	}
	return nil
}

func (s *ACLService) UpdateRole(ctx context.Context, role *domain.Role, actorID int64) error {
	role.Name = strings.TrimSpace(role.Name)
	role.Description = strings.TrimSpace(role.Description)
	if role.ID <= 0 {
		return repository.ErrNotFound
	}
	if role.Name == "" {
		return ErrEmptyName
	}
	return s.acl.UpdateRole(ctx, role, actorID)
}

func (s *ACLService) SetRoleActive(ctx context.Context, id int64, active bool, actorID int64) error {
	return s.acl.SetRoleActive(ctx, id, active, actorID)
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
	roleActive, err := s.acl.IsRoleActive(ctx, roleID)
	if err != nil {
		return 0, err
	}
	if !roleActive {
		return 0, ErrRoleInactive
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
	id, err := s.users.CreateUser(ctx, u, actorID)
	if errors.Is(err, repository.ErrInactiveRole) {
		return 0, ErrRoleInactive
	}
	return id, err
}

func (s *ACLService) UpdateUser(ctx context.Context, userID, roleID int64, isActive bool, fullName, email, phone, bioTitle string, actorID int64) error {
	roleActive, err := s.acl.IsRoleActive(ctx, roleID)
	if err != nil {
		return err
	}
	if !roleActive {
		return ErrRoleInactive
	}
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
		if errors.Is(err, repository.ErrInactiveRole) {
			return ErrRoleInactive
		}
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
	return s.acl.SaveRolePermissions(ctx, roleID, perms)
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
