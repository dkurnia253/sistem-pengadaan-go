package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
)

type SalesRepository struct{ pool *pgxpool.Pool }

func NewSalesRepository(pool *pgxpool.Pool) *SalesRepository { return &SalesRepository{pool: pool} }

func (r *SalesRepository) SearchCustomers(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT id, customer_code || ' — ' || name
		FROM cdt.customers
		WHERE is_active=TRUE
		  AND (customer_code ILIKE $1 ESCAPE '!' OR name ILIKE $1 ESCAPE '!')
		ORDER BY customer_code
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search SO customers: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *SalesRepository) SearchProducts(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.product_code || ' — ' || p.name, COALESCE(pp.sell_price,0)
		FROM cdt.products p
		LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
		WHERE p.is_active=TRUE
		  AND (p.product_code ILIKE $1 ESCAPE '!' OR p.name ILIKE $1 ESCAPE '!')
		ORDER BY p.product_code
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search SO products: %w", err)
	}
	defer rows.Close()
	var options []domain.LookupOption
	for rows.Next() {
		var option domain.LookupOption
		if err := rows.Scan(&option.ID, &option.Label, &option.SellPrice); err != nil {
			return nil, fmt.Errorf("scan SO product lookup: %w", err)
		}
		options = append(options, option)
	}
	return options, rows.Err()
}

