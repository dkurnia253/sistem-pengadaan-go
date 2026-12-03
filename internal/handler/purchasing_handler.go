package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

type receiveNoteFormItem struct {
	Item         domain.PurchaseOrderItem
	Remaining    int
	GoodQty      string
	DefectiveQty string
	Notes        string
	Invalid      bool
}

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

func (h *PurchasingHandler) PurchaseOrderSOItems(w http.ResponseWriter, r *http.Request) {
	soID, soErr := strconv.ParseInt(r.URL.Query().Get("so_id"), 10, 64)
	vendorID, vendorErr := strconv.ParseInt(r.URL.Query().Get("vendor_id"), 10, 64)
	if soErr != nil || vendorErr != nil || soID <= 0 || vendorID <= 0 {
		http.Error(w, "Sales Order dan vendor wajib dipilih", http.StatusBadRequest)
		return
	}
	items, err := h.purchasing.ListPurchaseOrderItemsFromSO(r.Context(), soID, vendorID)
	if err != nil {
		http.Error(w, "gagal memuat item Sales Order", http.StatusInternalServerError)
		return
	}
	response := make([]purchaseOrderSOItemResponse, 0, len(items))
	for _, item := range items {
		response = append(response, purchaseOrderSOItemResponse{
			ProductID:         item.ProductID,
			ProductCode:       item.ProductCode,
			ProductName:       item.ProductName,
			Qty:               item.Qty,
			UnitBuyPrice:      json.RawMessage(item.UnitBuyPrice.String()),
			UnitBuyPriceExact: item.UnitBuyPrice.StringFixed(2),
		})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "gagal menampilkan item Sales Order", http.StatusInternalServerError)
	}
}

type purchaseOrderSOItemResponse struct {
	ProductID         int64           `json:"product_id"`
	ProductCode       string          `json:"product_code"`
	ProductName       string          `json:"product_name"`
	Qty               int             `json:"qty"`
	UnitBuyPrice      json.RawMessage `json:"unit_buy_price"`
	UnitBuyPriceExact string          `json:"unit_buy_price_exact"`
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
		productID, err := strconv.ParseInt(p, 10, 64)
		if err != nil || productID <= 0 {
			return nil, fmt.Errorf("produk pada item %d tidak valid", i+1)
		}
		qty, err := strconv.Atoi(qtys[i])
		if err != nil {
			return nil, fmt.Errorf("qty pada item %d tidak valid", i+1)
		}
		price, err := financial.ParseAmount(prices[i])
		if err != nil {
			return nil, fmt.Errorf("harga pada item %d tidak valid atau memiliki lebih dari dua desimal", i+1)
		}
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
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/purchasing/orders/create", "error", "Form tidak valid")
		return
	}
	poType := r.FormValue("po_type")
	var items []domain.PurchaseOrderItem
	var err error
	if poType == "STOCK_INVENTORY" {
		items, err = parsePOItems(r)
		if err != nil {
			redirectWithMsg(w, r, "/purchasing/orders/create", "error", err.Error())
			return
		}
	}
	vendorID, err := strconv.ParseInt(r.FormValue("vendor_id"), 10, 64)
	if err != nil || vendorID <= 0 {
		redirectWithMsg(w, r, "/purchasing/orders/create", "error", "Vendor wajib dipilih")
		return
	}
	var soID int64
	if poType == "SO_LINKED" {
		soID, err = strconv.ParseInt(r.FormValue("so_id"), 10, 64)
		if err != nil || soID <= 0 {
			redirectWithMsg(w, r, "/purchasing/orders/create", "error", "Sales Order wajib dipilih")
			return
		}
	}
	po := &domain.PurchaseOrder{POType: poType, SOID: soID, VendorID: vendorID, Notes: r.FormValue("notes"), Items: items}
	if err := h.purchasing.CreatePurchaseOrder(r.Context(), po, user.ID); err != nil {
		redirectWithMsg(w, r, "/purchasing/orders/create", "error", "Gagal membuat PO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/purchasing/orders", "success", fmt.Sprintf("PO %s berhasil dibuat", po.PONumber))
}

func (h *PurchasingHandler) PurchaseOrderDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "ID tidak valid")
		return
	}
	po, err := h.purchasing.GetPurchaseOrder(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "Purchase Order tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "purchase_order_detail.html", "Detail Purchase Order", "purchase_order", map[string]any{"PO": po})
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
	} else if action == "reject" {
		err = h.purchasing.RejectPurchaseOrder(r.Context(), id, r.FormValue("rejection_reason"), user.ID)
	} else {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "Aksi status PO tidak valid")
		return
	}
	if err != nil {
		redirectWithMsg(w, r, "/purchasing/orders", "error", "Gagal mengubah status PO: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/purchasing/orders", "success", "Status Purchase Order berhasil diperbarui")
}

func (h *PurchasingHandler) ApprovePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	h.updatePurchaseOrderStatus(w, r, "approve")
}

func (h *PurchasingHandler) RejectPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	h.updatePurchaseOrderStatus(w, r, "reject")
}

func (h *PurchasingHandler) updatePurchaseOrderStatus(w http.ResponseWriter, r *http.Request, action string) {
	r.SetPathValue("action", action)
	h.SetPurchaseOrderStatus(w, r)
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
	h.renderReceiveNoteForm(w, r, r.URL.Query().Get("po_id"), nil, "", http.StatusOK)
}

