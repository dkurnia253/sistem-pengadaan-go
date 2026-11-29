package handler

import (
	"net/http"

	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

// ProfileHandler handles self-service profile and password updates.
type ProfileHandler struct {
	auth     *service.AuthService
	renderer *Renderer
}

// NewProfileHandler creates a ProfileHandler.
func NewProfileHandler(auth *service.AuthService, renderer *Renderer) *ProfileHandler {
	return &ProfileHandler{auth: auth, renderer: renderer}
}

func (h *ProfileHandler) Show(w http.ResponseWriter, r *http.Request) {
	h.renderer.RenderPage(w, r, "profile.html", "User Profile", "profile", nil)
}

func (h *ProfileHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/profile", "error", "Form tidak valid")
		return
	}

	err := h.auth.UpdateProfile(
		r.Context(),
		user.ID,
		r.FormValue("username"),
		r.FormValue("full_name"),
		r.FormValue("email"),
		r.FormValue("phone"),
		r.FormValue("bio_title"),
	)
	if err != nil {
		redirectWithMsg(w, r, "/profile", "error", "Gagal memperbarui profil: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/profile", "success", "Profil berhasil diperbarui")
}

func (h *ProfileHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/profile", "error", "Form tidak valid")
		return
	}

	err := h.auth.ChangePassword(
		r.Context(),
		user.ID,
		r.FormValue("current_password"),
		r.FormValue("new_password"),
	)
	if err != nil {
		redirectWithMsg(w, r, "/profile", "error", err.Error())
		return
	}
	redirectWithMsg(w, r, "/profile", "success", "Password berhasil diubah")
}
