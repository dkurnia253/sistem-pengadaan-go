package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

// AuthHandler handles login, logout, and home dashboard rendering.
type AuthHandler struct {
	auth     *service.AuthService
	authMW   *middleware.AuthMiddleware
	renderer *Renderer
	m5       *service.Milestone5Service
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(auth *service.AuthService, authMW *middleware.AuthMiddleware, renderer *Renderer, m5 *service.Milestone5Service) *AuthHandler {
	return &AuthHandler{auth: auth, authMW: authMW, renderer: renderer, m5: m5}
}

func (h *AuthHandler) ShowLogin(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookieName); err == nil && c.Value != "" {
		if _, _, err := h.auth.AuthenticateSession(r.Context(), c.Value); err == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	h.renderer.RenderLogin(w, r, http.StatusOK, map[string]any{})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.renderer.RenderLogin(w, r, http.StatusBadRequest, map[string]any{"Error": "Form tidak valid"})
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	previousSessionToken := ""
	if cookie, err := r.Cookie(middleware.SessionCookieName); err == nil {
		previousSessionToken = cookie.Value
	}
	token, _, err := h.auth.Login(r.Context(), username, password, previousSessionToken)
	if err != nil {
		message := "Login tidak dapat diproses. Silakan coba kembali."
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidCredentials) {
			status = http.StatusUnauthorized
			message = "Username atau password salah."
		} else {
			log.Printf("login: authentication failed: %v", err)
		}
		h.renderer.RenderLogin(w, r, status, map[string]any{"Error": message, "Username": username})
		return
	}

	h.authMW.SetSessionCookie(w, token)
	h.authMW.ClearLoginCSRFCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookieName); err == nil && c.Value != "" {
		if err := h.auth.Logout(r.Context(), c.Value); err != nil {
			log.Printf("logout: failed to delete active session: %v", err)
		}
	}
	h.authMW.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *AuthHandler) Home(w http.ResponseWriter, r *http.Request) {
	filter := domain.DashboardFilter{}
	startDate := strings.TrimSpace(r.URL.Query().Get("start_date"))
	endDate := strings.TrimSpace(r.URL.Query().Get("end_date"))
	if startDate != "" {
		parsed, err := parseDate(startDate)
		if err != nil {
			http.Error(w, "tanggal awal tidak valid", http.StatusBadRequest)
			return
		}
		filter.StartDate = &parsed
	}
	if endDate != "" {
		parsed, err := parseDate(endDate)
		if err != nil {
			http.Error(w, "tanggal akhir tidak valid", http.StatusBadRequest)
			return
		}
		filter.EndDate = &parsed
	}
	dashboard, err := h.m5.GetDashboard(r.Context(), filter)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDashboardRange) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("dashboard: load metrics: %v", err)
		http.Error(w, "gagal memuat dashboard", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "home.html", "Dashboard Penjualan", "dashboard", map[string]any{
		"Dashboard": dashboard, "StartDate": startDate, "EndDate": endDate,
	})
}
