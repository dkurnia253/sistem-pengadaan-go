package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
)

type PurchasingRepository struct {
	pool *pgxpool.Pool
}

func NewPurchasingRepository(pool *pgxpool.Pool) *PurchasingRepository {
	return &PurchasingRepository{pool: pool}
}

func (r *PurchasingRepository) SearchVendors(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT id, vendor_code || ' — ' || name
		FROM cdt.vendors
		WHERE is_active=TRUE
		  AND (vendor_code ILIKE $1 ESCAPE '!' OR name ILIKE $1 ESCAPE '!')
		ORDER BY vendor_code
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search PO vendors: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *PurchasingRepository) SearchProducts(ctx context.Context, query string, vendorID int64) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.product_code || ' — ' || p.name, COALESCE(pp.buy_price,0)
		FROM cdt.products p
		JOIN cdt.vendors v ON v.id=p.vendor_id
		LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
		WHERE p.is_active=TRUE AND v.is_active=TRUE
		  AND ($2=0 OR p.vendor_id=$2)
		  AND (p.product_code ILIKE $1 ESCAPE '!' OR p.name ILIKE $1 ESCAPE '!')
		ORDER BY p.product_code
		LIMIT 25`, pattern, vendorID)
	if err != nil {
		return nil, fmt.Errorf("search PO products: %w", err)
	}
	defer rows.Close()
	var options []domain.LookupOption
	for rows.Next() {
		var option domain.LookupOption
		if err := rows.Scan(&option.ID, &option.Label, &option.BuyPrice); err != nil {
			return nil, fmt.Errorf("scan PO product lookup: %w", err)
		}
		options = append(options, option)
	}
	return options, rows.Err()
}

func (r *PurchasingRepository) SearchActiveSalesOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.so_number || ' — ' || c.name
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active' AND s.delivery_status='Open'
		  AND NOT EXISTS (SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		  AND (s.so_number ILIKE $1 ESCAPE '!' OR c.name ILIKE $1 ESCAPE '!')
		ORDER BY s.so_date DESC, s.so_number DESC
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search active PO-linked SO: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *PurchasingRepository) SearchEligiblePurchaseOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT po.id, po.po_number || ' — ' || v.name || ' (' || po.receipt_status || ')'
		FROM cdt.purchase_orders po
		JOIN cdt.vendors v ON v.id=po.vendor_id
		WHERE po.approval_status='Approved' AND po.receipt_status <> 'Completed'
		  AND (po.po_number ILIKE $1 ESCAPE '!' OR v.name ILIKE $1 ESCAPE '!')
		ORDER BY po.po_date DESC, po.po_number DESC
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search eligible receive-note PO: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *PurchasingRepository) ListVendors(ctx context.Context) ([]domain.Vendor, error) {
	const q = `SELECT id, vendor_code, name FROM cdt.vendors WHERE is_active=TRUE ORDER BY vendor_code`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list PO vendors: %w", err)
	}
	defer rows.Close()
	var list []domain.Vendor
	for rows.Next() {
		var v domain.Vendor
		if err := rows.Scan(&v.ID, &v.VendorCode, &v.Name); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) ListPurchaseProducts(ctx context.Context) ([]domain.PurchaseProductOption, error) {
	const q = `
		SELECT p.id, p.product_code, p.name, p.vendor_id, v.vendor_code, v.name,
		       COALESCE(pp.buy_price, 0)
		FROM cdt.products p
		JOIN cdt.vendors v ON v.id=p.vendor_id
		LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
		WHERE p.is_active=TRUE AND v.is_active=TRUE
		ORDER BY p.product_code`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list PO products: %w", err)
	}
	defer rows.Close()
	var list []domain.PurchaseProductOption
	for rows.Next() {
		var p domain.PurchaseProductOption
		if err := rows.Scan(&p.ID, &p.ProductCode, &p.Name, &p.VendorID, &p.VendorCode, &p.VendorName, &p.BuyPrice); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) ListActiveSalesOrders(ctx context.Context) ([]domain.SalesOrderOption, error) {
	const q = `
		SELECT s.id, s.so_number, s.so_date, c.name
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active' AND s.delivery_status='Open'
		  AND NOT EXISTS(SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		ORDER BY s.so_date DESC, s.so_number DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list active SO: %w", err)
	}
	defer rows.Close()
	var list []domain.SalesOrderOption
	for rows.Next() {
		var s domain.SalesOrderOption
		if err := rows.Scan(&s.ID, &s.Number, &s.Date, &s.Customer); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) ListPurchaseOrderItemsFromSO(ctx context.Context, soID, vendorID int64) ([]domain.PurchaseOrderItemOption, error) {
	const q = `
		SELECT i.product_id,p.product_code,p.name,i.qty,COALESCE(pp.buy_price,0)
		FROM cdt.sales_orders s
		JOIN cdt.sales_order_items i ON i.so_id=s.id
		JOIN cdt.products p ON p.id=i.product_id
		LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
		WHERE s.id=$1 AND s.status='Active' AND s.delivery_status='Open'
		  AND p.vendor_id=$2
		  AND NOT EXISTS(SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		ORDER BY i.id`
	rows, err := r.pool.Query(ctx, q, soID, vendorID)
	if err != nil {
		return nil, fmt.Errorf("list SO items for PO: %w", err)
	}
	defer rows.Close()
	var items []domain.PurchaseOrderItemOption
	for rows.Next() {
		var item domain.PurchaseOrderItemOption
		if err := rows.Scan(&item.ProductID, &item.ProductCode, &item.ProductName, &item.Qty, &item.UnitBuyPrice); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PurchasingRepository) ListPurchaseOrders(ctx context.Context) ([]domain.PurchaseOrder, error) {
	const q = `
		SELECT po.id, po.po_number, po.po_date, po.po_type, COALESCE(po.so_id,0),
		       COALESCE(s.so_number,''), po.vendor_id, v.vendor_code, v.name,
		       po.approval_status, po.receipt_status, po.total_amount,
		       po.cancel_reason, po.rejection_reason, po.notes, po.created_at, po.updated_at
		FROM cdt.purchase_orders po
		JOIN cdt.vendors v ON v.id=po.vendor_id
		LEFT JOIN cdt.sales_orders s ON s.id=po.so_id
		ORDER BY po.po_date DESC, po.po_number DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list purchase orders: %w", err)
	}
	defer rows.Close()
	var list []domain.PurchaseOrder
	for rows.Next() {
		var po domain.PurchaseOrder
		if err := rows.Scan(&po.ID, &po.PONumber, &po.PODate, &po.POType, &po.SOID, &po.SONumber,
			&po.VendorID, &po.VendorCode, &po.VendorName, &po.ApprovalStatus, &po.ReceiptStatus,
			&po.TotalAmount, &po.CancelReason, &po.RejectionReason, &po.Notes, &po.CreatedAt, &po.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, po)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) GetPurchaseOrder(ctx context.Context, id int64) (*domain.PurchaseOrder, error) {
	const poQ = `
		SELECT po.id, po.po_number, po.po_date, po.po_type, COALESCE(po.so_id,0),
		       COALESCE(s.so_number,''), po.vendor_id, v.vendor_code, v.name,
		       po.approval_status, po.receipt_status, po.total_amount,
		       po.cancel_reason, po.rejection_reason, po.notes, COALESCE(po.approved_by,0), po.approved_at,
		       po.created_at, po.updated_at
		FROM cdt.purchase_orders po
		JOIN cdt.vendors v ON v.id=po.vendor_id
		LEFT JOIN cdt.sales_orders s ON s.id=po.so_id
		WHERE po.id=$1`
	po := &domain.PurchaseOrder{}
	err := r.pool.QueryRow(ctx, poQ, id).Scan(
		&po.ID, &po.PONumber, &po.PODate, &po.POType, &po.SOID, &po.SONumber, &po.VendorID,
		&po.VendorCode, &po.VendorName, &po.ApprovalStatus, &po.ReceiptStatus, &po.TotalAmount,
		&po.CancelReason, &po.RejectionReason, &po.Notes, &po.ApprovedBy, &po.ApprovedAt, &po.CreatedAt, &po.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get purchase order: %w", err)
	}
	items, err := r.ListPurchaseOrderItems(ctx, id)
	if err != nil {
		return nil, err
	}
	po.Items = items
	return po, nil
}

func (r *PurchasingRepository) ListPurchaseOrderItems(ctx context.Context, poID int64) ([]domain.PurchaseOrderItem, error) {
	const q = `
		SELECT i.id,i.po_id,i.product_id,p.product_code,p.name,
		       i.qty,i.received_good_qty,i.received_defective_qty,i.unit_buy_price,i.subtotal
		FROM cdt.purchase_order_items i
		JOIN cdt.products p ON p.id=i.product_id
		WHERE i.po_id=$1
		ORDER BY i.id`
	rows, err := r.pool.Query(ctx, q, poID)
	if err != nil {
		return nil, fmt.Errorf("list PO items: %w", err)
	}
	defer rows.Close()
	var list []domain.PurchaseOrderItem
	for rows.Next() {
		var i domain.PurchaseOrderItem
		if err := rows.Scan(&i.ID, &i.POID, &i.ProductID, &i.ProductCode, &i.ProductName,
			&i.Qty, &i.ReceivedGoodQty, &i.ReceivedDefective, &i.UnitBuyPrice, &i.Subtotal); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) CreatePurchaseOrder(ctx context.Context, po *domain.PurchaseOrder, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if po.POType == "SO_LINKED" {
			var status, deliveryStatus string
			err := tx.QueryRow(ctx, `SELECT status,delivery_status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, po.SOID).
				Scan(&status, &deliveryStatus)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			if status != "Active" || deliveryStatus != "Open" {
				return fmt.Errorf("PO SO Linked hanya dapat dibuat untuk SO berstatus Open")
			}
			var invoiced bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, po.SOID).Scan(&invoiced); err != nil {
				return err
			}
			if invoiced {
				return fmt.Errorf("SO sudah memiliki invoice")
			}
			items, err := loadPurchaseOrderItemsFromSO(ctx, tx, po.SOID, po.VendorID)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return fmt.Errorf("SO tidak memiliki item dari vendor yang dipilih")
			}
			po.Items = items
		}
		po.TotalAmount = decimal.Zero
		for i := range po.Items {
			po.Items[i].Subtotal = financial.LineSubtotal(po.Items[i].Qty, po.Items[i].UnitBuyPrice)
			po.TotalAmount = po.TotalAmount.Add(po.Items[i].Subtotal)
		}
		number, err := db.NextDocumentNumber(ctx, tx, "PO", db.NowWIB())
		if err != nil {
			return err
		}
		po.PONumber = number
		po.PODate = db.NowWIB()
		var soID any
		if po.POType == "SO_LINKED" {
			soID = po.SOID
		} else {
			soID = nil
		}
		const q = `
			INSERT INTO cdt.purchase_orders
			  (po_number,po_date,po_type,so_id,vendor_id,approval_status,receipt_status,total_amount,notes,created_by,updated_by)
			VALUES ($1,$2,$3,$4,$5,'Pending','Open',$6,$7,$8,$8)
			RETURNING id, created_at, updated_at`
		if err := tx.QueryRow(ctx, q, po.PONumber, po.PODate, po.POType, soID, po.VendorID, po.TotalAmount, po.Notes, actorID).
			Scan(&po.ID, &po.CreatedAt, &po.UpdatedAt); err != nil {
			return fmt.Errorf("create purchase order: %w", err)
		}
		for i := range po.Items {
			item := &po.Items[i]
			item.Subtotal = financial.LineSubtotal(item.Qty, item.UnitBuyPrice)
			const iq = `
				INSERT INTO cdt.purchase_order_items
				  (po_id,product_id,qty,unit_buy_price,subtotal)
				VALUES ($1,$2,$3,$4,$5) RETURNING id`
			if err := tx.QueryRow(ctx, iq, po.ID, item.ProductID, item.Qty, item.UnitBuyPrice, item.Subtotal).Scan(&item.ID); err != nil {
				return fmt.Errorf("create PO item: %w", err)
			}
		}
		return nil
	})
}