type receiveNoteSubmittedItem struct {
	GoodQty      string
	DefectiveQty string
	Notes        string
}

func (h *PurchasingHandler) renderReceiveNoteForm(w http.ResponseWriter, r *http.Request, rawPOID string, submitted map[int64]receiveNoteSubmittedItem, formError string, status int) {
	pos, err := h.purchasing.ListEligiblePurchaseOrders(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat PO Approved", http.StatusInternalServerError)
		return
	}
	selectedID, _ := strconv.ParseInt(rawPOID, 10, 64)
	var po *domain.PurchaseOrder
	if selectedID > 0 {
		po, err = h.purchasing.GetPurchaseOrder(r.Context(), selectedID)
		if err != nil {
			http.Error(w, "gagal memuat Purchase Order", http.StatusInternalServerError)
			return
		}
	}
	var formItems []receiveNoteFormItem
	if po != nil {
		for _, item := range po.Items {
			remaining := item.Qty - item.ReceivedGoodQty - item.ReceivedDefective
			if remaining <= 0 {
				continue
			}
			formItem := receiveNoteFormItem{
				Item: item, Remaining: remaining, GoodQty: "0", DefectiveQty: "0",
			}
			if values, ok := submitted[item.ID]; ok {
				formItem.GoodQty = values.GoodQty
				formItem.DefectiveQty = values.DefectiveQty
				formItem.Notes = values.Notes
				good, goodErr := strconv.Atoi(values.GoodQty)
				defective, defectiveErr := strconv.Atoi(values.DefectiveQty)
				formItem.Invalid = goodErr == nil && defectiveErr == nil && good+defective > remaining
			}
			formItems = append(formItems, formItem)
		}
	}
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	h.renderer.RenderPage(w, r, "receive_note_form.html", "Tambah Receive Note", "receive_note", map[string]any{
		"PurchaseOrders": pos, "PO": po, "FormItems": formItems, "FormError": formError,
		"FormSuratJalan": r.FormValue("surat_jalan_vendor"), "FormNotes": r.FormValue("notes"),
	})
}

func (h *PurchasingHandler) CreateReceiveNote(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		h.renderReceiveNoteForm(w, r, "", nil, "Form tidak valid", http.StatusUnprocessableEntity)
		return
	}
	rawPOID := r.FormValue("po_id")
	poID, poErr := strconv.ParseInt(rawPOID, 10, 64)
	poItemIDs := r.Form["po_item_id"]
	goodQtys := r.Form["good_qty"]
	defQtys := r.Form["defective_qty"]
	itemNotes := r.Form["item_notes"]
	rowCount := max(len(poItemIDs), len(goodQtys), len(defQtys), len(itemNotes))
	submitted := make(map[int64]receiveNoteSubmittedItem, rowCount)
	items := make([]domain.ReceiveNoteItem, 0, rowCount)
	formError := ""
	if poErr != nil || poID <= 0 {
		formError = "Purchase Order wajib dipilih"
	}
	if len(poItemIDs) != len(goodQtys) || len(poItemIDs) != len(defQtys) || len(poItemIDs) != len(itemNotes) {
		formError = "Item penerimaan tidak lengkap"
	}
	for i := 0; i < rowCount; i++ {
		var rawID, rawGood, rawDefective, notes string
		if i < len(poItemIDs) {
			rawID = poItemIDs[i]
		}
		if i < len(goodQtys) {
			rawGood = goodQtys[i]
		}
		if i < len(defQtys) {
			rawDefective = defQtys[i]
		}
		if i < len(itemNotes) {
			notes = itemNotes[i]
		}
		poItemID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || poItemID <= 0 {
			formError = fmt.Sprintf("Item penerimaan %d tidak valid", i+1)
			continue
		}
		submitted[poItemID] = receiveNoteSubmittedItem{GoodQty: rawGood, DefectiveQty: rawDefective, Notes: notes}
		good, errGood := strconv.Atoi(rawGood)
		defective, errDefective := strconv.Atoi(rawDefective)
		if errGood != nil || errDefective != nil {
			formError = fmt.Sprintf("Qty pada item %d tidak valid", i+1)
			continue
		}
		items = append(items, domain.ReceiveNoteItem{
			POItemID: poItemID, GoodQty: good, DefectiveQty: defective, Notes: notes,
		})
	}
	if formError != "" {
		h.renderReceiveNoteForm(w, r, rawPOID, submitted, formError, http.StatusUnprocessableEntity)
		return
	}
	rn, err := h.purchasing.CreateReceiveNote(r.Context(), poID, r.FormValue("surat_jalan_vendor"), r.FormValue("notes"), items, user.ID)
	if err != nil {
		h.renderReceiveNoteForm(w, r, rawPOID, submitted, "Gagal membuat RN: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	redirectWithMsg(w, r, "/warehouse/receive-notes", "success", fmt.Sprintf("Receive Note %s berhasil diposting", rn.RNNumber))
}

func (h *PurchasingHandler) ReceiveNoteDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/warehouse/receive-notes", "error", "ID tidak valid")
		return
	}
	rn, err := h.purchasing.GetReceiveNote(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/warehouse/receive-notes", "error", "Receive Note tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "receive_note_detail.html", "Detail Receive Note", "receive_note", map[string]any{"RN": rn})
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
