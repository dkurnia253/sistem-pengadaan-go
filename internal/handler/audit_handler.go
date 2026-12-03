package handler

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/service"
)

type AuditHandler struct {
	audit    *service.AuditService
	renderer *Renderer
}

func NewAuditHandler(auditService *service.AuditService, renderer *Renderer) *AuditHandler {
	return &AuditHandler{audit: auditService, renderer: renderer}
}

func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := domain.AuditLogFilter{Page: 1}
	var err error
	if raw := query.Get("start_date"); raw != "" {
		filter.StartDate, err = parseAuditDate(raw)
		if err != nil {
			http.Error(w, "Tanggal mulai tidak valid", http.StatusBadRequest)
			return
		}
	}
	if raw := query.Get("end_date"); raw != "" {
		filter.EndDate, err = parseAuditDate(raw)
		if err != nil {
			http.Error(w, "Tanggal akhir tidak valid", http.StatusBadRequest)
			return
		}
	}
	if raw := query.Get("user_id"); raw != "" {
		filter.UserID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || filter.UserID < 1 {
			http.Error(w, "Filter user tidak valid", http.StatusBadRequest)
			return
		}
	}
	if raw := query.Get("page"); raw != "" {
		filter.Page, err = strconv.Atoi(raw)
		if err != nil || filter.Page < 1 || filter.Page > 1_000_000 {
			http.Error(w, "Halaman tidak valid", http.StatusBadRequest)
			return
		}
	}
	filter.Action = query.Get("action")
	filter.Entity = query.Get("entity")

	result, err := h.audit.List(r.Context(), filter)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAuditFilter) {
			http.Error(w, "Filter audit log tidak valid", http.StatusBadRequest)
			return
		}
		http.Error(w, "Gagal memuat audit log", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "audit_log.html", "Audit Log", "audit_log", map[string]any{
		"AuditPage": result,
		"PrevURL":   auditPageURL(result.Filter, result.Page-1),
		"NextURL":   auditPageURL(result.Filter, result.Page+1),
	})
}

func parseAuditDate(raw string) (*time.Time, error) {
	value, err := time.ParseInLocation("2006-01-02", raw, db.WIB())
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func auditPageURL(filter domain.AuditLogFilter, page int) string {
	query := url.Values{}
	if filter.StartDate != nil {
		query.Set("start_date", filter.StartDate.In(db.WIB()).Format("2006-01-02"))
	}
	if filter.EndDate != nil {
		query.Set("end_date", filter.EndDate.In(db.WIB()).Format("2006-01-02"))
	}
	if filter.UserID > 0 {
		query.Set("user_id", strconv.FormatInt(filter.UserID, 10))
	}
	if filter.Action != "" {
		query.Set("action", filter.Action)
	}
	if filter.Entity != "" {
		query.Set("entity", filter.Entity)
	}
	query.Set("page", strconv.Itoa(page))
	return "/admin/audit?" + query.Encode()
}
