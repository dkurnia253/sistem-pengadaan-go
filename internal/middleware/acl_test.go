package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"sistem-pengadaan-go/internal/domain"
)

func TestRequirePermissionByRoleAndEndpoint(t *testing.T) {
	endpoints := []struct {
		method string
		path   string
		module string
		action string
		status []int
	}{
		{http.MethodGet, "/", domain.ModDashboardPenjualan, domain.ActionRead, []int{200, 200, 200, 200}},
		{http.MethodGet, "/sales/orders", domain.ModSalesOrder, domain.ActionRead, []int{200, 200, 200, 200}},
		{http.MethodPost, "/sales/orders", domain.ModSalesOrder, domain.ActionCreate, []int{200, 403, 403, 200}},
		{http.MethodPost, "/purchasing/orders/123/approve", domain.ModPurchaseOrder, domain.ActionUpdate, []int{200, 403, 403, 200}},
		{http.MethodPost, "/warehouse/receive-notes/123/cancel", domain.ModReceiveNote, domain.ActionCancel, []int{200, 403, 403, 403}},
	}

	readOnlyPermissions := map[string]domain.PermissionSet{
		domain.ModDashboardPenjualan: {Read: true},
		domain.ModSalesOrder:         {Read: true},
		domain.ModPurchaseOrder:      {Read: true},
		domain.ModReceiveNote:        {Read: true},
	}
	overridePermissions := map[string]domain.PermissionSet{
		domain.ModDashboardPenjualan: {Read: true},
		domain.ModSalesOrder:         {Read: true, Create: true},
		domain.ModPurchaseOrder:      {Read: true, Update: true},
		domain.ModReceiveNote:        {Read: true},
	}

	roles := []struct {
		name        string
		user        *domain.User
		permissions map[string]domain.PermissionSet
	}{
		{
			name: "SUPERADMIN",
			user: &domain.User{RoleCode: domain.RoleSuperadmin},
		},
		{
			name:        "DIREKTUR",
			user:        &domain.User{RoleCode: domain.RoleDirektur},
			permissions: readOnlyPermissions,
		},
		{
			name:        "MANAGER",
			user:        &domain.User{RoleCode: domain.RoleManager},
			permissions: readOnlyPermissions,
		},
		{
			name:        "MANAGER with user overrides",
			user:        &domain.User{RoleCode: domain.RoleManager},
			permissions: overridePermissions,
		},
	}

	for _, endpoint := range endpoints {
		for roleIndex, role := range roles {
			t.Run(endpoint.method+" "+endpoint.path+"/"+role.name, func(t *testing.T) {
				request := httptest.NewRequest(endpoint.method, endpoint.path, nil)
				request = withACLContext(request, role.user, role.permissions)
				response := httptest.NewRecorder()
				handler := RequirePermission(endpoint.module, endpoint.action, http.HandlerFunc(
					func(w http.ResponseWriter, _ *http.Request) {
						w.WriteHeader(http.StatusOK)
					},
				))

				handler.ServeHTTP(response, request)

				expectedStatus := endpoint.status[roleIndex]
				if response.Code != expectedStatus {
					t.Fatalf("%s %s for %s: expected status %d, got %d",
						endpoint.method, endpoint.path, role.name, expectedStatus, response.Code)
				}
			})
		}
	}
}

func TestRequirePermissionRedirectsAnonymousRequests(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/sales/orders", nil)
	response := httptest.NewRecorder()
	handler := RequirePermission(domain.ModSalesOrder, domain.ActionRead, http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) {
			t.Fatal("protected handler ran for an anonymous request")
		},
	))

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status %d, got %d", http.StatusSeeOther, response.Code)
	}
	if got := response.Header().Get("Location"); got != "/login" {
		t.Fatalf("expected redirect to /login, got %q", got)
	}
}

func TestRequireAuditAccess(t *testing.T) {
	tests := []struct {
		name       string
		user       *domain.User
		wantStatus int
	}{
		{name: "superadmin", user: &domain.User{RoleCode: domain.RoleSuperadmin}, wantStatus: http.StatusOK},
		{name: "direktur", user: &domain.User{RoleCode: domain.RoleDirektur}, wantStatus: http.StatusOK},
		{name: "manager", user: &domain.User{RoleCode: domain.RoleManager}, wantStatus: http.StatusForbidden},
		{name: "anonymous", wantStatus: http.StatusSeeOther},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/admin/audit", nil)
			if test.user != nil {
				request = withACLContext(request, test.user, nil)
			}
			response := httptest.NewRecorder()
			RequireAuditAccess(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			})).ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

func TestRequireAnyPermissionAcceptsUserOverride(t *testing.T) {
	user := &domain.User{RoleCode: domain.RoleManager}
	permissions := map[string]domain.PermissionSet{
		domain.ModMasterPrice: {Update: true},
	}
	request := httptest.NewRequest(http.MethodPost, "/master/prices", nil)
	request = withACLContext(request, user, permissions)
	response := httptest.NewRecorder()
	handler := RequireAnyPermission(
		domain.ModMasterPrice,
		[]string{domain.ActionCreate, domain.ActionUpdate},
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d for update override, got %d", http.StatusOK, response.Code)
	}
}

func withACLContext(
	request *http.Request,
	user *domain.User,
	permissions map[string]domain.PermissionSet,
) *http.Request {
	ctx := context.WithValue(request.Context(), ctxUserKey, user)
	ctx = context.WithValue(ctx, ctxPermissionsKey, permissions)
	return request.WithContext(ctx)
}