func loadPurchaseOrderItemsFromSO(ctx context.Context, tx pgx.Tx, soID, vendorID int64) ([]domain.PurchaseOrderItem, error) {
	rows, err := tx.Query(ctx, `
		SELECT i.product_id,p.product_code,p.name,i.qty,COALESCE(pp.buy_price,0)
		FROM cdt.sales_order_items i
		JOIN cdt.products p ON p.id=i.product_id
		LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
		WHERE i.so_id=$1 AND p.vendor_id=$2
		ORDER BY i.id`, soID, vendorID)
	if err != nil {
		return nil, fmt.Errorf("load SO items for PO: %w", err)
	}
	defer rows.Close()
	var items []domain.PurchaseOrderItem
	for rows.Next() {
		var item domain.PurchaseOrderItem
		if err := rows.Scan(&item.ProductID, &item.ProductCode, &item.ProductName, &item.Qty, &item.UnitBuyPrice); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PurchasingRepository) UpdatePurchaseOrder(ctx context.Context, po *domain.PurchaseOrder, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var approval, receipt string
		err := tx.QueryRow(ctx, `SELECT approval_status,receipt_status FROM cdt.purchase_orders WHERE id=$1 FOR UPDATE`, po.ID).Scan(&approval, &receipt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if approval == "Approved" || approval == "Cancelled" || receipt == "Completed" {
			return fmt.Errorf("PO tidak dapat diedit pada status saat ini")
		}
		var rnCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM cdt.receive_notes WHERE po_id=$1 AND status='Posted'`, po.ID).Scan(&rnCount); err != nil {
			return err
		}
		if rnCount > 0 {
			return fmt.Errorf("PO tidak dapat diedit karena sudah memiliki Receive Note aktif")
		}
		if po.POType == "SO_LINKED" {
			var status, deliveryStatus string
			err := tx.QueryRow(ctx, `SELECT status,delivery_status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, po.SOID).
				Scan(&status, &deliveryStatus)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			var invoiced bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, po.SOID).Scan(&invoiced); err != nil {
				return err
			}
			if status != "Active" || deliveryStatus != "Open" || invoiced {
				return fmt.Errorf("PO SO Linked hanya dapat diubah untuk SO berstatus Open")
			}
			items, err := loadPurchaseOrderItemsFromSO(ctx, tx, po.SOID, po.VendorID)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return fmt.Errorf("SO tidak memiliki item dari vendor yang dipilih")
			}
			po.Items = items
		}
		po.TotalAmount = decimal.Zero
		for i := range po.Items {
			po.Items[i].Subtotal = financial.LineSubtotal(po.Items[i].Qty, po.Items[i].UnitBuyPrice)
			po.TotalAmount = po.TotalAmount.Add(po.Items[i].Subtotal)
		}
		var soID any
		if po.POType == "SO_LINKED" {
			soID = po.SOID
		} else {
			soID = nil
		}
		ct, err := tx.Exec(ctx, `UPDATE cdt.purchase_orders SET po_type=$1,so_id=$2,vendor_id=$3,total_amount=$4,notes=$5,updated_at=NOW(),updated_by=$6 WHERE id=$7`,
			po.POType, soID, po.VendorID, po.TotalAmount, po.Notes, actorID, po.ID)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cdt.purchase_order_items WHERE po_id=$1`, po.ID); err != nil {
			return err
		}
		for i := range po.Items {
			item := &po.Items[i]
			item.Subtotal = financial.LineSubtotal(item.Qty, item.UnitBuyPrice)
			if _, err := tx.Exec(ctx, `INSERT INTO cdt.purchase_order_items (po_id,product_id,qty,unit_buy_price,subtotal) VALUES ($1,$2,$3,$4,$5)`,
				po.ID, item.ProductID, item.Qty, item.UnitBuyPrice, item.Subtotal); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *PurchasingRepository) SetPurchaseOrderStatus(ctx context.Context, id int64, status, rejectionReason string, actorID int64, validateApproval StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var approval, receipt string
		err := tx.QueryRow(ctx, `SELECT approval_status,receipt_status FROM cdt.purchase_orders WHERE id=$1 FOR UPDATE`, id).
			Scan(&approval, &receipt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := validateStatusTransition(validateApproval, approval, status); err != nil {
			return err
		}
		if approval == status {
			return nil
		}
		if status == "Rejected" {
			if receipt != "Open" {
				return fmt.Errorf("PO tidak dapat ditolak setelah penerimaan dimulai")
			}
			var activeRN bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.receive_notes WHERE po_id=$1 AND status='Posted')`, id).Scan(&activeRN); err != nil {
				return err
			}
			if activeRN {
				return fmt.Errorf("PO tidak dapat ditolak karena memiliki Receive Note aktif")
			}
		}
		_, err = tx.Exec(ctx, `
			UPDATE cdt.purchase_orders
			SET approval_status=$1,
			    rejection_reason=$2,
			    approved_by=CASE WHEN $5 THEN $3::bigint ELSE NULL::bigint END,
			    approved_at=CASE WHEN $5 THEN NOW() ELSE NULL END,
			    updated_at=NOW(),updated_by=$3
			WHERE id=$4`, status, rejectionReason, actorID, id, status == "Approved")
		if err != nil {
			return err
		}
		action := "po.approved"
		if status == "Rejected" {
			action = "po.rejected"
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: action, EntityType: "purchase_order", EntityID: id,
			Reason: rejectionReason,
			Before: map[string]string{"approval_status": approval, "receipt_status": receipt},
			After:  map[string]string{"approval_status": status, "receipt_status": receipt},
		})
	})
}

