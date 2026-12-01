package domain

// Module codes registered in cdt.modules.
const (
	ModDashboardPenjualan = "dashboard_penjualan"
	ModSalesOrder         = "sales_order"
	ModSalesReturn        = "sales_return"
	ModSalesInvoice       = "sales_invoice"
	ModPurchaseOrder      = "purchase_order"
	ModPurchaseReturn     = "purchase_return"
	ModReceiveNote        = "receive_note"
	ModDeliveryNote       = "delivery_note"
	ModWarehouseStock     = "warehouse_stock"
	ModMasterProduct      = "master_product"
	ModMasterPrice        = "master_price"
	ModMasterCustomer     = "master_customer"
	ModMasterVendor       = "master_vendor"
	ModMasterCompany      = "master_company"
	ModMasterUser         = "master_user"
	ModMasterRole         = "master_role"
)

// Granular ACL actions.
const (
	ActionCreate = "create"
	ActionRead   = "read"
	ActionUpdate = "update"
	ActionCancel = "cancel"
	ActionDelete = "delete"
)

// RoleSuperadmin is the reserved role code with exclusive access to Master User (ACL).
const RoleSuperadmin = "SUPERADMIN"
const RoleDirektur = "DIREKTUR"
const RoleManager = "MANAGER"

// Module represents an application module/menu entry.
type Module struct {
	Code      string
	Name      string
	MenuGroup string
	SortOrder int
}

// PermissionSet represents effective boolean permissions for a module.
type PermissionSet struct {
	Create bool
	Read   bool
	Update bool
	Cancel bool
	Delete bool
}

// Allows checks whether the given action string is permitted.
func (p PermissionSet) Allows(action string) bool {
	switch action {
	case ActionCreate:
		return p.Create
	case ActionRead:
		return p.Read
	case ActionUpdate:
		return p.Update
	case ActionCancel:
		return p.Cancel
	case ActionDelete:
		return p.Delete
	default:
		return false
	}
}

// RolePermission represents role-level permissions for a module.
type RolePermission struct {
	RoleID      int64
	ModuleCode  string
	ModuleName  string
	MenuGroup   string
	Permissions PermissionSet
}

// UserPermissionOverride represents per-user overrides (nil = inherit from role).
type UserPermissionOverride struct {
	UserID     int64
	ModuleCode string
	ModuleName string
	MenuGroup  string
	Create     *bool
	Read       *bool
	Update     *bool
	Cancel     *bool
	Delete     *bool
}
