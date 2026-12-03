package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

// ACLHandler handles SUPERADMIN-only user and permission management.
type ACLHandler struct {
	acl      *service.ACLService
	renderer *Renderer
}

// NewACLHandler creates an ACLHandler.
func NewACLHandler(acl *service.ACLService, renderer *Renderer) *ACLHandler {
	return &ACLHandler{acl: acl, renderer: renderer}
}

func (h *ACLHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.acl.ListUsers(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat daftar user", http.StatusInternalServerError)
		return
	}
	roles, err := h.acl.ListActiveRoles(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat daftar role", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "acl_users.html", "Master User (ACL)", "acl_users", map[string]any{
		"Users": users,
		"Roles": roles,
	})
}

func (h *ACLHandler) ListRolesManagement(w http.ResponseWriter, r *http.Request) {
	roles, err := h.acl.ListRoles(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat daftar role", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "master_role.html", "Master Role", "master_role", map[string]any{"Roles": roles})
}

func (h *ACLHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/admin/roles", "error", "Form tidak valid")
		return
	}
	role := &domain.Role{Code: r.FormValue("code"), Name: r.FormValue("name"), Description: r.FormValue("description")}
	if err := h.acl.CreateRole(r.Context(), role, actor.ID); err != nil {
		redirectWithMsg(w, r, "/admin/roles", "error", "Gagal membuat role: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/admin/roles", "success", "Role berhasil dibuat")
}

func (h *ACLHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/admin/roles", "error", "ID role tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/admin/roles", "error", "Form tidak valid")
		return
	}
	role := &domain.Role{ID: id, Name: r.FormValue("name"), Description: r.FormValue("description")}
	if err := h.acl.UpdateRole(r.Context(), role, actor.ID); err != nil {
		redirectWithMsg(w, r, "/admin/roles", "error", "Gagal memperbarui role: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/admin/roles", "success", "Role berhasil diperbarui")
}

func (h *ACLHandler) SetRoleActive(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/admin/roles", "error", "ID role tidak valid")
		return
	}
	action := r.PathValue("action")
	if action != "activate" && action != "deactivate" {
		http.Error(w, "aksi status role tidak valid", http.StatusBadRequest)
		return
	}
	active := action == "activate"
	actor := middleware.CurrentUser(r.Context())
	if err := h.acl.SetRoleActive(r.Context(), id, active, actor.ID); err != nil {
		redirectWithMsg(w, r, "/admin/roles", "error", "Gagal mengubah status role: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/admin/roles", "success", "Status role berhasil diperbarui")
}

func (h *ACLHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "Form tidak valid")
		return
	}
	roleID, err := strconv.ParseInt(r.FormValue("role_id"), 10, 64)
	if err != nil || roleID <= 0 {
		redirectWithMsg(w, r, "/acl/users", "error", "Role tidak valid")
		return
	}

	_, err = h.acl.CreateUser(
		r.Context(),
		r.FormValue("username"),
		r.FormValue("password"),
		r.FormValue("full_name"),
		r.FormValue("email"),
		r.FormValue("phone"),
		r.FormValue("bio_title"),
		roleID,
		true,
		actor.ID,
	)
	if err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "Gagal membuat user: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/acl/users", "success", "User berhasil dibuat")
}

func (h *ACLHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || userID <= 0 {
		redirectWithMsg(w, r, "/acl/users", "error", "User ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "Form tidak valid")
		return
	}
	roleID, err := strconv.ParseInt(r.FormValue("role_id"), 10, 64)
	if err != nil || roleID <= 0 {
		redirectWithMsg(w, r, "/acl/users", "error", "Role tidak valid")
		return
	}
	isActive := r.FormValue("is_active") == "true"

	if err := h.acl.UpdateUser(
		r.Context(),
		userID,
		roleID,
		isActive,
		r.FormValue("full_name"),
		r.FormValue("email"),
		r.FormValue("phone"),
		r.FormValue("bio_title"),
		actor.ID,
	); err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "Gagal memperbarui user: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/acl/users", "success", "Data user berhasil diperbarui")
}

func (h *ACLHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || userID <= 0 {
		redirectWithMsg(w, r, "/acl/users", "error", "User ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "Form tidak valid")
		return
	}
	if err := h.acl.ResetPassword(r.Context(), userID, r.FormValue("new_password"), actor.ID); err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "Gagal reset password: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/acl/users", "success", "Password user berhasil direset")
}