func (r *SalesRepository) SearchDeliverySalesOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.so_number || ' — ' || c.name
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active' AND s.delivery_status <> 'Delivered'
		  AND NOT EXISTS (SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		  AND (s.so_number ILIKE $1 ESCAPE '!' OR c.name ILIKE $1 ESCAPE '!')
		ORDER BY s.so_date DESC, s.so_number DESC
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search delivery SO: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *SalesRepository) ListCustomers(ctx context.Context) ([]domain.SalesCustomerOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,customer_code,name FROM cdt.customers WHERE is_active=TRUE ORDER BY customer_code`)
	if err != nil {
		return nil, fmt.Errorf("list SO customers: %w", err)
	}
	defer rows.Close()
	var list []domain.SalesCustomerOption
	for rows.Next() {
		var v domain.SalesCustomerOption
		if err := rows.Scan(&v.ID, &v.Code, &v.Name); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *SalesRepository) ListProducts(ctx context.Context) ([]domain.SalesProductOption, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id,p.product_code,p.name,COALESCE(pp.sell_price,0)
		FROM cdt.products p
		LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
		WHERE p.is_active=TRUE
		ORDER BY p.product_code`)
	if err != nil {
		return nil, fmt.Errorf("list SO products: %w", err)
	}
	defer rows.Close()
	var list []domain.SalesProductOption
	for rows.Next() {
		var v domain.SalesProductOption
		if err := rows.Scan(&v.ID, &v.ProductCode, &v.Name, &v.SellPrice); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *SalesRepository) ListSalesOrders(ctx context.Context) ([]domain.SalesOrder, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id,s.so_number,s.so_date,s.customer_id,c.customer_code,c.name,
		       s.delivery_status,s.gross_total,s.status,s.cancel_reason,COALESCE(s.notes,''),
		       s.created_at,s.updated_at
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		ORDER BY s.so_date DESC,s.so_number DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sales orders: %w", err)
	}
	defer rows.Close()
	var list []domain.SalesOrder
	for rows.Next() {
		var s domain.SalesOrder
		if err := rows.Scan(&s.ID, &s.SONumber, &s.SODate, &s.CustomerID, &s.CustomerCode, &s.CustomerName,
			&s.DeliveryStatus, &s.GrossTotal, &s.Status, &s.CancelReason, &s.Notes, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *SalesRepository) GetSalesOrder(ctx context.Context, id int64) (*domain.SalesOrder, error) {
	s := &domain.SalesOrder{}
	err := r.pool.QueryRow(ctx, `
		SELECT s.id,s.so_number,s.so_date,s.customer_id,c.customer_code,c.name,COALESCE(c.address,''),
		       s.delivery_status,s.gross_total,s.status,s.cancel_reason,COALESCE(s.notes,''),
		       s.created_at,s.updated_at
		FROM cdt.sales_orders s JOIN cdt.customers c ON c.id=s.customer_id WHERE s.id=$1`, id).Scan(
		&s.ID, &s.SONumber, &s.SODate, &s.CustomerID, &s.CustomerCode, &s.CustomerName, &s.CustomerAddress,
		&s.DeliveryStatus, &s.GrossTotal, &s.Status, &s.CancelReason, &s.Notes, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sales order: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT i.id,i.so_id,i.product_id,p.product_code,p.name,i.qty,i.delivered_qty,i.unit_price,i.subtotal
		FROM cdt.sales_order_items i JOIN cdt.products p ON p.id=i.product_id
		WHERE i.so_id=$1 ORDER BY i.id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var i domain.SalesOrderItem
		if err := rows.Scan(&i.ID, &i.SOID, &i.ProductID, &i.ProductCode, &i.ProductName, &i.Qty, &i.DeliveredQty, &i.UnitPrice, &i.Subtotal); err != nil {
			return nil, err
		}
		s.Items = append(s.Items, i)
	}
	return s, rows.Err()
}

func (r *SalesRepository) CreateSalesOrder(ctx context.Context, s *domain.SalesOrder, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		number, err := db.NextDocumentNumber(ctx, tx, "SO", db.NowWIB())
		if err != nil {
			return err
		}
		s.SONumber = number
		var customerActive bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.customers WHERE id=$1 AND is_active=TRUE)`, s.CustomerID).Scan(&customerActive); err != nil {
			return err
		}
		if !customerActive {
			return fmt.Errorf("customer tidak aktif")
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO cdt.sales_orders
			  (so_number,so_date,customer_id,delivery_status,gross_total,status,notes,created_by,updated_by)
			VALUES ($1,$2,$3,'Open',$4,'Active',$5,$6,$6)
			RETURNING id,created_at,updated_at`,
			s.SONumber, s.SODate, s.CustomerID, s.GrossTotal, s.Notes, actorID).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return fmt.Errorf("create sales order: %w", err)
		}
		for i := range s.Items {
			item := &s.Items[i]
			item.Subtotal = financial.LineSubtotal(item.Qty, item.UnitPrice)
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.sales_order_items (so_id,product_id,qty,delivered_qty,unit_price,subtotal)
				VALUES ($1,$2,$3,0,$4,$5)`,
				s.ID, item.ProductID, item.Qty, item.UnitPrice, item.Subtotal); err != nil {
				return fmt.Errorf("create SO item: %w", err)
			}
		}
		return nil
	})
}

func (r *SalesRepository) UpdateSalesOrder(ctx context.Context, s *domain.SalesOrder, actorID int64, validateDelivery StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, delivery string
		err := tx.QueryRow(ctx, `SELECT status,delivery_status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, s.ID).Scan(&status, &delivery)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status == "Cancelled" || delivery == "Delivered" {
			return fmt.Errorf("SO tidak dapat diedit pada status saat ini")
		}
		var invoiced bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, s.ID).Scan(&invoiced); err != nil {
			return err
		}
		if invoiced {
			return fmt.Errorf("SO tidak dapat diedit karena sudah memiliki invoice")
		}
		var activeDN bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM cdt.delivery_notes
				WHERE so_id=$1 AND status='On Delivery'
			)`, s.ID).Scan(&activeDN); err != nil {
			return err
		}
		if activeDN {
			return fmt.Errorf("SO tidak dapat diedit karena memiliki Delivery Note aktif")
		}
		var customerActive bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.customers WHERE id=$1 AND is_active=TRUE)`, s.CustomerID).Scan(&customerActive); err != nil {
			return err
		}
		if !customerActive {
			return fmt.Errorf("customer tidak aktif")
		}
		deliveredByProduct := make(map[int64]int, len(s.Items))
		for i := range s.Items {
			item := &s.Items[i]
			var delivered int
			if err := tx.QueryRow(ctx, `SELECT delivered_qty FROM cdt.sales_order_items WHERE so_id=$1 AND product_id=$2 FOR UPDATE`, s.ID, item.ProductID).Scan(&delivered); err != nil && err != pgx.ErrNoRows {
				return err
			}
			if item.Qty < delivered {
				return fmt.Errorf("qty produk tidak boleh kurang dari qty terkirim")
			}
			deliveredByProduct[item.ProductID] = delivered
		}
		if _, err := tx.Exec(ctx, `
			UPDATE cdt.sales_orders SET so_date=$1,customer_id=$2,gross_total=$3,notes=$4,updated_at=NOW(),updated_by=$5
			WHERE id=$6`, s.SODate, s.CustomerID, s.GrossTotal, s.Notes, actorID, s.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cdt.sales_order_items WHERE so_id=$1`, s.ID); err != nil {
			return err
		}
		for i := range s.Items {
			item := &s.Items[i]
			item.Subtotal = financial.LineSubtotal(item.Qty, item.UnitPrice)
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.sales_order_items (so_id,product_id,qty,delivered_qty,unit_price,subtotal)
				VALUES ($1,$2,$3,$4,$5,$6)`,
				s.ID, item.ProductID, item.Qty, deliveredByProduct[item.ProductID], item.UnitPrice, item.Subtotal); err != nil {
				return err
			}
		}
		if err := recalculateSalesDelivery(ctx, tx, s.ID, actorID, validateDelivery); err != nil {
			return err
		}
		return nil
	})
}

