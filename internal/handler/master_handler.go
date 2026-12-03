package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/service"
)

// MasterHandler handles all master data CRUD actions.
type MasterHandler struct {
	master   *service.MasterService
	acl      *service.ACLService
	renderer *Renderer
}

// NewMasterHandler creates a MasterHandler.
func NewMasterHandler(master *service.MasterService, acl *service.ACLService, renderer *Renderer) *MasterHandler {
	return &MasterHandler{master: master, acl: acl, renderer: renderer}
}

// ─── Master Perusahaan ───────────────────────────────────────────────────────

func (h *MasterHandler) ShowCompany(w http.ResponseWriter, r *http.Request) {
	c, err := h.master.GetCompany(r.Context())
	if err != nil {
		log.Printf("company: load profile: %v", err)
		redirectWithMsg(w, r, "/", "error", "Gagal memuat data perusahaan")
		return
	}
	if c == nil {
		c = &domain.Company{}
	}
	h.renderer.RenderPage(w, r, "master_company.html", "Master Perusahaan", "master_company", map[string]any{
		"Company": c,
	})
}

func (h *MasterHandler) SaveCompany(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, companyLogoMaxBytes+64*1024)
	if err := r.ParseMultipartForm(256 * 1024); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			redirectWithMsg(w, r, "/master/company", "error", "Ukuran unggahan terlalu besar; logo maksimal 2 MB")
			return
		}
		redirectWithMsg(w, r, "/master/company", "error", "Form tidak valid")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	current, err := h.master.GetCompany(r.Context())
	if err != nil {
		log.Printf("company: load profile before save: %v", err)
		redirectWithMsg(w, r, "/master/company", "error", "Gagal memuat data perusahaan")
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil || id < 0 || (current == nil && id != 0) || (current != nil && id != current.ID) {
		redirectWithMsg(w, r, "/master/company", "error", "ID data perusahaan tidak valid")
		return
	}
	c := &domain.Company{
		ID:              id,
		Name:            r.FormValue("name"),
		Address:         r.FormValue("address"),
		Phone:           r.FormValue("phone"),
		Email:           r.FormValue("email"),
		NPWP:            r.FormValue("npwp"),
		DirectorName:    r.FormValue("director_name"),
		DirectorTitle:   r.FormValue("director_title"),
		BankName:        r.FormValue("bank_name"),
		BankAccountNo:   r.FormValue("bank_account_no"),
		BankAccountName: r.FormValue("bank_account_name"),
		LegalNotes:      r.FormValue("legal_notes"),
	}
	var oldLogo string
	if current != nil {
		oldLogo = current.LogoPath
		c.LogoPath = current.LogoPath
	}
	upload, header, err := r.FormFile("logo")
	var uploadedLogoPath string
	if err == nil {
		defer upload.Close()
		c.LogoPath, err = storeCompanyLogo(upload, header.Filename, header.Header.Get("Content-Type"))
		if err != nil {
			if errors.Is(err, errInvalidCompanyLogo) {
				redirectWithMsg(w, r, "/master/company", "error", errInvalidCompanyLogo.Error())
			} else {
				log.Printf("company: store uploaded logo: %v", err)
				redirectWithMsg(w, r, "/master/company", "error", "Gagal menyimpan logo. Silakan coba kembali")
			}
			return
		}
		uploadedLogoPath = c.LogoPath
	} else if !errors.Is(err, http.ErrMissingFile) {
		redirectWithMsg(w, r, "/master/company", "error", "Gagal membaca file logo")
		return
	}
	if err := h.master.SaveCompany(r.Context(), c, user.ID); err != nil {
		if uploadedLogoPath != "" {
			if removeErr := removeCompanyLogo(uploadedLogoPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				log.Printf("company: remove unreferenced logo after save failure: %v", removeErr)
			}
		}
		redirectWithMsg(w, r, "/master/company", "error", "Gagal menyimpan: "+err.Error())
		return
	}
	if oldLogo != "" && oldLogo != c.LogoPath {
		if err := removeCompanyLogo(oldLogo); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("company: remove previous logo: %v", err)
		}
	}
	redirectWithMsg(w, r, "/master/company", "success", "Data perusahaan berhasil disimpan")
}

// ─── Master Vendor ───────────────────────────────────────────────────────────

func (h *MasterHandler) ListVendors(w http.ResponseWriter, r *http.Request) {
	list, err := h.master.ListVendors(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat vendors", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "master_vendor.html", "Master Vendor", "master_vendor", map[string]any{
		"Vendors": list,
	})
}

func (h *MasterHandler) CreateVendor(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/vendors", "error", "Form tidak valid")
		return
	}
	v := &domain.Vendor{
		Name:    r.FormValue("name"),
		Address: r.FormValue("address"),
		PIC:     r.FormValue("pic"),
		Phone:   r.FormValue("phone"),
		Mobile:  r.FormValue("mobile"),
		Email:   r.FormValue("email"),
		Notes:   r.FormValue("notes"),
	}
	if err := h.master.CreateVendor(r.Context(), v, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/vendors", "error", "Gagal membuat vendor: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/vendors", "success", fmt.Sprintf("Vendor %s (%s) berhasil dibuat", v.Name, v.VendorCode))
}

