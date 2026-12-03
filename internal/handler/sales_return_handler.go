package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

type SalesReturnHandler struct {
	sr       *service.SalesReturnService
	renderer *Renderer
}

func NewSalesReturnHandler(sr *service.SalesReturnService, renderer *Renderer) *SalesReturnHandler {
	return &SalesReturnHandler{sr: sr, renderer: renderer}
}

func (h *SalesReturnHandler) LookupSalesOrders(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup sales return SO", h.sr.SearchEligibleSalesOrders)
}

func (h *SalesReturnHandler) ListSalesReturns(w http.ResponseWriter, r *http.Request) {
	list, err := h.sr.ListSalesReturns(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat daftar Sales Return", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "sales_return.html", "Sales Return", "sales_return", map[string]any{
		"SalesReturns": list,
	})
}

type srFormRowState struct {
	GoodQty      string
	DefectiveQty string
	Reason       string
	Invalid      bool
}

func (h *SalesReturnHandler) renderCreateForm(w http.ResponseWriter, r *http.Request, soID int64, form map[string]any, status int) {
	orders, err := h.sr.ListEligibleSalesOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat daftar Sales Order", http.StatusInternalServerError)
		return
	}
	var so *domain.SalesOrder
	var invInfo *domain.SalesReturnInvoiceInfo
	if soID > 0 {
		so, invInfo, err = h.sr.GetSalesOrderForReturn(r.Context(), soID)
		if err != nil {
			if status == http.StatusOK {
				redirectWithMsg(w, r, "/sales/returns/create", "error", "Sales Order tidak memenuhi syarat untuk retur: "+err.Error())
				return
			}
			form["Error"] = err.Error()
		}
	}
	data := map[string]any{
		"SalesOrders": orders,
		"SO":          so,
		"InvoiceInfo": invInfo,
		"Today":       db.NowWIB().Format("2006-01-02"),
		"Form":        form,
	}
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	h.renderer.RenderPage(w, r, "sales_return_form.html", "Buat Sales Return", "sales_return", data)
}

func (h *SalesReturnHandler) ShowCreateSalesReturn(w http.ResponseWriter, r *http.Request) {
	selectedID, _ := strconv.ParseInt(r.URL.Query().Get("so_id"), 10, 64)
	form := map[string]any{
		"SRDate": db.NowWIB().Format("2006-01-02"),
		"Rows":   map[int64]srFormRowState{},
	}
	h.renderCreateForm(w, r, selectedID, form, http.StatusOK)
}

func (h *SalesReturnHandler) CreateSalesReturn(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/sales/returns/create", "error", "Form tidak valid")
		return
	}
	soID, err := strconv.ParseInt(r.FormValue("so_id"), 10, 64)
	if err != nil || soID <= 0 {
		redirectWithMsg(w, r, "/sales/returns/create", "error", "Sales Order wajib dipilih")
		return
	}

	rawDate := strings.TrimSpace(r.FormValue("sr_date"))
	notes := r.FormValue("notes")
	createCN := r.FormValue("create_credit_note") == "1" || r.FormValue("create_credit_note") == "on" || r.FormValue("create_credit_note") == "true"

	ids := r.Form["so_item_id"]
	goodQtys := r.Form["good_qty"]
	defectiveQtys := r.Form["defective_qty"]
	reasons := r.Form["item_reason"]

	rowStates := make(map[int64]srFormRowState, len(ids))
	form := map[string]any{
		"SRDate":           rawDate,
		"Notes":            notes,
		"CreateCreditNote": createCN,
		"Rows":             rowStates,
	}

	items := make([]domain.SalesReturnItem, 0, len(ids))
	var parseErr error
	for i, rawID := range ids {
		soItemID, idErr := strconv.ParseInt(rawID, 10, 64)
		var rawGood, rawDef, rawReason string
		if i < len(goodQtys) {
			rawGood = strings.TrimSpace(goodQtys[i])
		}
		if i < len(defectiveQtys) {
			rawDef = strings.TrimSpace(defectiveQtys[i])
		}
		if i < len(reasons) {
			rawReason = reasons[i]
		}
		if rawGood == "" {
			rawGood = "0"
		}
		if rawDef == "" {
			rawDef = "0"
		}
		rowState := srFormRowState{
			GoodQty:      rawGood,
			DefectiveQty: rawDef,
			Reason:       rawReason,
		}
		goodQty, gErr := strconv.Atoi(rawGood)
		defQty, dErr := strconv.Atoi(rawDef)
		if idErr != nil || soItemID <= 0 || gErr != nil || dErr != nil || goodQty < 0 || defQty < 0 {
			rowState.Invalid = true
			if parseErr == nil {
				parseErr = fmt.Errorf("qty retur harus berupa bilangan bulat >= 0")
			}
		}
		if soItemID > 0 {
			rowStates[soItemID] = rowState
		}
		items = append(items, domain.SalesReturnItem{
			SOItemID:     soItemID,
			GoodQty:      goodQty,
			DefectiveQty: defQty,
			Reason:       rawReason,
		})
	}

	if parseErr != nil {
		form["Error"] = parseErr.Error()
		h.renderCreateForm(w, r, soID, form, http.StatusUnprocessableEntity)
		return
	}

	srDate, err := parseDate(rawDate)
	if err != nil {
		form["Error"] = "Tanggal Sales Return tidak valid"
		h.renderCreateForm(w, r, soID, form, http.StatusUnprocessableEntity)
		return
	}

	created, err := h.sr.CreateSalesReturn(r.Context(), &domain.SalesReturn{
		SRDate:           srDate,
		SOID:             soID,
		Notes:            notes,
		CreateCreditNote: createCN,
		Items:            items,
	}, user.ID)
	if err != nil {
		form["Error"] = "Gagal membuat Sales Return: " + err.Error()
		h.renderCreateForm(w, r, soID, form, http.StatusUnprocessableEntity)
		return
	}

	redirectWithMsg(w, r, fmt.Sprintf("/sales/returns/%d", created.ID), "success", fmt.Sprintf("Sales Return %s berhasil dibuat", created.SRNumber))
}

func (h *SalesReturnHandler) SalesReturnDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/returns", "error", "ID Sales Return tidak valid")
		return
	}
	sr, err := h.sr.GetSalesReturn(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/sales/returns", "error", "Sales Return tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "sales_return_detail.html", "Detail Sales Return", "sales_return", map[string]any{
		"SR": sr,
	})
}

func (h *SalesReturnHandler) CancelSalesReturn(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/returns", "error", "ID Sales Return tidak valid")
		return
	}
	if err := h.sr.CancelSalesReturn(r.Context(), id, r.FormValue("cancel_reason"), user.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/sales/returns/%d", id), "error", "Gagal membatalkan Sales Return: "+err.Error())
		return
	}
	redirectWithMsg(w, r, fmt.Sprintf("/sales/returns/%d", id), "success", "Sales Return berhasil dibatalkan")
}