func (r *SalesRepository) CancelSalesOrder(ctx context.Context, id int64, reason string, actorID int64, validateStatus StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, deliveryStatus string
		err := tx.QueryRow(ctx, `SELECT status,delivery_status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, id).
			Scan(&status, &deliveryStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := validateStatusTransition(validateStatus, status, "Cancelled"); err != nil {
			return err
		}
		if status == "Cancelled" {
			return nil
		}
		if deliveryStatus != "Open" {
			return fmt.Errorf("SO hanya dapat dibatalkan sebelum pengiriman dimulai")
		}
		var hasInvoice bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, id).Scan(&hasInvoice); err != nil {
			return err
		}
		if hasInvoice {
			return fmt.Errorf("SO tidak dapat dibatalkan karena sudah memiliki invoice")
		}
		var hasOpenPO bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM cdt.purchase_orders
				WHERE so_id=$1 AND approval_status IN ('Pending','Approved')
			)`, id).Scan(&hasOpenPO); err != nil {
			return err
		}
		if hasOpenPO {
			return fmt.Errorf("SO tidak dapat dibatalkan sebelum seluruh PO terkait ditolak")
		}
		var hasActiveDN bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM cdt.delivery_notes WHERE so_id=$1 AND status='On Delivery')
		`, id).Scan(&hasActiveDN); err != nil {
			return err
		}
		if hasActiveDN {
			return fmt.Errorf("SO tidak dapat dibatalkan karena memiliki Delivery Note aktif")
		}
		_, err = tx.Exec(ctx, `
			UPDATE cdt.sales_orders
			SET status='Cancelled',cancel_reason=$1,updated_at=NOW(),updated_by=$2
			WHERE id=$3`, reason, actorID, id)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "so.cancelled", EntityType: "sales_order",
			EntityID: id, Reason: reason,
			Before: map[string]any{"status": status, "delivery_status": deliveryStatus},
			After:  map[string]any{"status": "Cancelled", "delivery_status": deliveryStatus},
		})
	})
}

func recalculateSalesDelivery(ctx context.Context, tx pgx.Tx, soID, actorID int64, validateDelivery StatusTransitionValidator) error {
	var current string
	if err := tx.QueryRow(ctx, `
		SELECT delivery_status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, soID).Scan(&current); err != nil {
		return fmt.Errorf("load Sales Order delivery status: %w", err)
	}

	var qtyCount, completeCount, receivedCount int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE delivered_qty>=qty),
		       COALESCE(SUM(delivered_qty),0)
		FROM cdt.sales_order_items WHERE so_id=$1`, soID).Scan(&qtyCount, &completeCount, &receivedCount)
	if err != nil {
		return err
	}
	status := "Open"
	if qtyCount > 0 && receivedCount > 0 {
		if completeCount == qtyCount {
			status = "Delivered"
		} else {
			status = "Partial Delivered"
		}
	}
	if err := validateStatusTransition(validateDelivery, current, status); err != nil {
		return err
	}
	if current == status {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE cdt.sales_orders SET delivery_status=$1,updated_at=NOW() WHERE id=$2`, status, soID)
	if err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		UserID: actorID, Action: "so.delivery_status_changed", EntityType: "sales_order",
		EntityID: soID,
		Before:   map[string]string{"delivery_status": current},
		After:    map[string]string{"delivery_status": status},
	})
}

