package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

type Milestone5Handler struct {
	m5       *service.Milestone5Service
	renderer *Renderer
}

func NewMilestone5Handler(m5 *service.Milestone5Service, renderer *Renderer) *Milestone5Handler {
	return &Milestone5Handler{m5: m5, renderer: renderer}
}

func (h *Milestone5Handler) ListTax(w http.ResponseWriter, r *http.Request) {
	list, err := h.m5.ListTaxSettings(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Master Pajak", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "master_tax.html", "Master Pajak", "master_tax", map[string]any{"TaxSettings": list})
}

func parseDate(raw string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(raw), db.WIB())
}

func (h *Milestone5Handler) CreateTax(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Form tidak valid")
		return
	}
	ppn, ppnErr := financial.ParseAmount(r.FormValue("ppn_rate"))
	pph, pphErr := financial.ParseAmount(r.FormValue("pph22_rate"))
	if ppnErr != nil || pphErr != nil || ppn.IsNegative() || pph.IsNegative() {
		redirectWithMsg(w, r, "/master/taxes", "error", "Tarif pajak harus non-negatif, maksimal dua desimal, dan dalam batas database")
		return
	}
	date, err := parseDate(r.FormValue("effective_date"))
	if err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Tanggal efektif tidak valid")
		return
	}
	active := r.FormValue("is_active") == "true"
	t := &domain.TaxSetting{PPNRate: ppn, PPh22Rate: pph, EffectiveDate: date, Description: r.FormValue("description"), IsActive: active}
	if err := h.m5.CreateTax(r.Context(), t, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Gagal menyimpan tarif pajak: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/taxes", "success", "Konfigurasi pajak berhasil ditambahkan")
}

func (h *Milestone5Handler) UpdateTax(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/taxes", "error", "ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Form tidak valid")
		return
	}
	ppn, ppnErr := financial.ParseAmount(r.FormValue("ppn_rate"))
	pph, pphErr := financial.ParseAmount(r.FormValue("pph22_rate"))
	if ppnErr != nil || pphErr != nil || ppn.IsNegative() || pph.IsNegative() {
		redirectWithMsg(w, r, "/master/taxes", "error", "Tarif pajak harus non-negatif, maksimal dua desimal, dan dalam batas database")
		return
	}
	date, err := parseDate(r.FormValue("effective_date"))
	if err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Tanggal efektif tidak valid")
		return
	}
	t := &domain.TaxSetting{ID: id, PPNRate: ppn, PPh22Rate: pph, EffectiveDate: date, Description: r.FormValue("description"), IsActive: r.FormValue("is_active") == "true"}
	if err := h.m5.UpdateTax(r.Context(), t, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Gagal update pajak: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/taxes", "success", "Konfigurasi pajak berhasil diperbarui")
}

func (h *Milestone5Handler) SetTaxActive(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/taxes", "error", "ID tidak valid")
		return
	}
	active := r.PathValue("action") == "activate"
	if err := h.m5.SetTaxActive(r.Context(), id, active, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Gagal mengubah status pajak: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/taxes", "success", "Status konfigurasi pajak berhasil diubah")
}

func (h *Milestone5Handler) DeleteTax(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/taxes", "error", "ID tidak valid")
		return
	}
	if err := h.m5.DeleteTax(r.Context(), id, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/taxes", "error", "Gagal menghapus pajak: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/taxes", "success", "Konfigurasi pajak berhasil dihapus")
}

func (h *Milestone5Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	list, err := h.m5.ListInvoices(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat invoice", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "sales_invoice.html", "Sales Invoice", "sales_invoice", map[string]any{"Invoices": list})
}

func (h *Milestone5Handler) ShowCreateInvoice(w http.ResponseWriter, r *http.Request) {
	options, err := h.m5.ListEligibleInvoices(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat SO eligible", http.StatusInternalServerError)
		return
	}
	tax, err := h.m5.GetActiveTax(r.Context())
	if err != nil {
		http.Error(w, "konfigurasi pajak aktif belum tersedia", http.StatusInternalServerError)
		return
	}
	selectedID, _ := strconv.ParseInt(r.URL.Query().Get("so_id"), 10, 64)
	var selected *domain.InvoiceOption
	for i := range options {
		if options[i].ID == selectedID {
			selected = &options[i]
			break
		}
	}
	if selected != nil {
		selected.Items, err = h.m5.GetEligibleInvoiceItems(r.Context(), selected.ID)
		if err != nil {
			http.Error(w, "gagal memuat rincian item SO", http.StatusInternalServerError)
			return
		}
	}
	var wapuPreview, nonWAPUPreview domain.InvoiceTaxAmounts
	if selected != nil {
		wapuPreview, err = service.CalculateInvoiceTax(selected.Items, tax.PPNRate, tax.PPh22Rate, "WAPU")
		if err == nil {
			nonWAPUPreview, err = service.CalculateInvoiceTax(selected.Items, tax.PPNRate, tax.PPh22Rate, "NON_WAPU")
		}
		if err != nil || !wapuPreview.Gross.Equal(selected.Gross) {
			http.Error(w, "gagal menghitung preview pajak", http.StatusInternalServerError)
			return
		}
	}
	h.renderer.RenderPage(w, r, "sales_invoice_form.html", "Tambah Sales Invoice", "sales_invoice", map[string]any{
		"EligibleSO": options, "Selected": selected, "Tax": tax, "WAPUPreview": wapuPreview,
		"NonWAPUPreview": nonWAPUPreview, "Today": db.NowWIB().Format("2006-01-02"),
	})
}

func (h *Milestone5Handler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/sales/invoices/create", "error", "Form tidak valid")
		return
	}
	soID, _ := strconv.ParseInt(r.FormValue("so_id"), 10, 64)
	date, err := parseDate(r.FormValue("invoice_date"))
	if err != nil {
		redirectWithMsg(w, r, "/sales/invoices/create", "error", "Tanggal invoice tidak valid")
		return
	}
	taxType := r.FormValue("tax_type")
	inv, err := h.m5.CreateInvoice(r.Context(), soID, date, taxType, r.FormValue("notes"), user.ID)
	if err != nil {
		redirectWithMsg(w, r, "/sales/invoices/create", "error", "Gagal membuat invoice: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/sales/invoices", "success", fmt.Sprintf("Invoice %s berhasil diterbitkan", inv.InvoiceNumber))
}

func (h *Milestone5Handler) InvoiceDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/invoices", "error", "ID tidak valid")
		return
	}
	inv, err := h.m5.GetInvoice(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/sales/invoices", "error", "Invoice tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "sales_invoice_detail.html", "Detail Sales Invoice", "sales_invoice", map[string]any{"Invoice": inv})
}

func (h *Milestone5Handler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/invoices", "error", "ID tidak valid")
		return
	}
	status := r.FormValue("payment_status")
	if err := h.m5.UpdatePaymentStatus(r.Context(), id, status, user.ID); err != nil {
		redirectWithMsg(w, r, "/sales/invoices", "error", "Gagal update status pembayaran: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/sales/invoices", "success", "Status pembayaran berhasil diperbarui")
}
