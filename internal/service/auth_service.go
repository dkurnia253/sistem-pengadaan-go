package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

var (
	ErrInvalidCredentials = errors.New("username atau password salah")
	ErrWrongCurrentPass   = errors.New("password saat ini tidak sesuai")
	ErrWeakPassword       = errors.New("password minimal 8 karakter")
	ErrInvalidUsername    = errors.New("username wajib diisi (minimal 3 karakter)")
)

const sessionTTL = 24 * time.Hour
const dummyPasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

// AuthService manages authentication, sessions, and user profile updates.
type AuthService struct {
	users *repository.UserRepository
	acl   *repository.ACLRepository
}

// NewAuthService creates an AuthService.
func NewAuthService(users *repository.UserRepository, acl *repository.ACLRepository) *AuthService {
	return &AuthService{users: users, acl: acl}
}

// Login authenticates a user, rotates any current browser session, and returns a raw session token.
func (s *AuthService) Login(
	ctx context.Context,
	username string,
	password string,
	previousSessionToken string,
) (string, *domain.User, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		if err := s.users.RecordLoginFailure(ctx, username); err != nil {
			return "", nil, fmt.Errorf("record failed login: %w", err)
		}
		return "", nil, ErrInvalidCredentials
	}

	user, err := s.users.FindByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			compareDummyPassword(password)
			if auditErr := s.users.RecordLoginFailure(ctx, username); auditErr != nil {
				return "", nil, fmt.Errorf("record failed login: %w", auditErr)
			}
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, err
	}
	if !user.IsActive {
		compareDummyPassword(password)
		if err := s.users.RecordLoginFailure(ctx, username); err != nil {
			return "", nil, fmt.Errorf("record failed login: %w", err)
		}
		return "", nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		if auditErr := s.users.RecordLoginFailure(ctx, username); auditErr != nil {
			return "", nil, fmt.Errorf("record failed login: %w", auditErr)
		}
		return "", nil, ErrInvalidCredentials
	}

	rawToken, tokenHash, err := generateSessionToken()
	if err != nil {
		return "", nil, err
	}
	previousTokenHash := ""
	if previousSessionToken != "" {
		previousTokenHash = hashToken(previousSessionToken)
	}
	if err := s.users.RotateSession(
		ctx,
		previousTokenHash,
		tokenHash,
		user.ID,
		time.Now().Add(sessionTTL),
	); err != nil {
		return "", nil, err
	}
	return rawToken, user, nil
}

// AuthenticateSession resolves a raw session cookie token to an active user and permissions.
func (s *AuthService) AuthenticateSession(ctx context.Context, rawToken string) (*domain.User, map[string]domain.PermissionSet, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, nil, repository.ErrNotFound
	}
	tokenHash := hashToken(rawToken)
	user, err := s.users.FindSessionUser(ctx, tokenHash)
	if err != nil {
		return nil, nil, err
	}
	perms, err := s.acl.GetEffectivePermissions(ctx, user.ID, user.RoleID)
	if err != nil {
		return nil, nil, err
	}
	return user, perms, nil
}

// Logout invalidates the given session token.
func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	return s.users.DeleteSession(ctx, hashToken(rawToken))
}

// UpdateProfile updates the authenticated user's username and bio data.
func (s *AuthService) UpdateProfile(ctx context.Context, userID int64, username, fullName, email, phone, bioTitle string) error {
	username = strings.TrimSpace(username)
	if len(username) < 3 {
		return ErrInvalidUsername
	}
	return s.users.UpdateProfile(
		ctx,
		userID,
		username,
		strings.TrimSpace(fullName),
		strings.TrimSpace(email),
		strings.TrimSpace(phone),
		strings.TrimSpace(bioTitle),
	)
}

// ChangePassword verifies currentPassword before updating the bcrypt password hash.
func (s *AuthService) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	if len(newPassword) < 8 {
		return ErrWeakPassword
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrWrongCurrentPass
	}
	hashed, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePasswordHash(ctx, userID, hashed, userID)
}

// HashPassword hashes a plaintext password with bcrypt.
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(b), nil
}

func generateSessionToken() (raw string, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("generate session token: %w", err)
	}
	raw = hex.EncodeToString(b)
	return raw, hashToken(raw), nil
}

func compareDummyPassword(password string) {
	_ = bcrypt.CompareHashAndPassword([]byte(dummyPasswordHash), []byte(password))
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