func (r *SalesRepository) ListActiveSalesOrdersForDelivery(ctx context.Context) ([]domain.SalesOrder, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id,s.so_number,s.so_date,s.customer_id,c.customer_code,c.name,
		       s.delivery_status,s.gross_total,s.status,s.cancel_reason,COALESCE(s.notes,''),
		       s.created_at,s.updated_at
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active' AND s.delivery_status<> 'Delivered'
		  AND NOT EXISTS(SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		ORDER BY s.so_date DESC,s.so_number DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.SalesOrder
	for rows.Next() {
		var s domain.SalesOrder
		if err := rows.Scan(&s.ID, &s.SONumber, &s.SODate, &s.CustomerID, &s.CustomerCode, &s.CustomerName, &s.DeliveryStatus, &s.GrossTotal, &s.Status, &s.CancelReason, &s.Notes, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *SalesRepository) ListDeliveryNotes(ctx context.Context) ([]domain.DeliveryNote, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT dn.id,dn.dn_number,dn.dn_date,dn.delivery_date,dn.so_id,s.so_number,
		       c.name,COALESCE(c.address,''),dn.courier_name,dn.status,dn.delivered_at,
		       dn.cancel_reason,COALESCE(dn.notes,''),dn.created_at,dn.updated_at
		FROM cdt.delivery_notes dn
		JOIN cdt.sales_orders s ON s.id=dn.so_id
		JOIN cdt.customers c ON c.id=s.customer_id
		ORDER BY dn.dn_date DESC,dn.dn_number DESC`)
	if err != nil {
		return nil, fmt.Errorf("list delivery notes: %w", err)
	}
	defer rows.Close()
	var list []domain.DeliveryNote
	for rows.Next() {
		var dn domain.DeliveryNote
		if err := rows.Scan(&dn.ID, &dn.DNNumber, &dn.DNDate, &dn.DeliveryDate, &dn.SOID, &dn.SONumber,
			&dn.CustomerName, &dn.CustomerAddress, &dn.CourierName, &dn.Status, &dn.DeliveredAt,
			&dn.CancelReason, &dn.Notes, &dn.CreatedAt, &dn.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, dn)
	}
	return list, rows.Err()
}

func (r *SalesRepository) GetDeliveryNote(ctx context.Context, id int64) (*domain.DeliveryNote, error) {
	dn := &domain.DeliveryNote{}
	err := r.pool.QueryRow(ctx, `
		SELECT dn.id,dn.dn_number,dn.dn_date,dn.delivery_date,dn.so_id,s.so_number,
		       c.name,COALESCE(c.address,''),dn.courier_name,dn.status,dn.delivered_at,
		       dn.cancel_reason,COALESCE(dn.notes,''),dn.created_at,dn.updated_at
		FROM cdt.delivery_notes dn
		JOIN cdt.sales_orders s ON s.id=dn.so_id
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE dn.id=$1`, id).Scan(
		&dn.ID, &dn.DNNumber, &dn.DNDate, &dn.DeliveryDate, &dn.SOID, &dn.SONumber,
		&dn.CustomerName, &dn.CustomerAddress, &dn.CourierName, &dn.Status, &dn.DeliveredAt,
		&dn.CancelReason, &dn.Notes, &dn.CreatedAt, &dn.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get delivery note: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT i.id,i.dn_id,i.so_item_id,i.product_id,p.product_code,p.name,i.qty
		FROM cdt.delivery_note_items i
		JOIN cdt.products p ON p.id=i.product_id
		WHERE i.dn_id=$1
		ORDER BY i.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list delivery note items: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item domain.DeliveryNoteItem
		if err := rows.Scan(&item.ID, &item.DNID, &item.SOItemID, &item.ProductID, &item.ProductCode, &item.ProductName, &item.Qty); err != nil {
			return nil, err
		}
		dn.Items = append(dn.Items, item)
	}
	return dn, rows.Err()
}

func (r *SalesRepository) GetSalesOrderForDelivery(ctx context.Context, id int64) (*domain.SalesOrder, error) {
	s, err := r.GetSalesOrder(ctx, id)
	if err != nil {
		return nil, err
	}
	for i := range s.Items {
		item := &s.Items[i]
		var activeQty int
		err := r.pool.QueryRow(ctx, `
			SELECT COALESCE(SUM(dni.qty),0)
			FROM cdt.delivery_note_items dni
			JOIN cdt.delivery_notes dn ON dn.id=dni.dn_id
			WHERE dni.so_item_id=$1 AND dn.status='On Delivery'`, item.ID).Scan(&activeQty)
		if err != nil {
			return nil, err
		}
		item.RemainingQty = item.Qty - item.DeliveredQty - activeQty
		if item.RemainingQty < 0 {
			item.RemainingQty = 0
		}
	}
	return s, nil
}

func (r *SalesRepository) CreateDeliveryNote(ctx context.Context, soID int64, deliveryDate time.Time, courierName string, items []domain.DeliveryNoteItem, notes string, actorID int64) (*domain.DeliveryNote, error) {
	dn := &domain.DeliveryNote{}
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, soID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status != "Active" {
			return fmt.Errorf("SO tidak aktif")
		}
		var invoiced bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, soID).Scan(&invoiced); err != nil {
			return err
		}
		if invoiced {
			return fmt.Errorf("SO sudah memiliki invoice")
		}

		type pendingItem struct {
			soItemID  int64
			productID int64
			qty       int
		}
		var pendingItems []pendingItem
		requestedBySOItem := make(map[int64]int)
		requestedByProduct := make(map[int64]int)
		totalQty := 0
		for i := range items {
			item := items[i]
			if item.Qty <= 0 {
				continue
			}
			totalQty += item.Qty
			var qty, delivered int
			var productID int64
			err := tx.QueryRow(ctx, `
				SELECT qty,delivered_qty,product_id
				FROM cdt.sales_order_items WHERE id=$1 AND so_id=$2 FOR UPDATE`, item.SOItemID, soID).Scan(&qty, &delivered, &productID)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("SO item tidak valid")
			}
			if err != nil {
				return err
			}
			var activeQty int
			if err := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(dni.qty),0)
				FROM cdt.delivery_note_items dni
				JOIN cdt.delivery_notes dn ON dn.id=dni.dn_id
				WHERE dni.so_item_id=$1 AND dn.status='On Delivery'`, item.SOItemID).Scan(&activeQty); err != nil {
				return err
			}
			remaining := qty - delivered - activeQty - requestedBySOItem[item.SOItemID]
			if item.Qty > remaining {
				return fmt.Errorf("qty pengiriman melebihi sisa SO untuk produk ID %d", productID)
			}
			requestedBySOItem[item.SOItemID] += item.Qty
			requestedByProduct[productID] += item.Qty
			pendingItems = append(pendingItems, pendingItem{soItemID: item.SOItemID, productID: productID, qty: item.Qty})
		}
		if totalQty <= 0 {
			return fmt.Errorf("minimal satu item pengiriman harus lebih dari 0")
		}

		productIDs := make([]int64, 0, len(requestedByProduct))
		for productID := range requestedByProduct {
			productIDs = append(productIDs, productID)
		}
		if err := ensureWarehouseStockRows(ctx, tx, productIDs); err != nil {
			return err
		}
		stocks, err := lockWarehouseStocks(ctx, tx, productIDs)
		if err != nil {
			return err
		}
		for _, productID := range sortedUniqueIDs(productIDs) {
			if err := validateAvailableStock(productID, stocks[productID], requestedByProduct[productID]); err != nil {
				return err
			}
		}

		number, err := db.NextDocumentNumber(ctx, tx, "DN", db.NowWIB())
		if err != nil {
			return err
		}
		dn.DNNumber = number
		dn.DNDate = db.NowWIB()
		dn.DeliveryDate = deliveryDate.In(db.WIB())
		dn.SOID = soID
		dn.CourierName = courierName
		dn.Status = "On Delivery"
		dn.Notes = notes
		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.delivery_notes
			  (dn_number,dn_date,delivery_date,courier_name,so_id,status,notes,created_by,updated_by)
			VALUES ($1,$2,$3,$4,$5,'On Delivery',$6,$7,$7) RETURNING id,created_at,updated_at`,
			number, dn.DNDate, dn.DeliveryDate, courierName, soID, notes, actorID).Scan(&dn.ID, &dn.CreatedAt, &dn.UpdatedAt); err != nil {
			return err
		}
		for _, item := range pendingItems {
			if _, err := tx.Exec(ctx, `UPDATE cdt.warehouse_stocks SET reserved_qty=reserved_qty+$1,updated_at=NOW() WHERE product_id=$2`, item.qty, item.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO cdt.delivery_note_items (dn_id,so_item_id,product_id,qty) VALUES ($1,$2,$3,$4)`, dn.ID, item.soItemID, item.productID, item.qty); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id,ref_type,ref_id,good_delta,defective_delta,reserved_delta,notes,created_by)
				VALUES ($1,'DN',$2,0,0,$3,$4,$5)`, item.productID, dn.ID, item.qty, fmt.Sprintf("Delivery Note %s", dn.DNNumber), actorID); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "dn.created", EntityType: "delivery_note", EntityID: dn.ID,
			After: map[string]any{"status": dn.Status, "so_id": soID, "item_count": len(pendingItems)},
		})
	})
	if err != nil {
		return nil, err
	}
	dn.Items = items
	return dn, nil
}

func (r *SalesRepository) ConfirmDelivered(ctx context.Context, id int64, actorID int64, validateDN, validateSODelivery StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		var soID int64
		err := tx.QueryRow(ctx, `SELECT status,so_id FROM cdt.delivery_notes WHERE id=$1 FOR UPDATE`, id).Scan(&status, &soID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := validateStatusTransition(validateDN, status, "Delivered"); err != nil {
			return err
		}
		if status == "Delivered" {
			return nil
		}
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, soID).Scan(&soID); err != nil {
			return fmt.Errorf("lock Sales Order for delivery confirmation: %w", err)
		}
		rows, err := tx.Query(ctx, `SELECT so_item_id,product_id,qty FROM cdt.delivery_note_items WHERE dn_id=$1`, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		type deliveredItem struct {
			soItemID  int64
			productID int64
			qty       int
		}
		var items []deliveredItem
		for rows.Next() {
			var v deliveredItem
			if err := rows.Scan(&v.soItemID, &v.productID, &v.qty); err != nil {
				return err
			}
			items = append(items, v)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()

		productIDs := make([]int64, 0, len(items))
		neededByProduct := make(map[int64]int)
		for _, item := range items {
			productIDs = append(productIDs, item.productID)
			neededByProduct[item.productID] += item.qty
		}
		stocks, err := lockWarehouseStocks(ctx, tx, productIDs)
		if err != nil {
			return err
		}
		for _, productID := range sortedUniqueIDs(productIDs) {
			stock := stocks[productID]
			needed := neededByProduct[productID]
			if stock.good < needed || stock.reserved < needed {
				return fmt.Errorf(
					"stok baik atau reserve tidak cukup untuk menyelesaikan DN produk ID %d: baik %d, reserve %d, dibutuhkan %d",
					productID, stock.good, stock.reserved, needed,
				)
			}
		}
		for _, item := range items {
			if _, err := tx.Exec(ctx, `UPDATE cdt.warehouse_stocks SET good_qty=good_qty-$1,reserved_qty=reserved_qty-$2,updated_at=NOW() WHERE product_id=$3`,
				item.qty, item.qty, item.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE cdt.sales_order_items SET delivered_qty=delivered_qty+$1 WHERE id=$2`, item.qty, item.soItemID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id,ref_type,ref_id,good_delta,defective_delta,reserved_delta,notes,created_by)
				VALUES ($1,'DN_DELIVERED',$2,$3,0,$4,$5,$6)`,
				item.productID, id, -item.qty, -item.qty, "Delivery confirmed", actorID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE cdt.delivery_notes SET status='Delivered',delivered_at=NOW(),updated_at=NOW(),updated_by=$1 WHERE id=$2`, actorID, id); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "dn.delivered", EntityType: "delivery_note", EntityID: id,
			Before: map[string]string{"status": status},
			After:  map[string]string{"status": "Delivered"},
		}); err != nil {
			return err
		}
		return recalculateSalesDelivery(ctx, tx, soID, actorID, validateSODelivery)
	})
}

