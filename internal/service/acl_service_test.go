package service

import (
	"errors"
	"testing"

	"sistem-pengadaan-go/internal/domain"
)

func TestNormalizeRole(t *testing.T) {
	role := &domain.Role{Code: "  FINANCE_TEAM  ", Name: "  Finance  ", Description: "  Handles billing  "}
	if err := normalizeRole(role); err != nil {
		t.Fatalf("normalizeRole() error = %v", err)
	}
	if role.Code != "FINANCE_TEAM" || role.Name != "Finance" || role.Description != "Handles billing" {
		t.Fatalf("role was not normalized: %+v", role)
	}
	for _, code := range []string{"lowercase", "1ROLE", "INVALID-CODE"} {
		if err := normalizeRole(&domain.Role{Code: code, Name: "Valid name"}); !errors.Is(err, ErrInvalidRoleCode) {
			t.Errorf("code %q error = %v, want ErrInvalidRoleCode", code, err)
		}
	}
	if err := normalizeRole(&domain.Role{Code: "VALID", Name: "  "}); !errors.Is(err, ErrEmptyName) {
		t.Fatalf("empty role name error = %v, want ErrEmptyName", err)
	}
}
