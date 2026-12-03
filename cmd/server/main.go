package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"sistem-pengadaan-go/internal/config"
	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/handler"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/internal/repository"
	"sistem-pengadaan-go/internal/service"
	"sistem-pengadaan-go/web"
)

func main() {
	cfg, err := config.Load(false)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	aclRepo := repository.NewACLRepository(pool)
	masterRepo := repository.NewMasterRepository(pool)
	purchasingRepo := repository.NewPurchasingRepository(pool)
	salesRepo := repository.NewSalesRepository(pool)
	milestone5Repo := repository.NewMilestone5Repository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	// Bootstrap initial SUPERADMIN idempotently (safe when SEED_* are empty or already created).
	if err := service.BootstrapSuperadmin(ctx, userRepo, aclRepo,
		cfg.SeedSuperadminUser, cfg.SeedSuperadminPass()); err != nil {
		log.Fatalf("bootstrap superadmin: %v", err)
	}

	authSvc := service.NewAuthService(userRepo, aclRepo)
	aclSvc := service.NewACLService(userRepo, aclRepo)
	masterSvc := service.NewMasterService(masterRepo)
	purchasingSvc := service.NewPurchasingService(purchasingRepo)
	salesSvc := service.NewSalesService(salesRepo)
	milestone5Svc := service.NewMilestone5Service(milestone5Repo)
	auditSvc := service.NewAuditService(auditRepo)

	renderer, err := handler.NewRenderer()
	if err != nil {
		log.Fatalf("init renderer: %v", err)
	}

	authMW := middleware.NewAuthMiddleware(authSvc, cfg.SessionCookieSecure)
	authH := handler.NewAuthHandler(authSvc, authMW, renderer, milestone5Svc)
	profileH := handler.NewProfileHandler(authSvc, renderer)
	aclH := handler.NewACLHandler(aclSvc, renderer)
	masterH := handler.NewMasterHandler(masterSvc, aclSvc, renderer)
	purchasingH := handler.NewPurchasingHandler(purchasingSvc, renderer)
	salesH := handler.NewSalesHandler(salesSvc, renderer)
	milestone5H := handler.NewMilestone5Handler(milestone5Svc, renderer)
	auditH := handler.NewAuditHandler(auditSvc, renderer)

	mux := http.NewServeMux()

	staticFS, err := fs.Sub(web.Assets, "static")
	if err != nil {
		log.Fatalf("static fs: %v", err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("GET /uploads/company/{filename}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("uploads", "company", filepath.Base(r.PathValue("filename"))))
	})

	// Public auth routes
	mux.HandleFunc("GET /login", authH.ShowLogin)
	loginLimiter := middleware.NewLoginRateLimiter(cfg.LoginRateLimitMax, cfg.LoginRateLimitWindow)
	mux.Handle("POST /login", loginLimiter.Middleware(http.HandlerFunc(authH.Login)))
	mux.HandleFunc("POST /logout", authH.Logout)

	// Authenticated routes
	requirePerm := func(mod, action string, fn http.HandlerFunc) http.Handler {
		return authMW.RequireAuth(middleware.RequirePermission(mod, action, fn))
	}
	requireAnyPerm := func(mod string, actions []string, fn http.HandlerFunc) http.Handler {
		return authMW.RequireAuth(middleware.RequireAnyPermission(mod, actions, fn))
	}
	mux.Handle("GET /{$}", requirePerm("dashboard_penjualan", "read", authH.Home))
	mux.Handle("GET /profile", authMW.RequireAuth(http.HandlerFunc(profileH.Show)))
	mux.Handle("POST /profile", authMW.RequireAuth(http.HandlerFunc(profileH.UpdateProfile)))
	mux.Handle("POST /profile/password", authMW.RequireAuth(http.HandlerFunc(profileH.ChangePassword)))

	// SUPERADMIN-only Master User (ACL) routes
	superOnly := func(fn http.HandlerFunc) http.Handler {
		return authMW.RequireAuth(middleware.RequireSuperadmin(fn))
	}
	mux.Handle("GET /acl/users", superOnly(aclH.ListUsers))
	mux.Handle("POST /acl/users", superOnly(aclH.CreateUser))
	mux.Handle("POST /acl/users/{id}/update", superOnly(aclH.UpdateUser))
	mux.Handle("POST /acl/users/{id}/reset-password", superOnly(aclH.ResetPassword))
	mux.Handle("GET /admin/roles", requirePerm("master_role", "read", aclH.ListRolesManagement))
	mux.Handle("POST /admin/roles", requirePerm("master_role", "create", aclH.CreateRole))
	mux.Handle("POST /admin/roles/{id}/update", requirePerm("master_role", "update", aclH.UpdateRole))
	mux.Handle("POST /admin/roles/{id}/{action}", requirePerm("master_role", "update", aclH.SetRoleActive))
	mux.Handle("GET /acl/roles", requirePerm("master_role", "read", aclH.RolePermissions))
	mux.Handle("POST /acl/roles", requirePerm("master_role", "update", aclH.SaveRolePermissions))
	mux.Handle("GET /acl/users/{id}/overrides", superOnly(aclH.UserOverrides))
	mux.Handle("POST /acl/users/{id}/overrides", superOnly(aclH.SaveUserOverrides))
	mux.Handle("GET /admin/audit", authMW.RequireAuth(middleware.RequireAuditAccess(http.HandlerFunc(auditH.List))))

	// ─── Master Data routes (ACL enforced per action in handlers) ───────────
	auth := func(fn http.HandlerFunc) http.Handler { return authMW.RequireAuth(fn) }

	// Master Perusahaan
	mux.Handle("GET /master/company", requirePerm("master_company", "read", masterH.ShowCompany))
	mux.Handle("POST /master/company", requirePerm("master_company", "update", masterH.SaveCompany))

	// Master Vendor
	mux.Handle("GET /master/vendors", requirePerm("master_vendor", "read", masterH.ListVendors))
	mux.Handle("POST /master/vendors", requirePerm("master_vendor", "create", masterH.CreateVendor))
	mux.Handle("GET /master/vendors/{id}/edit", requirePerm("master_vendor", "update", masterH.ShowEditVendor))
	mux.Handle("POST /master/vendors/{id}/update", requirePerm("master_vendor", "update", masterH.UpdateVendor))
	mux.Handle("POST /master/vendors/{id}/activate", requirePerm("master_vendor", "update", masterH.ToggleVendor))
	mux.Handle("POST /master/vendors/{id}/deactivate", requirePerm("master_vendor", "update", masterH.ToggleVendor))
	mux.Handle("POST /master/vendors/{id}/delete", requirePerm("master_vendor", "delete", masterH.DeleteVendor))

	// Master Customer
	mux.Handle("GET /master/customers", requirePerm("master_customer", "read", masterH.ListCustomers))
	mux.Handle("POST /master/customers", requirePerm("master_customer", "create", masterH.CreateCustomer))
	mux.Handle("GET /master/customers/{id}/edit", requirePerm("master_customer", "update", masterH.ShowEditCustomer))
	mux.Handle("POST /master/customers/{id}/update", requirePerm("master_customer", "update", masterH.UpdateCustomer))
	mux.Handle("POST /master/customers/{id}/activate", requirePerm("master_customer", "update", masterH.ToggleCustomer))
	mux.Handle("POST /master/customers/{id}/deactivate", requirePerm("master_customer", "update", masterH.ToggleCustomer))
	mux.Handle("POST /master/customers/{id}/delete", requirePerm("master_customer", "delete", masterH.DeleteCustomer))

	// Master Produk
	mux.Handle("GET /master/products", requirePerm("master_product", "read", masterH.ListProducts))
	mux.Handle("POST /master/products", requirePerm("master_product", "create", masterH.CreateProduct))
	mux.Handle("GET /master/products/{id}/edit", requirePerm("master_product", "update", masterH.ShowEditProduct))
	mux.Handle("POST /master/products/{id}/update", requirePerm("master_product", "update", masterH.UpdateProduct))
	mux.Handle("POST /master/products/{id}/activate", requirePerm("master_product", "update", masterH.ToggleProduct))
	mux.Handle("POST /master/products/{id}/deactivate", requirePerm("master_product", "update", masterH.ToggleProduct))
	mux.Handle("POST /master/products/{id}/delete", requirePerm("master_product", "delete", masterH.DeleteProduct))

	// Master Harga
	mux.Handle("GET /master/prices", requirePerm("master_price", "read", masterH.ListProductPrices))
	mux.Handle("POST /master/prices", requireAnyPerm("master_price", []string{"create", "update"}, masterH.SaveProductPrice))
	mux.Handle("POST /master/prices/{product_id}/delete", requirePerm("master_price", "delete", masterH.DeleteProductPrice))

	// Purchase Order
	mux.Handle("GET /api/lookups/purchasing/vendors", requireAnyPerm("purchase_order", []string{"create", "update"}, purchasingH.LookupVendors))
	mux.Handle("GET /api/lookups/purchasing/products", requireAnyPerm("purchase_order", []string{"create", "update"}, purchasingH.LookupProducts))
	mux.Handle("GET /api/lookups/purchasing/sales-orders", requireAnyPerm("purchase_order", []string{"create", "update"}, purchasingH.LookupActiveSalesOrders))
	mux.Handle("GET /purchasing/orders", requirePerm("purchase_order", "read", purchasingH.ListPurchaseOrders))
	mux.Handle("GET /purchasing/orders/create", requirePerm("purchase_order", "create", purchasingH.ShowCreatePurchaseOrder))
	mux.Handle("GET /purchasing/orders/so-items", requireAnyPerm("purchase_order", []string{"create", "update"}, purchasingH.PurchaseOrderSOItems))
	mux.Handle("POST /purchasing/orders", requirePerm("purchase_order", "create", purchasingH.CreatePurchaseOrder))
	mux.Handle("GET /purchasing/orders/{id}", requirePerm("purchase_order", "read", purchasingH.PurchaseOrderDetail))
	mux.Handle("GET /purchasing/orders/{id}/edit", requirePerm("purchase_order", "update", purchasingH.ShowEditPurchaseOrder))
	mux.Handle("POST /purchasing/orders/{id}/update", requirePerm("purchase_order", "update", purchasingH.UpdatePurchaseOrder))
	mux.Handle("POST /purchasing/orders/{id}/approve", requirePerm("purchase_order", "update", purchasingH.ApprovePurchaseOrder))
	mux.Handle("POST /purchasing/orders/{id}/reject", requirePerm("purchase_order", "update", purchasingH.RejectPurchaseOrder))

	// Receive Note & Warehouse Stock
	mux.Handle("GET /api/lookups/receive-notes/purchase-orders", requirePerm("receive_note", "create", purchasingH.LookupEligiblePurchaseOrders))
	mux.Handle("GET /warehouse/receive-notes", requirePerm("receive_note", "read", purchasingH.ListReceiveNotes))
	mux.Handle("GET /warehouse/receive-notes/create", requirePerm("receive_note", "create", purchasingH.ShowCreateReceiveNote))
	mux.Handle("POST /warehouse/receive-notes", requirePerm("receive_note", "create", purchasingH.CreateReceiveNote))
	mux.Handle("GET /warehouse/receive-notes/{id}", requirePerm("receive_note", "read", purchasingH.ReceiveNoteDetail))
	mux.Handle("POST /warehouse/receive-notes/{id}/cancel", requirePerm("receive_note", "cancel", purchasingH.CancelReceiveNote))
	mux.Handle("GET /warehouse/stocks", requirePerm("warehouse_stock", "read", purchasingH.ListWarehouseStocks))

	// Sales Order
	mux.Handle("GET /api/lookups/sales/customers", requireAnyPerm("sales_order", []string{"create", "update"}, salesH.LookupCustomers))
	mux.Handle("GET /api/lookups/sales/products", requireAnyPerm("sales_order", []string{"create", "update"}, salesH.LookupProducts))
	mux.Handle("GET /sales/orders", requirePerm("sales_order", "read", salesH.ListSalesOrders))
	mux.Handle("GET /sales/orders/create", requirePerm("sales_order", "create", salesH.ShowCreateSalesOrder))
	mux.Handle("POST /sales/orders", requirePerm("sales_order", "create", salesH.CreateSalesOrder))
	mux.Handle("GET /sales/orders/{id}", requirePerm("sales_order", "read", salesH.SalesOrderDetail))
	mux.Handle("GET /sales/orders/{id}/edit", requirePerm("sales_order", "update", salesH.ShowEditSalesOrder))
	mux.Handle("POST /sales/orders/{id}/update", requirePerm("sales_order", "update", salesH.UpdateSalesOrder))
	mux.Handle("POST /sales/orders/{id}/cancel", requirePerm("sales_order", "cancel", salesH.CancelSalesOrder))

	// Delivery Note
	mux.Handle("GET /api/lookups/delivery-notes/sales-orders", requireAnyPerm("delivery_note", []string{"create", "update"}, salesH.LookupDeliverySalesOrders))
	mux.Handle("GET /warehouse/delivery-notes", requirePerm("delivery_note", "read", salesH.ListDeliveryNotes))
	mux.Handle("GET /warehouse/delivery-notes/create", requirePerm("delivery_note", "create", salesH.ShowCreateDeliveryNote))
	mux.Handle("POST /warehouse/delivery-notes", requirePerm("delivery_note", "create", salesH.CreateDeliveryNote))
	mux.Handle("GET /warehouse/delivery-notes/{id}", requirePerm("delivery_note", "read", salesH.DeliveryNoteDetail))
	mux.Handle("POST /warehouse/delivery-notes/{id}/delivered", requirePerm("delivery_note", "update", salesH.ConfirmDelivered))
	mux.Handle("POST /warehouse/delivery-notes/{id}/cancel", requirePerm("delivery_note", "cancel", salesH.CancelDelivered))

	// Return placeholders
	mux.Handle("GET /sales/returns", requirePerm("sales_return", "read", salesH.SalesReturnPlaceholder))
	mux.Handle("GET /purchasing/returns", requirePerm("purchase_return", "read", salesH.PurchaseReturnPlaceholder))

	// Master Pajak
	mux.Handle("GET /master/taxes", requirePerm("master_tax", "read", milestone5H.ListTax))
	mux.Handle("POST /master/taxes", requirePerm("master_tax", "create", milestone5H.CreateTax))
	mux.Handle("POST /master/taxes/{id}/update", requirePerm("master_tax", "update", milestone5H.UpdateTax))
	mux.Handle("POST /master/taxes/{id}/{action}", requirePerm("master_tax", "update", milestone5H.SetTaxActive))
	mux.Handle("POST /master/taxes/{id}/delete", requirePerm("master_tax", "delete", milestone5H.DeleteTax))

	// Sales Invoice
	mux.Handle("GET /api/lookups/sales-invoices/sales-orders", requirePerm("sales_invoice", "create", milestone5H.LookupEligibleInvoices))
	mux.Handle("GET /sales/invoices", requirePerm("sales_invoice", "read", milestone5H.ListInvoices))
	mux.Handle("GET /sales/invoices/create", requirePerm("sales_invoice", "create", milestone5H.ShowCreateInvoice))
	mux.Handle("POST /sales/invoices", requirePerm("sales_invoice", "create", milestone5H.CreateInvoice))
	mux.Handle("GET /sales/invoices/{id}", requirePerm("sales_invoice", "read", milestone5H.InvoiceDetail))
	mux.Handle("POST /sales/invoices/{id}/payment", requirePerm("sales_invoice", "update", milestone5H.UpdatePaymentStatus))

	// Suppress unused variable warning for auth helper (will be used by later milestones)
	_ = auth

	srv := &http.Server{
		Addr: ":" + cfg.AppPort,
		Handler: middleware.RequestLogger(middleware.SecurityHeaders(
			middleware.CSRFProtection(cfg.AppPublicOrigin, cfg.SessionCookieSecure, middleware.AuditRequestMetadata(mux)),
		)),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s (env=%s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("server stopped")
}
