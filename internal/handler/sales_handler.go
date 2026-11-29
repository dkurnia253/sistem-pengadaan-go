package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

type SalesHandler struct {
	sales    *service.SalesService
	renderer *Renderer
}

func NewSalesHandler(sales *service.SalesService, renderer *Renderer) *SalesHandler {
	return &SalesHandler{sales: sales, renderer: renderer}
}

func parseSOItems(r *http.Request) ([]domain.SalesOrderItem, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	ids := r.Form["product_id"]
	qtys := r.Form["qty"]
	prices := r.Form["unit_price"]
	if len(ids) == 0 || len(ids) != len(qtys) || len(ids) != len(prices) {
		return nil, fmt.Errorf("item SO tidak lengkap")
	}
	items := make([]domain.SalesOrderItem, 0, len(ids))
	for i, id := range ids {
		productID, _ := strconv.ParseInt(id, 10, 64)
		qty, _ := strconv.Atoi(qtys[i])
		price, _ := strconv.ParseFloat(prices[i], 64)
		items = append(items, domain.SalesOrderItem{ProductID: productID, Qty: qty, UnitPrice: price})
	}
	return items, nil
}

func (h *SalesHandler) ListSalesOrders(w http.ResponseWriter, r *http.Request) {
	list, err := h.sales.ListSalesOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Sales Order", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "sales_order.html", "Sales Order", "sales_order", map[string]any{"SalesOrders": list})
}

func (h *SalesHandler) ShowCreateSalesOrder(w http.ResponseWriter, r *http.Request) {
	customers, err := h.sales.ListCustomers(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat customer", http.StatusInternalServerError)
		return
	}
	products, err := h.sales.ListProducts(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat produk", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "sales_order_form.html", "Tambah Sales Order", "sales_order", map[string]any{"Mode": "create", "Customers": customers, "Products": products, "Today": db.NowWIB().Format("2006-01-02")})
}

func parseSODate(raw string) (time.Time, error) {
	date, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(raw), db.WIB())
	if err != nil {
		return time.Time{}, fmt.Errorf("tanggal SO tidak valid")
	}
	return date, nil
}

func (h *SalesHandler) CreateSalesOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	items, err := parseSOItems(r)
	if err != nil {
		redirectWithMsg(w, r, "/sales/orders/create", "error", err.Error())
		return
	}
	customerID, _ := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	soDate, err := parseSODate(r.FormValue("so_date"))
	if err != nil {
		redirectWithMsg(w, r, "/sales/orders/create", "error", err.Error())
		return
	}
	so := &domain.SalesOrder{SODate: soDate, CustomerID: customerID, Notes: r.FormValue("notes"), Items: items}
	if err := h.sales.CreateSalesOrder(r.Context(), so, user.ID); err != nil {
		redirectWithMsg(w, r, "/sales/orders/create", "error", "Gagal membuat SO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/sales/orders", "success", fmt.Sprintf("SO %s berhasil dibuat", so.SONumber))
}

func (h *SalesHandler) ShowEditSalesOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/orders", "error", "ID tidak valid")
		return
	}
	so, err := h.sales.GetSalesOrder(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/sales/orders", "error", "SO tidak ditemukan")
		return
	}
	if so.Status == "Cancelled" || so.DeliveryStatus == "Delivered" {
		redirectWithMsg(w, r, "/sales/orders", "error", "SO tidak dapat diedit pada status saat ini")
		return
	}
	customers, _ := h.sales.ListCustomers(r.Context())
	products, _ := h.sales.ListProducts(r.Context())
	h.renderer.RenderPage(w, r, "sales_order_form.html", "Edit Sales Order", "sales_order", map[string]any{"Mode": "edit", "SO": so, "Customers": customers, "Products": products, "Today": db.NowWIB().Format("2006-01-02")})
}

