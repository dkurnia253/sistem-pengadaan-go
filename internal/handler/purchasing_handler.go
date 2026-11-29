package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

type PurchasingHandler struct {
	purchasing *service.PurchasingService
	renderer   *Renderer
}

func NewPurchasingHandler(purchasing *service.PurchasingService, renderer *Renderer) *PurchasingHandler {
	return &PurchasingHandler{purchasing: purchasing, renderer: renderer}
}

func (h *PurchasingHandler) ListPurchaseOrders(w http.ResponseWriter, r *http.Request) {
	list, err := h.purchasing.ListPurchaseOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Purchase Order", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "purchase_order.html", "Purchase Order", "purchase_order", map[string]any{"PurchaseOrders": list})
}

func (h *PurchasingHandler) ShowCreatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	vendors, err := h.purchasing.ListVendors(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat vendor", http.StatusInternalServerError)
		return
	}
	products, err := h.purchasing.ListPurchaseProducts(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat produk", http.StatusInternalServerError)
		return
	}
	so, err := h.purchasing.ListActiveSalesOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Sales Order", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "purchase_order_form.html", "Tambah Purchase Order", "purchase_order", map[string]any{
		"Mode": "create", "Vendors": vendors, "Products": products, "SalesOrders": so,
	})
}

func parsePOItems(r *http.Request) ([]domain.PurchaseOrderItem, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	products := r.Form["product_id"]
	qtys := r.Form["qty"]
	prices := r.Form["unit_buy_price"]
	if len(products) == 0 || len(products) != len(qtys) || len(products) != len(prices) {
		return nil, fmt.Errorf("item PO tidak lengkap")
	}
	items := make([]domain.PurchaseOrderItem, 0, len(products))
	seen := make(map[int64]bool)
	for i, p := range products {
		productID, _ := strconv.ParseInt(p, 10, 64)
		qty, _ := strconv.Atoi(qtys[i])
		price, _ := strconv.ParseFloat(prices[i], 64)
		if seen[productID] {
			return nil, service.ErrDuplicatePOItem
		}
		seen[productID] = true
		items = append(items, domain.PurchaseOrderItem{ProductID: productID, Qty: qty, UnitBuyPrice: price})
	}
	return items, nil
}

func (h *PurchasingHandler) CreatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	items, err := parsePOItems(r)
	if err != nil {
		redirectWithMsg(w, r, "/purchasing/orders/create", "error", err.Error())
		return
	}
	vendorID, _ := strconv.ParseInt(r.FormValue("vendor_id"), 10, 64)
	soID, _ := strconv.ParseInt(r.FormValue("so_id"), 10, 64)
	po := &domain.PurchaseOrder{POType: r.FormValue("po_type"), SOID: soID, VendorID: vendorID, Notes: r.FormValue("notes"), Items: items}
	if err := h.purchasing.CreatePurchaseOrder(r.Context(), po, user.ID); err != nil {
		redirectWithMsg(w, r, "/purchasing/orders/create", "error", "Gagal membuat PO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/purchasing/orders", "success", fmt.Sprintf("PO %s berhasil dibuat", po.PONumber))
}

func (h *PurchasingHandler) ShowEditPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "ID tidak valid")
		return
	}
	po, err := h.purchasing.GetPurchaseOrder(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "PO tidak ditemukan")
		return
	}
	if po.ApprovalStatus == "Approved" || po.ApprovalStatus == "Cancelled" || po.ReceiptStatus == "Completed" {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "PO tidak dapat diedit pada status saat ini")
		return
	}
	vendors, _ := h.purchasing.ListVendors(r.Context())
	products, _ := h.purchasing.ListPurchaseProducts(r.Context())
	so, _ := h.purchasing.ListActiveSalesOrders(r.Context())
	h.renderer.RenderPage(w, r, "purchase_order_form.html", "Edit Purchase Order", "purchase_order", map[string]any{
		"Mode": "edit", "PO": po, "Vendors": vendors, "Products": products, "SalesOrders": so,
	})
}

func (h *PurchasingHandler) UpdatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "ID tidak valid")
		return
	}
	items, err := parsePOItems(r)
	if err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/purchasing/orders/%d/edit", id), "error", err.Error())
		return
	}
	vendorID, _ := strconv.ParseInt(r.FormValue("vendor_id"), 10, 64)
	soID, _ := strconv.ParseInt(r.FormValue("so_id"), 10, 64)
	po := &domain.PurchaseOrder{ID: id, POType: r.FormValue("po_type"), SOID: soID, VendorID: vendorID, Notes: r.FormValue("notes"), Items: items}
	if err := h.purchasing.UpdatePurchaseOrder(r.Context(), po, user.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/purchasing/orders/%d/edit", id), "error", "Gagal update PO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/purchasing/orders", "success", "Purchase Order berhasil diperbarui")
}

