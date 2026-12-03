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

type salesOrderFormItem struct {
	ProductID int64
	Qty       string
	UnitPrice string
	Duplicate bool
}

type SalesHandler struct {
	sales    *service.SalesService
	renderer *Renderer
}

func NewSalesHandler(sales *service.SalesService, renderer *Renderer) *SalesHandler {
	return &SalesHandler{sales: sales, renderer: renderer}
}

func parseSOItems(r *http.Request) ([]domain.SalesOrderItem, []salesOrderFormItem, error) {
	if err := r.ParseForm(); err != nil {
		return nil, nil, err
	}
	ids := r.Form["product_id"]
	qtys := r.Form["qty"]
	prices := r.Form["unit_price"]
	rowCount := max(len(ids), len(qtys), len(prices))
	if rowCount == 0 {
		return nil, nil, fmt.Errorf("minimal satu item SO wajib diisi")
	}
	formItems := make([]salesOrderFormItem, 0, rowCount)
	items := make([]domain.SalesOrderItem, 0, rowCount)
	counts := make(map[int64]int, rowCount)
	var parseErr error
	for i := 0; i < rowCount; i++ {
		var rawID, rawQty, rawPrice string
		if i < len(ids) {
			rawID = ids[i]
		}
		if i < len(qtys) {
			rawQty = qtys[i]
		}
		if i < len(prices) {
			rawPrice = prices[i]
		}
		productID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil && parseErr == nil {
			parseErr = fmt.Errorf("produk pada item %d tidak valid", i+1)
		}
		qty, err := strconv.Atoi(rawQty)
		if err != nil && parseErr == nil {
			parseErr = fmt.Errorf("qty pada item %d tidak valid", i+1)
		}
		price, err := financial.ParseAmount(rawPrice)
		if err != nil && parseErr == nil {
			parseErr = fmt.Errorf("harga pada item %d tidak valid atau memiliki lebih dari dua desimal", i+1)
		}
		formItems = append(formItems, salesOrderFormItem{ProductID: productID, Qty: rawQty, UnitPrice: rawPrice})
		items = append(items, domain.SalesOrderItem{ProductID: productID, Qty: qty, UnitPrice: price})
		counts[productID]++
	}
	if len(ids) != len(qtys) || len(ids) != len(prices) {
		parseErr = fmt.Errorf("item SO tidak lengkap")
	}
	for i := range formItems {
		formItems[i].Duplicate = formItems[i].ProductID > 0 && counts[formItems[i].ProductID] > 1
	}
	return items, formItems, parseErr
}

func (h *SalesHandler) renderSalesOrderForm(w http.ResponseWriter, r *http.Request, mode string, so *domain.SalesOrder, form map[string]any, status int) {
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
	data := map[string]any{
		"Mode": mode, "SO": so, "Customers": customers, "Products": products,
		"Today": db.NowWIB().Format("2006-01-02"),
	}
	for key, value := range form {
		data[key] = value
	}
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	title := "Tambah Sales Order"
	if mode == "edit" {
		title = "Edit Sales Order"
	}
	h.renderer.RenderPage(w, r, "sales_order_form.html", title, "sales_order", data)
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
	h.renderSalesOrderForm(w, r, "create", nil, nil, http.StatusOK)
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
	items, formItems, itemErr := parseSOItems(r)
	customerID, customerErr := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	soDate, err := parseSODate(r.FormValue("so_date"))
	formErr := firstError(itemErr, customerErr, err)
	form := salesOrderFormValues(r, customerID, formItems, formErr)
	if formErr != nil {
		h.renderSalesOrderForm(w, r, "create", nil, form, http.StatusUnprocessableEntity)
		return
	}
	so := &domain.SalesOrder{SODate: soDate, CustomerID: customerID, Notes: r.FormValue("notes"), Items: items}
	if err := h.sales.CreateSalesOrder(r.Context(), so, user.ID); err != nil {
		form["FormError"] = "Gagal membuat SO: " + err.Error()
		h.renderSalesOrderForm(w, r, "create", nil, form, http.StatusUnprocessableEntity)
		return
	}
	redirectWithMsg(w, r, "/sales/orders", "success", fmt.Sprintf("SO %s berhasil dibuat", so.SONumber))
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func salesOrderFormValues(r *http.Request, customerID int64, items []salesOrderFormItem, err error) map[string]any {
	hasDuplicate := false
	for _, item := range items {
		hasDuplicate = hasDuplicate || item.Duplicate
	}
	values := map[string]any{
		"HasForm": true, "FormCustomerID": customerID, "FormSODate": r.FormValue("so_date"),
		"FormNotes": r.FormValue("notes"), "FormItems": items, "HasDuplicate": hasDuplicate,
	}
	if err != nil {
		values["FormError"] = err.Error()
	}
	return values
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
	h.renderSalesOrderForm(w, r, "edit", so, nil, http.StatusOK)
}

func (h *SalesHandler) UpdateSalesOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/orders", "error", "ID tidak valid")
		return
	}
	items, formItems, itemErr := parseSOItems(r)
	customerID, customerErr := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	soDate, err := parseSODate(r.FormValue("so_date"))
	formErr := firstError(itemErr, customerErr, err)
	form := salesOrderFormValues(r, customerID, formItems, formErr)
	if formErr != nil {
		so, getErr := h.sales.GetSalesOrder(r.Context(), id)
		if getErr != nil {
			http.Error(w, "gagal memuat Sales Order", http.StatusInternalServerError)
			return
		}
		h.renderSalesOrderForm(w, r, "edit", so, form, http.StatusUnprocessableEntity)
		return
	}
	so := &domain.SalesOrder{ID: id, SODate: soDate, CustomerID: customerID, Notes: r.FormValue("notes"), Items: items}
	if err := h.sales.UpdateSalesOrder(r.Context(), so, user.ID); err != nil {
		form["FormError"] = "Gagal update SO: " + err.Error()
		current, getErr := h.sales.GetSalesOrder(r.Context(), id)
		if getErr != nil {
			http.Error(w, "gagal memuat Sales Order", http.StatusInternalServerError)
			return
		}
		h.renderSalesOrderForm(w, r, "edit", current, form, http.StatusUnprocessableEntity)
		return
	}
	redirectWithMsg(w, r, "/sales/orders", "success", "Sales Order berhasil diperbarui")
}