func (h *MasterHandler) ShowEditVendor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/vendors", "error", "ID tidak valid")
		return
	}
	v, err := h.master.GetVendor(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/master/vendors", "error", "Vendor tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "master_vendor_edit.html", "Edit Vendor", "master_vendor", map[string]any{
		"Vendor": v,
	})
}

func (h *MasterHandler) UpdateVendor(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/vendors", "error", "ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/vendors", "error", "Form tidak valid")
		return
	}
	v := &domain.Vendor{
		ID:      id,
		Name:    r.FormValue("name"),
		Address: r.FormValue("address"),
		PIC:     r.FormValue("pic"),
		Phone:   r.FormValue("phone"),
		Mobile:  r.FormValue("mobile"),
		Email:   r.FormValue("email"),
		Notes:   r.FormValue("notes"),
	}
	if err := h.master.UpdateVendor(r.Context(), v, user.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/master/vendors/%d/edit", id), "error", "Gagal update: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/vendors", "success", "Vendor berhasil diperbarui")
}

func (h *MasterHandler) ToggleVendor(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/vendors", "error", "ID tidak valid")
		return
	}
	activate := r.PathValue("action") == "activate"
	if err := h.master.ToggleVendor(r.Context(), id, activate, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/vendors", "error", "Gagal mengubah status vendor")
		return
	}
	redirectWithMsg(w, r, "/master/vendors", "success", "Status vendor berhasil diubah")
}

func (h *MasterHandler) DeleteVendor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/vendors", "error", "ID tidak valid")
		return
	}
	if err := h.master.DeleteVendor(r.Context(), id); err != nil {
		redirectWithMsg(w, r, "/master/vendors", "error", "Gagal menghapus vendor: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/vendors", "success", "Vendor berhasil dihapus")
}

// ─── Master Customer ─────────────────────────────────────────────────────────

func (h *MasterHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	list, err := h.master.ListCustomers(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat customers", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "master_customer.html", "Master Customer", "master_customer", map[string]any{
		"Customers": list,
	})
}

func (h *MasterHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/customers", "error", "Form tidak valid")
		return
	}
	c := &domain.Customer{
		Name:    r.FormValue("name"),
		Address: r.FormValue("address"),
		PIC:     r.FormValue("pic"),
		Phone:   r.FormValue("phone"),
		Mobile:  r.FormValue("mobile"),
		Email:   r.FormValue("email"),
		Notes:   r.FormValue("notes"),
	}
	if err := h.master.CreateCustomer(r.Context(), c, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/customers", "error", "Gagal membuat customer: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/customers", "success", fmt.Sprintf("Customer %s (%s) berhasil dibuat", c.Name, c.CustomerCode))
}

func (h *MasterHandler) ShowEditCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/customers", "error", "ID tidak valid")
		return
	}
	c, err := h.master.GetCustomer(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/master/customers", "error", "Customer tidak ditemukan")
		return
	}
	h.renderer.RenderPage(w, r, "master_customer_edit.html", "Edit Customer", "master_customer", map[string]any{
		"Customer": c,
	})
}

func (h *MasterHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/customers", "error", "ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/customers", "error", "Form tidak valid")
		return
	}
	c := &domain.Customer{
		ID:      id,
		Name:    r.FormValue("name"),
		Address: r.FormValue("address"),
		PIC:     r.FormValue("pic"),
		Phone:   r.FormValue("phone"),
		Mobile:  r.FormValue("mobile"),
		Email:   r.FormValue("email"),
		Notes:   r.FormValue("notes"),
	}
	if err := h.master.UpdateCustomer(r.Context(), c, user.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/master/customers/%d/edit", id), "error", "Gagal update: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/customers", "success", "Customer berhasil diperbarui")
}

func (h *MasterHandler) ToggleCustomer(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/customers", "error", "ID tidak valid")
		return
	}
	activate := r.PathValue("action") == "activate"
	if err := h.master.ToggleCustomer(r.Context(), id, activate, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/customers", "error", "Gagal mengubah status customer")
		return
	}
	redirectWithMsg(w, r, "/master/customers", "success", "Status customer berhasil diubah")
}

func (h *MasterHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/customers", "error", "ID tidak valid")
		return
	}
	if err := h.master.DeleteCustomer(r.Context(), id); err != nil {
		redirectWithMsg(w, r, "/master/customers", "error", "Gagal menghapus customer: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/customers", "success", "Customer berhasil dihapus")
}

// ─── Master Produk ───────────────────────────────────────────────────────────

func (h *MasterHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	list, err := h.master.ListProducts(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat produk", http.StatusInternalServerError)
		return
	}
	vendors, err := h.master.ListVendors(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat vendor", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "master_product.html", "Master Produk", "master_product", map[string]any{
		"Products": list,
		"Vendors":  vendors,
	})
}

