package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
	"sistem-pengadaan-go/web"
)

// PageData holds common layout and page rendering data.
type PageData struct {
	Title        string
	ActiveMenu   string
	User         *domain.User
	Perms        map[string]domain.PermissionSet
	CSRFToken    string
	CSPNonce     string
	FlashSuccess string
	FlashError   string
	Data         any
}

// Renderer compiles and renders embedded HTML templates.
type Renderer struct {
	pages map[string]*template.Template
	login *template.Template
}

// NewRenderer parses all templates from embedded web.Assets.
func NewRenderer() (*Renderer, error) {
	loginTmpl, err := template.ParseFS(web.Assets, "templates/pages/login.html")
	if err != nil {
		return nil, fmt.Errorf("parse login template: %w", err)
	}

	pageFiles := []string{
		"home.html",
		"profile.html",
		"acl_users.html",
		"acl_roles.html",
		"master_role.html",
		"acl_user_override.html",
		"audit_log.html",
		// Milestone 2: Master Data
		"master_company.html",
		"master_vendor.html",
		"master_vendor_edit.html",
		"master_customer.html",
		"master_customer_edit.html",
		"master_product.html",
		"master_product_edit.html",
		"master_price.html",
		// Milestone 3: Purchasing & Warehouse
		"purchase_order.html",
		"purchase_order_form.html",
		"purchase_order_detail.html",
		"receive_note.html",
		"receive_note_form.html",
		"receive_note_detail.html",
		"warehouse_stock.html",
		// Milestone 4: Sales & Delivery
		"sales_order.html",
		"sales_order_form.html",
		"sales_order_detail.html",
		"delivery_note.html",
		"delivery_note_form.html",
		"delivery_note_detail.html",
		"under_development.html",
		// Milestone 5: Tax, Invoice & Dashboard
		"master_tax.html",
		"sales_invoice.html",
		"sales_invoice_form.html",
		"sales_invoice_detail.html",
	}

	pages := make(map[string]*template.Template, len(pageFiles))
	for _, pf := range pageFiles {
		t, err := template.New("base").Funcs(templateFuncs(nil, nil)).ParseFS(
			web.Assets,
			"templates/layouts/base.html",
			"templates/pages/"+pf,
		)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", pf, err)
		}
		pages[pf] = t
	}

	return &Renderer{pages: pages, login: loginTmpl}, nil
}

func (r *Renderer) RenderLogin(w http.ResponseWriter, req *http.Request, status int, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	payload := map[string]any{
		"CSRFToken": middleware.CurrentCSRFToken(req),
		"CSPNonce":  middleware.CurrentCSPNonce(req),
	}
	for key, value := range data {
		payload[key] = value
	}
	if err := r.login.Execute(w, payload); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func (r *Renderer) RenderPage(w http.ResponseWriter, req *http.Request, pageName, title, activeMenu string, extra any) {
	t, ok := r.pages[pageName]
	if !ok {
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}

	user := middleware.CurrentUser(req.Context())
	perms := middleware.CurrentPermissions(req.Context())

	cloned, err := t.Clone()
	if err != nil {
		http.Error(w, "template clone error", http.StatusInternalServerError)
		return
	}
	cloned.Funcs(templateFuncs(user, perms))

	pd := PageData{
		Title:        title,
		ActiveMenu:   activeMenu,
		User:         user,
		Perms:        perms,
		CSRFToken:    middleware.CurrentCSRFToken(req),
		CSPNonce:     middleware.CurrentCSPNonce(req),
		FlashSuccess: req.URL.Query().Get("success"),
		FlashError:   req.URL.Query().Get("error"),
		Data:         extra,
	}

	// Flatten struct fields if extra is a map or pass directly; templates access .User or extra fields.
	// To keep templates clean, when extra is a map[string]any, merge or pass via PageData;
	// here we pass a wrapper or use map directly if needed.
	payload := buildTemplatePayload(pd, extra)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := cloned.ExecuteTemplate(w, "base", payload); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func buildTemplatePayload(pd PageData, extra any) map[string]any {
	m := map[string]any{
		"Title":           pd.Title,
		"ActiveMenu":      pd.ActiveMenu,
		"User":            pd.User,
		"DisplayName":     displayName(pd.User),
		"DisplayInitials": displayInitials(displayName(pd.User)),
		"Perms":           pd.Perms,
		"CSRFToken":       pd.CSRFToken,
		"CSPNonce":        pd.CSPNonce,
		"FlashSuccess":    pd.FlashSuccess,
		"FlashError":      pd.FlashError,
	}
	if extraMap, ok := extra.(map[string]any); ok {
		for k, v := range extraMap {
			m[k] = v
		}
	}
	return m
}

func displayName(user *domain.User) string {
	if user == nil {
		return ""
	}
	if name := strings.TrimSpace(user.FullName); name != "" {
		return name
	}
	return user.Username
}

func displayInitials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	initial := func(value string) string {
		for _, character := range value {
			return string(unicode.ToUpper(character))
		}
		return ""
	}
	if len(parts) == 1 {
		return initial(parts[0])
	}
	return initial(parts[0]) + initial(parts[len(parts)-1])
}

func redirectWithMsg(w http.ResponseWriter, r *http.Request, path, kind, msg string) {
	target, err := url.Parse(path)
	if err != nil {
		http.Error(w, "URL pengalihan tidak valid", http.StatusInternalServerError)
		return
	}
	q := target.Query()
	q.Set(kind, msg)
	target.RawQuery = q.Encode()
	http.Redirect(w, r, target.String(), http.StatusSeeOther)
}

func templateFuncs(user *domain.User, perms map[string]domain.PermissionSet) template.FuncMap {
	check := func(mod, action string) bool {
		return middleware.HasPermission(user, perms, mod, action)
	}
	return template.FuncMap{
		"canCreate": func(mod string) bool { return check(mod, domain.ActionCreate) },
		"canRead":   func(mod string) bool { return check(mod, domain.ActionRead) },
		"canUpdate": func(mod string) bool { return check(mod, domain.ActionUpdate) },
		"canCancel": func(mod string) bool { return check(mod, domain.ActionCancel) },
		"canDelete": func(mod string) bool { return check(mod, domain.ActionDelete) },
		"dict": func(values ...any) map[string]any {
			d := make(map[string]any, len(values)/2)
			for i := 0; i+1 < len(values); i += 2 {
				key, _ := values[i].(string)
				d[key] = values[i+1]
			}
			return d
		},
		"ptrBoolStr": func(b *bool) string {
			if b == nil {
				return "inherit"
			}
			if *b {
				return "allow"
			}
			return "deny"
		},
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"idr": formatIDR,
		"fixed2": func(amount decimal.Decimal) string {
			return amount.StringFixed(2)
		},
		"percent": func(amount decimal.Decimal) string {
			return amount.Round(0).StringFixed(0) + "%"
		},
	}
}

func formatIDR(amount decimal.Decimal) string {
	rounded := amount.Abs().Round(0).StringFixed(0)
	var grouped strings.Builder
	for i, digit := range rounded {
		if i > 0 && (len(rounded)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteByte(byte(digit))
	}
	sign := ""
	if amount.IsNegative() && rounded != "0" {
		sign = "-"
	}
	return sign + "Rp " + grouped.String()
}
