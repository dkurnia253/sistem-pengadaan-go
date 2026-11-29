package domain

import "testing"

func TestPermissionSetAllows(t *testing.T) {
	ps := PermissionSet{Create: true, Read: true, Update: false, Cancel: true, Delete: false}

	if !ps.Allows(ActionCreate) || !ps.Allows(ActionRead) || !ps.Allows(ActionCancel) {
		t.Fatal("expected create, read, cancel to be allowed")
	}
	if ps.Allows(ActionUpdate) || ps.Allows(ActionDelete) || ps.Allows("unknown") {
		t.Fatal("expected update, delete, unknown to be denied")
	}
}

func TestUserIsSuperadmin(t *testing.T) {
	var nilUser *User
	if nilUser.IsSuperadmin() {
		t.Fatal("nil user must not be superadmin")
	}
	if (&User{RoleCode: "ADMIN"}).IsSuperadmin() {
		t.Fatal("ADMIN must not be superadmin")
	}
	if !(&User{RoleCode: RoleSuperadmin}).IsSuperadmin() {
		t.Fatal("SUPERADMIN must be superadmin")
	}
}