func (r *PurchasingRepository) ListEligiblePurchaseOrders(ctx context.Context) ([]domain.PurchaseOrder, error) {
	const q = `
		SELECT po.id, po.po_number, po.po_date, po.po_type, COALESCE(po.so_id,0),
		       COALESCE(s.so_number,''), po.vendor_id, v.vendor_code, v.name,
		       po.approval_status, po.receipt_status, po.total_amount,
		       po.cancel_reason, po.rejection_reason, po.notes, po.created_at, po.updated_at
		FROM cdt.purchase_orders po
		JOIN cdt.vendors v ON v.id=po.vendor_id
		LEFT JOIN cdt.sales_orders s ON s.id=po.so_id
		WHERE po.approval_status='Approved' AND po.receipt_status<> 'Completed'
		ORDER BY po.po_date DESC, po.po_number DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list eligible PO: %w", err)
	}
	defer rows.Close()
	var list []domain.PurchaseOrder
	for rows.Next() {
		var po domain.PurchaseOrder
		if err := rows.Scan(&po.ID, &po.PONumber, &po.PODate, &po.POType, &po.SOID, &po.SONumber,
			&po.VendorID, &po.VendorCode, &po.VendorName, &po.ApprovalStatus, &po.ReceiptStatus,
			&po.TotalAmount, &po.CancelReason, &po.RejectionReason, &po.Notes, &po.CreatedAt, &po.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, po)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) ListReceiveNotes(ctx context.Context) ([]domain.ReceiveNote, error) {
	const q = `
		SELECT rn.id,rn.rn_number,rn.rn_date,rn.po_id,po.po_number,rn.status,
		       rn.cancel_reason,rn.notes,rn.surat_jalan_vendor,rn.created_at,rn.updated_at
		FROM cdt.receive_notes rn
		JOIN cdt.purchase_orders po ON po.id=rn.po_id
		ORDER BY rn.rn_date DESC,rn.rn_number DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list receive notes: %w", err)
	}
	defer rows.Close()
	var list []domain.ReceiveNote
	for rows.Next() {
		var rn domain.ReceiveNote
		if err := rows.Scan(&rn.ID, &rn.RNNumber, &rn.RNDate, &rn.POID, &rn.PONumber, &rn.Status,
			&rn.CancelReason, &rn.Notes, &rn.SuratJalanVendor, &rn.CreatedAt, &rn.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, rn)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) GetReceiveNote(ctx context.Context, id int64) (*domain.ReceiveNote, error) {
	const q = `
		SELECT rn.id,rn.rn_number,rn.rn_date,rn.po_id,po.po_number,rn.status,
		       rn.cancel_reason,rn.notes,rn.surat_jalan_vendor,rn.created_at,rn.updated_at
		FROM cdt.receive_notes rn
		JOIN cdt.purchase_orders po ON po.id=rn.po_id
		WHERE rn.id=$1`
	rn := &domain.ReceiveNote{}
	err := r.pool.QueryRow(ctx, q, id).Scan(&rn.ID, &rn.RNNumber, &rn.RNDate, &rn.POID, &rn.PONumber, &rn.Status,
		&rn.CancelReason, &rn.Notes, &rn.SuratJalanVendor, &rn.CreatedAt, &rn.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get receive note: %w", err)
	}
	const iq = `
		SELECT i.id,i.rn_id,i.po_item_id,i.product_id,p.product_code,p.name,i.good_qty,i.defective_qty,i.notes
		FROM cdt.receive_note_items i
		JOIN cdt.products p ON p.id=i.product_id
		WHERE i.rn_id=$1
		ORDER BY i.id`
	rows, err := r.pool.Query(ctx, iq, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var i domain.ReceiveNoteItem
		if err := rows.Scan(&i.ID, &i.RNID, &i.POItemID, &i.ProductID, &i.ProductCode, &i.ProductName, &i.GoodQty, &i.DefectiveQty, &i.Notes); err != nil {
			return nil, err
		}
		rn.Items = append(rn.Items, i)
	}
	return rn, rows.Err()
}