func (r *SalesRepository) CancelDelivered(ctx context.Context, id int64, reason string, actorID int64, validateDN, validateSODelivery StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		var soID int64
		err := tx.QueryRow(ctx, `SELECT status,so_id FROM cdt.delivery_notes WHERE id=$1 FOR UPDATE`, id).Scan(&status, &soID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := validateStatusTransition(validateDN, status, "Cancelled"); err != nil {
			return err
		}
		if status == "Cancelled" {
			return nil
		}
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, soID).Scan(&soID); err != nil {
			return fmt.Errorf("lock Sales Order for delivery cancellation: %w", err)
		}
		var invoiced bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, soID).Scan(&invoiced); err != nil {
			return err
		}
		if invoiced {
			return fmt.Errorf("SO sudah memiliki invoice")
		}
		rows, err := tx.Query(ctx, `SELECT so_item_id,product_id,qty FROM cdt.delivery_note_items WHERE dn_id=$1`, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		type cancelItem struct {
			soItemID  int64
			productID int64
			qty       int
		}
		var items []cancelItem
		for rows.Next() {
			var v cancelItem
			if err := rows.Scan(&v.soItemID, &v.productID, &v.qty); err != nil {
				return err
			}
			items = append(items, v)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()

		productIDs := make([]int64, 0, len(items))
		neededBySOItem := make(map[int64]int)
		for _, item := range items {
			productIDs = append(productIDs, item.productID)
			neededBySOItem[item.soItemID] += item.qty
		}
		if _, err := lockWarehouseStocks(ctx, tx, productIDs); err != nil {
			return err
		}
		for soItemID, needed := range neededBySOItem {
			var delivered int
			if err := tx.QueryRow(ctx, `
				SELECT delivered_qty FROM cdt.sales_order_items
				WHERE id=$1 AND so_id=$2 FOR UPDATE`, soItemID, soID).Scan(&delivered); err != nil {
				return fmt.Errorf("lock Sales Order item for delivery cancellation: %w", err)
			}
			if delivered < needed {
				return fmt.Errorf("qty terkirim tidak cukup untuk membatalkan DN pada item SO ID %d", soItemID)
			}
		}
		for _, item := range items {
			if _, err := tx.Exec(ctx, `UPDATE cdt.warehouse_stocks SET good_qty=good_qty+$1,updated_at=NOW() WHERE product_id=$2`, item.qty, item.productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE cdt.sales_order_items SET delivered_qty=delivered_qty-$1 WHERE id=$2`, item.qty, item.soItemID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id,ref_type,ref_id,good_delta,defective_delta,reserved_delta,notes,created_by)
				VALUES ($1,'DN_CANCEL',$2,$3,0,0,$4,$5)`,
				item.productID, id, item.qty, reason, actorID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE cdt.delivery_notes SET status='Cancelled',cancel_reason=$1,updated_at=NOW(),updated_by=$2 WHERE id=$3`, reason, actorID, id); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "dn.cancelled", EntityType: "delivery_note", EntityID: id, Reason: reason,
			Before: map[string]string{"status": status},
			After:  map[string]string{"status": "Cancelled"},
		}); err != nil {
			return err
		}
		return recalculateSalesDelivery(ctx, tx, soID, actorID, validateSODelivery)
	})
}