func (h *ACLHandler) RolePermissions(w http.ResponseWriter, r *http.Request) {
	roles, err := h.acl.ListRoles(r.Context())
	if err != nil || len(roles) == 0 {
		http.Error(w, "gagal memuat roles", http.StatusInternalServerError)
		return
	}

	selectedRoleID := roles[0].ID
	if raw := r.URL.Query().Get("role_id"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			selectedRoleID = parsed
		}
	}

	perms, err := h.acl.GetRolePermissions(r.Context(), selectedRoleID)
	if err != nil {
		http.Error(w, "gagal memuat role permissions", http.StatusInternalServerError)
		return
	}

	h.renderer.RenderPage(w, r, "acl_roles.html", "Role Permissions (ACL)", "acl_roles", map[string]any{
		"Roles":          roles,
		"SelectedRoleID": selectedRoleID,
		"Permissions":    perms,
	})
}

func (h *ACLHandler) SaveRolePermissions(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/acl/roles", "error", "Form tidak valid")
		return
	}
	roleID, err := strconv.ParseInt(r.FormValue("role_id"), 10, 64)
	if err != nil || roleID <= 0 {
		redirectWithMsg(w, r, "/acl/roles", "error", "Role ID tidak valid")
		return
	}

	modules, err := h.acl.ListModules(r.Context())
	if err != nil {
		redirectWithMsg(w, r, "/acl/roles", "error", "Gagal memuat modul")
		return
	}

	permMap := make(map[string]domain.PermissionSet, len(modules))
	for _, m := range modules {
		permMap[m.Code] = domain.PermissionSet{
			Create: r.FormValue("perm_"+m.Code+"_create") == "on",
			Read:   r.FormValue("perm_"+m.Code+"_read") == "on",
			Update: r.FormValue("perm_"+m.Code+"_update") == "on",
			Cancel: r.FormValue("perm_"+m.Code+"_cancel") == "on",
			Delete: r.FormValue("perm_"+m.Code+"_delete") == "on",
		}
	}

	if err := h.acl.SaveRolePermissions(r.Context(), roleID, permMap, actor.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/acl/roles?role_id=%d", roleID), "error", "Gagal menyimpan permissions")
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/acl/roles?role_id=%d&success=Role+permissions+berhasil+disimpan", roleID), http.StatusSeeOther)
}

func (h *ACLHandler) UserOverrides(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || userID <= 0 {
		redirectWithMsg(w, r, "/acl/users", "error", "User ID tidak valid")
		return
	}
	targetUser, err := h.acl.GetUser(r.Context(), userID)
	if err != nil {
		redirectWithMsg(w, r, "/acl/users", "error", "User tidak ditemukan")
		return
	}
	overrides, err := h.acl.GetUserOverrides(r.Context(), userID)
	if err != nil {
		http.Error(w, "gagal memuat user overrides", http.StatusInternalServerError)
		return
	}

	h.renderer.RenderPage(w, r, "acl_user_override.html", "Per-User ACL Override", "acl_users", map[string]any{
		"TargetUser": targetUser,
		"Overrides":  overrides,
	})
}

func (h *ACLHandler) SaveUserOverrides(w http.ResponseWriter, r *http.Request) {
	actor := middleware.CurrentUser(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || userID <= 0 {
		redirectWithMsg(w, r, "/acl/users", "error", "User ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/acl/users/%d/overrides", userID), "error", "Form tidak valid")
		return
	}

	modules, err := h.acl.ListModules(r.Context())
	if err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/acl/users/%d/overrides", userID), "error", "Gagal memuat modul")
		return
	}

	overrides := make([]domain.UserPermissionOverride, 0, len(modules))
	for _, m := range modules {
		overrides = append(overrides, domain.UserPermissionOverride{
			UserID:     userID,
			ModuleCode: m.Code,
			Create:     parseTriState(r.FormValue("ov_" + m.Code + "_create")),
			Read:       parseTriState(r.FormValue("ov_" + m.Code + "_read")),
			Update:     parseTriState(r.FormValue("ov_" + m.Code + "_update")),
			Cancel:     parseTriState(r.FormValue("ov_" + m.Code + "_cancel")),
			Delete:     parseTriState(r.FormValue("ov_" + m.Code + "_delete")),
		})
	}

	if err := h.acl.SaveUserOverrides(r.Context(), userID, overrides, actor.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/acl/users/%d/overrides", userID), "error", "Gagal menyimpan override")
		return
	}
	redirectWithMsg(w, r, fmt.Sprintf("/acl/users/%d/overrides", userID), "success", "Override izin user berhasil disimpan")
}

func parseTriState(val string) *bool {
	switch val {
	case "allow":
		v := true
		return &v
	case "deny":
		v := false
		return &v
	default:
		return nil
	}
}