func (r *PurchasingRepository) CreateReceiveNote(ctx context.Context, poID int64, suratJalan, notes string, items []domain.ReceiveNoteItem, actorID int64, validateReceipt StatusTransitionValidator) (*domain.ReceiveNote, error) {
	rn := &domain.ReceiveNote{}
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var approval, receipt string
		err := tx.QueryRow(ctx, `SELECT approval_status,receipt_status FROM cdt.purchase_orders WHERE id=$1 FOR UPDATE`, poID).Scan(&approval, &receipt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if approval != "Approved" {
			return fmt.Errorf("Purchase Order belum Approved")
		}
		if receipt == "Completed" {
			return fmt.Errorf("Purchase Order sudah Completed")
		}

		number, err := db.NextDocumentNumber(ctx, tx, "RN", db.NowWIB())
		if err != nil {
			return err
		}
		rn.RNNumber = number
		rn.RNDate = db.NowWIB()
		rn.POID = poID
		rn.Status = "Posted"
		rn.SuratJalanVendor = suratJalan
		rn.Notes = notes
		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.receive_notes (rn_number,rn_date,po_id,status,surat_jalan_vendor,notes,created_by,updated_by)
			VALUES ($1,$2,$3,'Posted',$4,$5,$6,$6)
			RETURNING id,created_at,updated_at`,
			number, rn.RNDate, poID, suratJalan, notes, actorID).Scan(&rn.ID, &rn.CreatedAt, &rn.UpdatedAt); err != nil {
			return err
		}

		type receiveItem struct {
			poItemID     int64
			productID    int64
			goodQty      int
			defectiveQty int
			notes        string
		}
		var receiveItems []receiveItem
		requestedByPOItem := make(map[int64]int)
		var productIDs []int64
		for i := range items {
			item := items[i]
			if item.GoodQty < 0 || item.DefectiveQty < 0 {
				return fmt.Errorf("qty tidak boleh negatif")
			}
			if item.GoodQty+item.DefectiveQty <= 0 {
				continue
			}
			var receivedGood, receivedDefective, qty int
			var productID int64
			err := tx.QueryRow(ctx, `
				SELECT received_good_qty,received_defective_qty,qty,product_id
				FROM cdt.purchase_order_items WHERE id=$1 AND po_id=$2 FOR UPDATE`,
				item.POItemID, poID).Scan(&receivedGood, &receivedDefective, &qty, &productID)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("PO item tidak valid")
			}
			if err != nil {
				return err
			}
			receivedTotal := item.GoodQty + item.DefectiveQty + requestedByPOItem[item.POItemID]
			if receivedTotal > qty-receivedGood-receivedDefective {
				return fmt.Errorf("qty penerimaan melebihi sisa PO untuk produk ID %d", productID)
			}
			requestedByPOItem[item.POItemID] += item.GoodQty + item.DefectiveQty
			productIDs = append(productIDs, productID)
			receiveItems = append(receiveItems, receiveItem{
				poItemID: item.POItemID, productID: productID, goodQty: item.GoodQty,
				defectiveQty: item.DefectiveQty, notes: item.Notes,
			})
		}
		if err := ensureWarehouseStockRows(ctx, tx, productIDs); err != nil {
			return err
		}
		if _, err := lockWarehouseStocks(ctx, tx, productIDs); err != nil {
			return err
		}
		for _, item := range receiveItems {
			if _, err := tx.Exec(ctx, `
				UPDATE cdt.warehouse_stocks SET good_qty=good_qty+$1,defective_qty=defective_qty+$2,updated_at=NOW()
				WHERE product_id=$3`, item.goodQty, item.defectiveQty, item.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				UPDATE cdt.purchase_order_items SET received_good_qty=received_good_qty+$1,received_defective_qty=received_defective_qty+$2
				WHERE id=$3`, item.goodQty, item.defectiveQty, item.poItemID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.receive_note_items (rn_id,po_item_id,product_id,good_qty,defective_qty,notes)
				VALUES ($1,$2,$3,$4,$5,$6)`, rn.ID, item.poItemID, item.productID, item.goodQty, item.defectiveQty, item.notes); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id,ref_type,ref_id,good_delta,defective_delta,reserved_delta,notes,created_by)
				VALUES ($1,'RN',$2,$3,$4,0,$5,$6)`,
				item.productID, rn.ID, item.goodQty, item.defectiveQty, fmt.Sprintf("Receive Note %s", rn.RNNumber), actorID); err != nil {
				return err
			}
		}
		if err := r.recalculatePOReceipt(ctx, tx, poID, actorID, validateReceipt); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "rn.posted", EntityType: "receive_note", EntityID: rn.ID,
			After: map[string]any{"status": rn.Status, "purchase_order_id": poID, "item_count": len(receiveItems)},
		})
	})
	if err != nil {
		return nil, err
	}
	rn.Items = items
	return rn, nil
}