func (h *MasterHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/products", "error", "Form tidak valid")
		return
	}
	vendorID, _ := strconv.ParseInt(r.FormValue("vendor_id"), 10, 64)
	p := &domain.Product{
		Name:     r.FormValue("name"),
		VendorID: vendorID,
		Category: r.FormValue("category"),
		Unit:     r.FormValue("unit"),
	}
	if err := h.master.CreateProduct(r.Context(), p, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/products", "error", "Gagal membuat produk: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/products", "success", fmt.Sprintf("Produk %s (%s) berhasil dibuat", p.Name, p.ProductCode))
}

func (h *MasterHandler) ShowEditProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/products", "error", "ID tidak valid")
		return
	}
	p, err := h.master.GetProduct(r.Context(), id)
	if err != nil {
		redirectWithMsg(w, r, "/master/products", "error", "Produk tidak ditemukan")
		return
	}
	vendors, _ := h.master.ListVendors(r.Context())
	h.renderer.RenderPage(w, r, "master_product_edit.html", "Edit Produk", "master_product", map[string]any{
		"Product": p,
		"Vendors": vendors,
	})
}

func (h *MasterHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/products", "error", "ID tidak valid")
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/products", "error", "Form tidak valid")
		return
	}
	vendorID, _ := strconv.ParseInt(r.FormValue("vendor_id"), 10, 64)
	p := &domain.Product{
		ID:       id,
		Name:     r.FormValue("name"),
		VendorID: vendorID,
		Category: r.FormValue("category"),
		Unit:     r.FormValue("unit"),
	}
	if err := h.master.UpdateProduct(r.Context(), p, user.ID); err != nil {
		redirectWithMsg(w, r, fmt.Sprintf("/master/products/%d/edit", id), "error", "Gagal update: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/products", "success", "Produk berhasil diperbarui")
}

func (h *MasterHandler) ToggleProduct(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/products", "error", "ID tidak valid")
		return
	}
	activate := r.PathValue("action") == "activate"
	if err := h.master.ToggleProduct(r.Context(), id, activate, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/products", "error", "Gagal mengubah status produk")
		return
	}
	redirectWithMsg(w, r, "/master/products", "success", "Status produk berhasil diubah")
}

func (h *MasterHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectWithMsg(w, r, "/master/products", "error", "ID tidak valid")
		return
	}
	if err := h.master.DeleteProduct(r.Context(), id); err != nil {
		redirectWithMsg(w, r, "/master/products", "error", "Gagal menghapus produk: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/products", "success", "Produk berhasil dihapus")
}

// ─── Master Harga ─────────────────────────────────────────────────────────────

func (h *MasterHandler) ListProductPrices(w http.ResponseWriter, r *http.Request) {
	list, err := h.master.ListProductPrices(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat master harga", http.StatusInternalServerError)
		return
	}
	products, err := h.master.ListProducts(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat produk", http.StatusInternalServerError)
		return
	}
	h.renderer.RenderPage(w, r, "master_price.html", "Master Harga", "master_price", map[string]any{
		"Prices":   list,
		"Products": products,
	})
}

func (h *MasterHandler) SaveProductPrice(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	if err := r.ParseForm(); err != nil {
		redirectWithMsg(w, r, "/master/prices", "error", "Form tidak valid")
		return
	}
	productID, _ := strconv.ParseInt(r.FormValue("product_id"), 10, 64)
	buyPrice, err1 := financial.ParseAmount(r.FormValue("buy_price"))
	margin, err2 := financial.ParseAmount(r.FormValue("margin_percent"))
	if err1 != nil || err2 != nil || buyPrice.IsNegative() || margin.IsNegative() {
		redirectWithMsg(w, r, "/master/prices", "error", "Harga beli dan margin harus berupa angka non-negatif")
		return
	}
	pp, err := h.master.SaveProductPrice(r.Context(), productID, buyPrice, margin, user.ID)
	if err != nil {
		redirectWithMsg(w, r, "/master/prices", "error", "Gagal menyimpan harga: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/prices", "success",
		fmt.Sprintf("Harga produk %s berhasil disimpan (Jual: %s)", pp.ProductCode, formatIDR(pp.SellPrice)))
}

func (h *MasterHandler) DeleteProductPrice(w http.ResponseWriter, r *http.Request) {
	user := middleware.CurrentUser(r.Context())
	productID, err := strconv.ParseInt(r.PathValue("product_id"), 10, 64)
	if err != nil || productID <= 0 {
		redirectWithMsg(w, r, "/master/prices", "error", "ID produk tidak valid")
		return
	}
	if err := h.master.DeleteProductPrice(r.Context(), productID, user.ID); err != nil {
		redirectWithMsg(w, r, "/master/prices", "error", "Gagal menghapus harga: "+err.Error())
		return
	}
	redirectWithMsg(w, r, "/master/prices", "success", "Harga produk berhasil dihapus")
}