func (h *SalesHandler) SalesOrderDetail(w http.ResponseWriter, r *http.Request) {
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
	h.renderer.RenderPage(w, r, "sales_order_detail.html", "Detail Sales Order", "sales_order", map[string]any{"SO": so})
}

func (h *SalesHandler) CancelSalesOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/sales/orders", "error", "ID tidak valid")
		return
	}
	if err := h.sales.CancelSalesOrder(r.Context(), id, r.FormValue("cancel_reason"), user.ID); err != nil {
		redirectWithMsg(w, r, "/sales/orders", "error", "Gagal membatalkan SO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/sales/orders", "success", "Sales Order berhasil dibatalkan")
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
		so, err = h.sales.GetSalesOrderForDelivery(r.Context(), selectedID)
		if err != nil {
			redirectWithMsg(w, r, "/warehouse/delivery-notes/create", "error", "Sales Order tidak ditemukan atau tidak aktif")
			return
		}
	}
	h.renderer.RenderPage(w, r, "delivery_note_form.html", "Tambah Delivery Note", "delivery_note", map[string]any{
		"SalesOrders": orders, "SO": so, "Today": db.NowWIB().Format("2006-01-02"),
	})
}

func (h *SalesHandler) CreateDeliveryNote(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/warehouse/delivery-notes/create", "error", "Form tidak valid")
		return
	}
	soID, err := strconv.ParseInt(r.FormValue("so_id"), 10, 64)
	if err != nil || soID <= 0 {
		redirectWithMsg(w, r, "/warehouse/delivery-notes/create", "error", "Sales Order wajib dipilih")
		return
	}
	deliveryDate, err := parseDate(r.FormValue("delivery_date"))
	if err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/warehouse/delivery-notes/create?so_id=%d", soID), "error", "Tanggal pengiriman tidak valid")
		return
	}
	ids := r.Form["so_item_id"]
	qtys := r.Form["qty"]
	if len(ids) == 0 || len(ids) != len(qtys) {
		redirectWithMsg(w, r, fmt.Sprintf("/warehouse/delivery-notes/create?so_id=%d", soID), "error", "Item pengiriman tidak lengkap")
		return
	}
	items := make([]domain.DeliveryNoteItem, 0, len(ids))
	for i, id := range ids {
		soItemID, parseErr := strconv.ParseInt(id, 10, 64)
		if parseErr != nil {
			redirectWithMsg(w, r, fmt.Sprintf("/warehouse/delivery-notes/create?so_id=%d", soID), "error", "Item pengiriman tidak valid")
			return
		}
		qty, parseErr := strconv.Atoi(qtys[i])
		if parseErr != nil {
			redirectWithMsg(w, r, fmt.Sprintf("/warehouse/delivery-notes/create?so_id=%d", soID), "error", "Qty pengiriman tidak valid")
			return
		}
		items = append(items, domain.DeliveryNoteItem{SOItemID: soItemID, Qty: qty})
	}
	dn, err := h.sales.CreateDeliveryNote(r.Context(), soID, deliveryDate, r.FormValue("courier_name"), items, r.FormValue("notes"), user.ID)
	if err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/warehouse/delivery-notes/create?so_id=%d", soID), "error", "Gagal membuat DN: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/warehouse/delivery-notes", "success", fmt.Sprintf("Delivery Note %s berhasil dibuat", dn.DNNumber))
}

func (h *SalesHandler) DeliveryNoteDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/warehouse/delivery-notes", "error", "ID tidak valid")
		return
	}
	dn, err := h.sales.GetDeliveryNote(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/warehouse/delivery-notes", "error", "Delivery Note tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "delivery_note_detail.html", "Detail Delivery Note", "delivery_note", map[string]any{"DN": dn})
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