func (r *PurchasingRepository) recalculatePOReceipt(ctx context.Context, tx pgx.Tx, poID, actorID int64, validateReceipt StatusTransitionValidator) error {
	var current string
	if err := tx.QueryRow(ctx, `
		SELECT receipt_status FROM cdt.purchase_orders WHERE id=$1 FOR UPDATE`, poID).Scan(&current); err != nil {
		return fmt.Errorf("load Purchase Order receipt status: %w", err)
	}

	var qtyCount, completeCount int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE received_good_qty+received_defective_qty>=qty)
		FROM cdt.purchase_order_items WHERE po_id=$1`, poID).Scan(&qtyCount, &completeCount)
	if err != nil {
		return err
	}
	status := "Open"
	if qtyCount > 0 {
		var received int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(SUM(received_good_qty+received_defective_qty),0) FROM cdt.purchase_order_items WHERE po_id=$1`, poID).Scan(&received); err != nil {
			return err
		}
		if received > 0 {
			if completeCount == qtyCount {
				status = "Completed"
			} else {
				status = "Partial"
			}
		}
	}
	if err := validateStatusTransition(validateReceipt, current, status); err != nil {
		return err
	}
	if current == status {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE cdt.purchase_orders SET receipt_status=$1,updated_at=NOW() WHERE id=$2`, status, poID)
	if err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		UserID: actorID, Action: "po.receipt_status_changed", EntityType: "purchase_order", EntityID: poID,
		Before: map[string]string{"receipt_status": current},
		After:  map[string]string{"receipt_status": status},
	})
}

func (r *PurchasingRepository) CancelReceiveNote(ctx context.Context, id int64, reason string, actorID int64, validateRN, validateReceipt StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, poID int64
		var rnStatus string
		err := tx.QueryRow(ctx, `SELECT id,po_id,status FROM cdt.receive_notes WHERE id=$1 FOR UPDATE`, id).Scan(&status, &poID, &rnStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := validateStatusTransition(validateRN, rnStatus, "Cancelled"); err != nil {
			return err
		}
		if rnStatus == "Cancelled" {
			return nil
		}
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.purchase_orders WHERE id=$1 FOR UPDATE`, poID).Scan(&poID); err != nil {
			return fmt.Errorf("lock Purchase Order for receive-note cancellation: %w", err)
		}
		rows, err := tx.Query(ctx, `
			SELECT i.po_item_id,i.product_id,i.good_qty,i.defective_qty
			FROM cdt.receive_note_items i WHERE i.rn_id=$1`, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		type reverseItem struct {
			poItemID     int64
			productID    int64
			goodQty      int
			defectiveQty int
		}
		type receiveTotals struct {
			good      int
			defective int
		}
		var reversals []reverseItem
		var productIDs []int64
		neededByProduct := make(map[int64]receiveTotals)
		neededByPOItem := make(map[int64]receiveTotals)
		for rows.Next() {
			var v reverseItem
			if err := rows.Scan(&v.poItemID, &v.productID, &v.goodQty, &v.defectiveQty); err != nil {
				return err
			}
			reversals = append(reversals, v)
			productIDs = append(productIDs, v.productID)
			productTotals := neededByProduct[v.productID]
			productTotals.good += v.goodQty
			productTotals.defective += v.defectiveQty
			neededByProduct[v.productID] = productTotals
			poItemTotals := neededByPOItem[v.poItemID]
			poItemTotals.good += v.goodQty
			poItemTotals.defective += v.defectiveQty
			neededByPOItem[v.poItemID] = poItemTotals
		}
		if err := rows.Err(); err != nil {
			return err
		}

		stocks, err := lockWarehouseStocks(ctx, tx, productIDs)
		if err != nil {
			return err
		}
		for _, productID := range sortedUniqueIDs(productIDs) {
			needed := neededByProduct[productID]
			if err := validateReceiveNoteCancellationStock(productID, stocks[productID], needed.good, needed.defective); err != nil {
				return err
			}
		}

		poItemIDs := make([]int64, 0, len(neededByPOItem))
		for poItemID := range neededByPOItem {
			poItemIDs = append(poItemIDs, poItemID)
		}
		for _, poItemID := range sortedUniqueIDs(poItemIDs) {
			var receivedGood, receivedDefective int
			if err := tx.QueryRow(ctx, `
				SELECT received_good_qty,received_defective_qty
				FROM cdt.purchase_order_items
				WHERE id=$1 AND po_id=$2 FOR UPDATE`, poItemID, poID).Scan(&receivedGood, &receivedDefective); err != nil {
				return fmt.Errorf("lock Purchase Order item for receive-note cancellation: %w", err)
			}
			needed := neededByPOItem[poItemID]
			if receivedGood < needed.good || receivedDefective < needed.defective {
				return fmt.Errorf("qty penerimaan PO tidak cukup untuk membatalkan RN pada item PO ID %d", poItemID)
			}
		}
		for _, v := range reversals {
			if _, err := tx.Exec(ctx, `UPDATE cdt.warehouse_stocks SET good_qty=good_qty-$1,defective_qty=defective_qty-$2,updated_at=NOW() WHERE product_id=$3`,
				v.goodQty, v.defectiveQty, v.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE cdt.purchase_order_items SET received_good_qty=received_good_qty-$1,received_defective_qty=received_defective_qty-$2 WHERE id=$3`,
				v.goodQty, v.defectiveQty, v.poItemID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id,ref_type,ref_id,good_delta,defective_delta,reserved_delta,notes,created_by)
				VALUES ($1,'RN_CANCEL',$2,$3,$4,0,$5,$6)`,
				v.productID, id, -v.goodQty, -v.defectiveQty, reason, actorID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE cdt.receive_notes SET status='Cancelled',cancel_reason=$1,updated_at=NOW(),updated_by=$2 WHERE id=$3`, reason, actorID, id); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "rn.cancelled", EntityType: "receive_note", EntityID: id, Reason: reason,
			Before: map[string]string{"status": rnStatus},
			After:  map[string]string{"status": "Cancelled"},
		}); err != nil {
			return err
		}
		if err := r.recalculatePOReceipt(ctx, tx, poID, actorID, validateReceipt); err != nil {
			return err
		}
		return nil
	})
}

func (r *PurchasingRepository) ListWarehouseStocks(ctx context.Context) ([]domain.WarehouseStock, error) {
	const q = `
		SELECT p.id,p.product_code,p.name,v.vendor_code,v.name,
		       COALESCE(w.good_qty,0),COALESCE(w.defective_qty,0),COALESCE(w.reserved_qty,0),
		       COALESCE(w.good_qty,0)-COALESCE(w.reserved_qty,0),
		       COALESCE(w.updated_at,NOW())
		FROM cdt.products p
		JOIN cdt.vendors v ON v.id=p.vendor_id
		LEFT JOIN cdt.warehouse_stocks w ON w.product_id=p.id
		WHERE p.is_active=TRUE
		ORDER BY p.product_code`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list warehouse stock: %w", err)
	}
	defer rows.Close()
	var list []domain.WarehouseStock
	for rows.Next() {
		var s domain.WarehouseStock
		if err := rows.Scan(&s.ProductID, &s.ProductCode, &s.ProductName, &s.VendorCode, &s.VendorName, &s.GoodQty, &s.DefectiveQty, &s.ReservedQty, &s.AvailableQty, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *PurchasingRepository) ListStockMovements(ctx context.Context, productID int64) ([]domain.StockMovement, error) {
	const q = `SELECT id,product_id,ref_type,ref_id,good_delta,defective_delta,reserved_delta,notes,created_at FROM cdt.stock_movements WHERE product_id=$1 ORDER BY created_at DESC,id DESC LIMIT 20`
	rows, err := r.pool.Query(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.StockMovement
	for rows.Next() {
		var m domain.StockMovement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.RefType, &m.RefID, &m.GoodDelta, &m.DefectiveDelta, &m.ReservedDelta, &m.Notes, &m.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}