func (h *PurchasingHandler) SetPurchaseOrderStatus(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "ID tidak valid")
		return
	}
	action := r.PathValue("action")
	if action == "approve" {
		err = h.purchasing.ApprovePurchaseOrder(r.Context(), id, user.ID)
	} else {
		err = h.purchasing.RejectPurchaseOrder(r.Context(), id, user.ID)
	}
	if err != nil {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "Gagal mengubah status PO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/purchasing/orders", "success", "Status Purchase Order berhasil diperbarui")
}

func (h *PurchasingHandler) CancelPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "ID tidak valid")
		return
	}
	reason := strings.TrimSpace(r.FormValue("cancel_reason"))
	if err := h.purchasing.CancelPurchaseOrder(r.Context(), id, reason, user.ID); err != nil {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "Gagal membatalkan PO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/purchasing/orders", "success", "Purchase Order berhasil dibatalkan")
}

func (h *PurchasingHandler) ListReceiveNotes(w http.ResponseWriter, r *http.Request) {
	list, err := h.purchasing.ListReceiveNotes(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Receive Note", http.StatusInternalServerError)
		return
	}
	pos, err := h.purchasing.ListEligiblePurchaseOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat PO Approved", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "receive_note.html", "Penerimaan / Receive Note", "receive_note", map[string]any{"ReceiveNotes": list, "PurchaseOrders": pos})
}

func (h *PurchasingHandler) ShowCreateReceiveNote(w http.ResponseWriter, r *http.Request) {
	pos, err := h.purchasing.ListEligiblePurchaseOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat PO Approved", http.StatusInternalServerError)
		return
	}
	selectedID, _ := strconv.ParseInt(r.URL.Query().Get("po_id"), 10, 64)
	var po *domain.PurchaseOrder
	if selectedID > 0 {
		po, _ = h.purchasing.GetPurchaseOrder(r.Context(), selectedID)
	}
	h.renderer.RenderPage(w, r, "receive_note_form.html", "Tambah Receive Note", "receive_note", map[string]any{"PurchaseOrders": pos, "PO": po})
}

func (h *PurchasingHandler) CreateReceiveNote(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/warehouse/receive-notes/create", "error", "Form tidak valid")
		return
	}
	poID, _ := strconv.ParseInt(r.FormValue("po_id"), 10, 64)
	poItemIDs := r.Form["po_item_id"]
	goodQtys := r.Form["good_qty"]
	defQtys := r.Form["defective_qty"]
	if len(poItemIDs) != len(goodQtys) || len(poItemIDs) != len(defQtys) {
		redirectWithMsg(w, r, "/warehouse/receive-notes/create", "error", "Item penerimaan tidak lengkap")
		return
	}
	items := make([]domain.ReceiveNoteItem, 0, len(poItemIDs))
	for i, idStr := range poItemIDs {
		poItemID, _ := strconv.ParseInt(idStr, 10, 64)
		good, _ := strconv.Atoi(goodQtys[i])
		defective, _ := strconv.Atoi(defQtys[i])
		items = append(items, domain.ReceiveNoteItem{POItemID: poItemID, GoodQty: good, DefectiveQty: defective})
	}
	rn, err := h.purchasing.CreateReceiveNote(r.Context(), poID, r.FormValue("surat_jalan_vendor"), r.FormValue("notes"), items, user.ID)
	if err != nil {
		redirectWithMsg(w, r, "/warehouse/receive-notes/create?po_id="+strconv.FormatInt(poID, 10), "error", "Gagal membuat RN: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/warehouse/receive-notes", "success", fmt.Sprintf("Receive Note %s berhasil diposting", rn.RNNumber))
}

func (h *PurchasingHandler) CancelReceiveNote(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/warehouse/receive-notes", "error", "ID tidak valid")
		return
	}
	if err := h.purchasing.CancelReceiveNote(r.Context(), id, r.FormValue("cancel_reason"), user.ID); err != nil {
		redirectWithMsg(w, r, "/warehouse/receive-notes", "error", "Gagal membatalkan RN: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/warehouse/receive-notes", "success", "Receive Note berhasil dibatalkan")
}

func (h *PurchasingHandler) ListWarehouseStocks(w http.ResponseWriter, r *http.Request) {
	stocks, err := h.purchasing.ListWarehouseStocks(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat Stock Gudang", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "warehouse_stock.html", "Stock Gudang", "warehouse_stock", map[string]any{"Stocks": stocks})
}