func (h *SalesHandler) UpdateSalesOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/orders", "error", "ID tidak valid")
		return
	}
	items, err := parseSOItems(r)
	if err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/sales/orders/%d/edit", id), "error", err.Error())
		return
	}
	customerID, _ := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	soDate, err := parseSODate(r.FormValue("so_date"))
	if err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/sales/orders/%d/edit", id), "error", err.Error())
		return
	}
	so := &domain.SalesOrder{ID: id, SODate: soDate, CustomerID: customerID, Notes: r.FormValue("notes"), Items: items}
	if err := h.sales.UpdateSalesOrder(r.Context(), so, user.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/sales/orders/%d/edit", id), "error", "Gagal update SO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/sales/orders", "success", "Sales Order berhasil diperbarui")
}

func (h *SalesHandler) ListDeliveryNotes(w http.ResponseWriter, r *http.Request) {
	list, err := h.sales.ListDeliveryNotes(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Delivery Note", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "delivery_note.html", "Pengiriman / Delivery Note", "delivery_note", map[string]any{"DeliveryNotes": list})
}

func (h *SalesHandler) ShowCreateDeliveryNote(w http.ResponseWriter, r *http.Request) {
	orders, err := h.sales.ListActiveSalesOrdersForDelivery(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat SO", http.StatusInternalServerError)
		return
	}
	selectedID, _ := strconv.ParseInt(r.URL.Query().Get("so_id"), 10, 64)
	var so *domain.SalesOrder
	if selectedID > 0 {
		so, _ = h.sales.GetSalesOrderForDelivery(r.Context(), selectedID)
	}
	h.renderer.RenderPage(w, r, "delivery_note_form.html", "Tambah Delivery Note", "delivery_note", map[string]any{"SalesOrders": orders, "SO": so})
}

func (h *SalesHandler) CreateDeliveryNote(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/warehouse/delivery-notes/create", "error", "Form tidak valid")
		return
	}
	soID, _ := strconv.ParseInt(r.FormValue("so_id"), 10, 64)
	ids := r.Form["so_item_id"]
	qtys := r.Form["qty"]
	items := make([]domain.DeliveryNoteItem, 0, len(ids))
	for i, id := range ids {
		soItemID, _ := strconv.ParseInt(id, 10, 64)
		qty, _ := strconv.Atoi(qtys[i])
		items = append(items, domain.DeliveryNoteItem{SOItemID: soItemID, Qty: qty})
	}
	dn, err := h.sales.CreateDeliveryNote(r.Context(), soID, items, r.FormValue("notes"), user.ID)
	if err != nil {
		redirectWithMsg(w, r, "/warehouse/delivery-notes/create?so_id="+strconv.FormatInt(soID, 10), "error", "Gagal membuat DN: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/warehouse/delivery-notes", "success", fmt.Sprintf("Delivery Note %s berhasil dibuat", dn.DNNumber))
}

func (h *SalesHandler) ConfirmDelivered(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/warehouse/delivery-notes", "error", "ID tidak valid")
		return
	}
	if err := h.sales.ConfirmDelivered(r.Context(), id, user.ID); err != nil {
		redirectWithMsg(w, r, "/warehouse/delivery-notes", "error", "Gagal konfirmasi Delivered: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/warehouse/delivery-notes", "success", "Delivery Note berhasil dikonfirmasi Delivered")
}

func (h *SalesHandler) CancelDelivered(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/warehouse/delivery-notes", "error", "ID tidak valid")
		return
	}
	if err := h.sales.CancelDelivered(r.Context(), id, r.FormValue("cancel_reason"), user.ID); err != nil {
		redirectWithMsg(w, r, "/warehouse/delivery-notes", "error", "Gagal membatalkan DN: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/warehouse/delivery-notes", "success", "Delivery Note Delivered berhasil dibatalkan")
}

func (h *SalesHandler) SalesReturnPlaceholder(w http.ResponseWriter, r *http.Request) {
	h.renderer.RenderPage(w, r, "under_development.html", "Sales Return", "sales_return", map[string]any{"ModuleName": "Sales Return", "ModuleCode": "sales_return"})
}
func (h *SalesHandler) PurchaseReturnPlaceholder(w http.ResponseWriter, r *http.Request) {
	h.renderer.RenderPage(w, r, "under_development.html", "Purchase Return", "purchase_return", map[string]any{"ModuleName": "Purchase Return", "ModuleCode": "purchase_return"})
}
