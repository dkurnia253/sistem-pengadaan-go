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

type SalesReturnRepository struct {
	pool *pgxpool.Pool
}

func NewSalesReturnRepository(pool *pgxpool.Pool) *SalesReturnRepository {
	return &SalesReturnRepository{pool: pool}
}

func (r *SalesReturnRepository) SearchEligibleSalesOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.so_number || ' — ' || c.name
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active'
		  AND s.delivery_status <> 'Open'
		  AND EXISTS (SELECT 1 FROM cdt.sales_order_items soi WHERE soi.so_id=s.id AND soi.delivered_qty > 0)
		  AND (s.so_number ILIKE $1 ESCAPE '!' OR c.name ILIKE $1 ESCAPE '!')
		ORDER BY s.so_date DESC, s.so_number DESC
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search eligible SO for return: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *SalesReturnRepository) ListEligibleSalesOrders(ctx context.Context) ([]domain.SalesOrder, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.so_number, s.so_date, s.customer_id, c.customer_code, c.name, s.delivery_status, s.gross_total, s.status
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active'
		  AND s.delivery_status <> 'Open'
		  AND EXISTS (SELECT 1 FROM cdt.sales_order_items soi WHERE soi.so_id=s.id AND soi.delivered_qty > 0)
		ORDER BY s.so_date DESC, s.id DESC
		LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("list eligible SO for return: %w", err)
	}
	defer rows.Close()
	var list []domain.SalesOrder
	for rows.Next() {
		var v domain.SalesOrder
		if err := rows.Scan(&v.ID, &v.SONumber, &v.SODate, &v.CustomerID, &v.CustomerCode, &v.CustomerName, &v.DeliveryStatus, &v.GrossTotal, &v.Status); err != nil {
			return nil, fmt.Errorf("scan eligible SO for return: %w", err)
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *SalesReturnRepository) GetSalesOrderForReturn(ctx context.Context, soID int64) (*domain.SalesOrder, *domain.SalesReturnInvoiceInfo, error) {
	var s domain.SalesOrder
	err := r.pool.QueryRow(ctx, `
		SELECT s.id, s.so_number, s.so_date, s.customer_id, c.customer_code, c.name, c.address, s.delivery_status, s.gross_total, s.status
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.id=$1`, soID).
		Scan(&s.ID, &s.SONumber, &s.SODate, &s.CustomerID, &s.CustomerCode, &s.CustomerName, &s.CustomerAddress, &s.DeliveryStatus, &s.GrossTotal, &s.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get SO for return: %w", err)
	}
	if s.Status != "Active" || s.DeliveryStatus == "Open" {
		return nil, nil, fmt.Errorf("Sales Order belum memiliki pengiriman atau sudah dibatalkan")
	}

	rows, err := r.pool.Query(ctx, `
		SELECT i.id, i.so_id, i.product_id, p.product_code, p.name, i.qty, i.delivered_qty, i.returned_qty, i.unit_price, i.subtotal
		FROM cdt.sales_order_items i
		JOIN cdt.products p ON p.id=i.product_id
		WHERE i.so_id=$1 AND i.delivered_qty > 0
		ORDER BY i.id`, soID)
	if err != nil {
		return nil, nil, fmt.Errorf("list SO items for return: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.SalesOrderItem
		if err := rows.Scan(&it.ID, &it.SOID, &it.ProductID, &it.ProductCode, &it.ProductName, &it.Qty, &it.DeliveredQty, &it.ReturnedQty, &it.UnitPrice, &it.Subtotal); err != nil {
			return nil, nil, fmt.Errorf("scan SO item for return: %w", err)
		}
		it.RemainingQty = it.Qty - it.DeliveredQty
		s.Items = append(s.Items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate SO items for return: %w", err)
	}
	if len(s.Items) == 0 {
		return nil, nil, fmt.Errorf("Sales Order tidak memiliki item terkirim yang dapat diretur")
	}

	var invInfo domain.SalesReturnInvoiceInfo
	err = r.pool.QueryRow(ctx, `
		SELECT inv.id, inv.invoice_number, inv.payment_status, inv.net_amount,
		       COALESCE((SELECT SUM(cn.amount) FROM cdt.credit_notes cn WHERE cn.invoice_id=inv.id AND cn.status='Posted'), 0)
		FROM cdt.sales_invoices inv
		WHERE inv.so_id=$1`, soID).
		Scan(&invInfo.InvoiceID, &invInfo.InvoiceNumber, &invInfo.PaymentStatus, &invInfo.NetAmount, &invInfo.CreditedAmount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &s, nil, nil
		}
		return nil, nil, fmt.Errorf("load SO invoice for return: %w", err)
	}
	invInfo.RemainingAmount = invInfo.NetAmount.Sub(invInfo.CreditedAmount)
	if invInfo.RemainingAmount.IsNegative() {
		invInfo.RemainingAmount = decimal.Zero
	}
	return &s, &invInfo, nil
}

func (r *SalesReturnRepository) ListSalesReturns(ctx context.Context) ([]domain.SalesReturn, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT sr.id, sr.sr_number, sr.sr_date, sr.so_id, so.so_number, sr.dn_id, COALESCE(dn.dn_number,''),
		       so.customer_id, c.name, sr.status, sr.cancel_reason, sr.notes,
		       COALESCE((SELECT SUM(sri.subtotal) FROM cdt.sales_return_items sri WHERE sri.sr_id=sr.id), 0),
		       sr.created_at, sr.updated_at
		FROM cdt.sales_returns sr
		JOIN cdt.sales_orders so ON so.id=sr.so_id
		JOIN cdt.customers c ON c.id=so.customer_id
		LEFT JOIN cdt.delivery_notes dn ON dn.id=sr.dn_id
		ORDER BY sr.sr_date DESC, sr.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sales returns: %w", err)
	}
	defer rows.Close()
	var list []domain.SalesReturn
	for rows.Next() {
		var sr domain.SalesReturn
		if err := rows.Scan(
			&sr.ID, &sr.SRNumber, &sr.SRDate, &sr.SOID, &sr.SONumber, &sr.DNID, &sr.DNNumber,
			&sr.CustomerID, &sr.CustomerName, &sr.Status, &sr.CancelReason, &sr.Notes,
			&sr.TotalAmount, &sr.CreatedAt, &sr.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan sales return: %w", err)
		}
		list = append(list, sr)
	}
	return list, rows.Err()
}

func (r *SalesReturnRepository) GetSalesReturn(ctx context.Context, id int64) (*domain.SalesReturn, error) {
	var sr domain.SalesReturn
	err := r.pool.QueryRow(ctx, `
		SELECT sr.id, sr.sr_number, sr.sr_date, sr.so_id, so.so_number, sr.dn_id, COALESCE(dn.dn_number,''),
		       so.customer_id, c.name, sr.status, sr.cancel_reason, sr.notes,
		       COALESCE((SELECT SUM(sri.subtotal) FROM cdt.sales_return_items sri WHERE sri.sr_id=sr.id), 0),
		       sr.created_at, sr.updated_at
		FROM cdt.sales_returns sr
		JOIN cdt.sales_orders so ON so.id=sr.so_id
		JOIN cdt.customers c ON c.id=so.customer_id
		LEFT JOIN cdt.delivery_notes dn ON dn.id=sr.dn_id
		WHERE sr.id=$1`, id).
		Scan(
			&sr.ID, &sr.SRNumber, &sr.SRDate, &sr.SOID, &sr.SONumber, &sr.DNID, &sr.DNNumber,
			&sr.CustomerID, &sr.CustomerName, &sr.Status, &sr.CancelReason, &sr.Notes,
			&sr.TotalAmount, &sr.CreatedAt, &sr.UpdatedAt,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sales return: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT sri.id, sri.sr_id, sri.so_item_id, sri.product_id, p.product_code, p.name,
		       sri.qty, sri.good_qty, sri.defective_qty, sri.unit_price, sri.subtotal, sri.reason
		FROM cdt.sales_return_items sri
		JOIN cdt.products p ON p.id=sri.product_id
		WHERE sri.sr_id=$1
		ORDER BY sri.id`, id)
	if err != nil {
		return nil, fmt.Errorf("list sales return items: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.SalesReturnItem
		if err := rows.Scan(
			&it.ID, &it.SRID, &it.SOItemID, &it.ProductID, &it.ProductCode, &it.ProductName,
			&it.Qty, &it.GoodQty, &it.DefectiveQty, &it.UnitPrice, &it.Subtotal, &it.Reason,
		); err != nil {
			return nil, fmt.Errorf("scan sales return item: %w", err)
		}
		sr.Items = append(sr.Items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sales return items: %w", err)
	}

	var cn domain.CreditNote
	err = r.pool.QueryRow(ctx, `
		SELECT cn.id, cn.credit_note_number, cn.credit_note_date, cn.invoice_id, inv.invoice_number,
		       cn.sr_id, cn.amount, cn.status, cn.reason, cn.notes, cn.created_at, cn.updated_at
		FROM cdt.credit_notes cn
		JOIN cdt.sales_invoices inv ON inv.id=cn.invoice_id
		WHERE cn.sr_id=$1
		ORDER BY cn.id DESC
		LIMIT 1`, id).
		Scan(
			&cn.ID, &cn.CreditNoteNumber, &cn.CreditNoteDate, &cn.InvoiceID, &cn.InvoiceNumber,
			&cn.SRID, &cn.Amount, &cn.Status, &cn.Reason, &cn.Notes, &cn.CreatedAt, &cn.UpdatedAt,
		)
	if err == nil {
		cn.SRNumber = sr.SRNumber
		sr.CreditNote = &cn
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("get credit note for SR: %w", err)
	}

	return &sr, nil
}

func (r *SalesReturnRepository) CreateSalesReturn(ctx context.Context, sr *domain.SalesReturn, actorID int64, validateSODelivery StatusTransitionValidator) (*domain.SalesReturn, error) {
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var soStatus, deliveryStatus string
		err := tx.QueryRow(ctx, `SELECT status, delivery_status FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, sr.SOID).
			Scan(&soStatus, &deliveryStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock sales order for return: %w", err)
		}
		if soStatus != "Active" || deliveryStatus == "Open" {
			return fmt.Errorf("Sales Order belum memiliki pengiriman atau sudah dibatalkan")
		}

		if sr.DNID != nil && *sr.DNID > 0 {
			var dnSOID int64
			var dnStatus string
			err := tx.QueryRow(ctx, `SELECT so_id, status FROM cdt.delivery_notes WHERE id=$1`, *sr.DNID).Scan(&dnSOID, &dnStatus)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("Delivery Note tidak ditemukan")
			}
			if err != nil {
				return fmt.Errorf("check delivery note for return: %w", err)
			}
			if dnSOID != sr.SOID || dnStatus != "Delivered" {
				return fmt.Errorf("Delivery Note tidak sesuai SO atau belum Delivered")
			}
		} else {
			sr.DNID = nil
		}

		productIDs := make([]int64, 0, len(sr.Items))
		totalAmount := decimal.Zero
		for i := range sr.Items {
			item := &sr.Items[i]
			var productID int64
			var deliveredQty int
			var unitPrice decimal.Decimal
			err := tx.QueryRow(ctx, `
				SELECT product_id, delivered_qty, unit_price
				FROM cdt.sales_order_items
				WHERE id=$1 AND so_id=$2
				FOR UPDATE`, item.SOItemID, sr.SOID).
				Scan(&productID, &deliveredQty, &unitPrice)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("item SO ID %d tidak ditemukan pada SO ini", item.SOItemID)
			}
			if err != nil {
				return fmt.Errorf("lock sales order item for return: %w", err)
			}
			if item.Qty <= 0 || item.Qty != item.GoodQty+item.DefectiveQty {
				return fmt.Errorf("qty retur item SO ID %d harus sama dengan jumlah kondisi baik dan rusak", item.SOItemID)
			}
			if item.Qty > deliveredQty {
				return fmt.Errorf("qty retur (%d) melebihi qty terkirim saat ini (%d) untuk item SO ID %d", item.Qty, deliveredQty, item.SOItemID)
			}
			item.ProductID = productID
			item.UnitPrice = unitPrice
			item.Subtotal = financial.LineSubtotal(item.Qty, unitPrice)
			totalAmount = totalAmount.Add(item.Subtotal)
			productIDs = append(productIDs, productID)
		}

		if err := ensureWarehouseStockRows(ctx, tx, productIDs); err != nil {
			return err
		}
		if _, err := lockWarehouseStocks(ctx, tx, productIDs); err != nil {
			return err
		}

		nowWIB := db.NowWIB()
		srNumber, err := db.NextDocumentNumber(ctx, tx, "SR", nowWIB)
		if err != nil {
			return fmt.Errorf("generate SR number: %w", err)
		}
		sr.SRNumber = srNumber
		sr.Status = "Posted"
		sr.TotalAmount = totalAmount

		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.sales_returns (sr_number, sr_date, so_id, dn_id, status, notes, created_by, updated_by)
			VALUES ($1, $2, $3, $4, 'Posted', $5, $6, $6)
			RETURNING id, created_at, updated_at`,
			sr.SRNumber, sr.SRDate, sr.SOID, sr.DNID, sr.Notes, actorID).
			Scan(&sr.ID, &sr.CreatedAt, &sr.UpdatedAt); err != nil {
			return fmt.Errorf("insert sales return: %w", err)
		}

		for i := range sr.Items {
			item := &sr.Items[i]
			item.SRID = sr.ID
			if err := tx.QueryRow(ctx, `
				INSERT INTO cdt.sales_return_items (sr_id, so_item_id, product_id, qty, good_qty, defective_qty, unit_price, subtotal, reason)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				RETURNING id`,
				sr.ID, item.SOItemID, item.ProductID, item.Qty, item.GoodQty, item.DefectiveQty, item.UnitPrice, item.Subtotal, item.Reason).
				Scan(&item.ID); err != nil {
				return fmt.Errorf("insert sales return item: %w", err)
			}
			if _, err := tx.Exec(ctx, `
				UPDATE cdt.warehouse_stocks
				SET good_qty = good_qty + $1, defective_qty = defective_qty + $2, updated_at = NOW()
				WHERE product_id = $3`,
				item.GoodQty, item.DefectiveQty, item.ProductID); err != nil {
				return fmt.Errorf("update warehouse stock for return: %w", err)
			}
			if _, err := tx.Exec(ctx, `
				UPDATE cdt.sales_order_items
				SET delivered_qty = delivered_qty - $1, returned_qty = returned_qty + $1
				WHERE id = $2`,
				item.Qty, item.SOItemID); err != nil {
				return fmt.Errorf("update SO item returned_qty: %w", err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id, ref_type, ref_id, good_delta, defective_delta, reserved_delta, notes, created_by)
				VALUES ($1, 'SR', $2, $3, $4, 0, $5, $6)`,
				item.ProductID, sr.ID, item.GoodQty, item.DefectiveQty, sr.SRNumber, actorID); err != nil {
				return fmt.Errorf("insert stock movement for SR: %w", err)
			}
		}

		if err := recalculateSalesDelivery(ctx, tx, sr.SOID, actorID, validateSODelivery); err != nil {
			return err
		}

		if sr.CreateCreditNote {
			var invID int64
			var invNumber string
			var netAmount decimal.Decimal
			err := tx.QueryRow(ctx, `
				SELECT id, invoice_number, net_amount
				FROM cdt.sales_invoices
				WHERE so_id=$1
				FOR UPDATE`, sr.SOID).
				Scan(&invID, &invNumber, &netAmount)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("SO belum memiliki Sales Invoice untuk dibuatkan Credit Note")
			}
			if err != nil {
				return fmt.Errorf("lock invoice for credit note: %w", err)
			}

			var credited decimal.Decimal
			if err := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(amount), 0)
				FROM cdt.credit_notes
				WHERE invoice_id=$1 AND status='Posted'`, invID).Scan(&credited); err != nil {
				return fmt.Errorf("sum existing credit notes: %w", err)
			}
			remaining := netAmount.Sub(credited)
			if totalAmount.GreaterThan(remaining) {
				return fmt.Errorf("nilai Credit Note (%s) melebihi sisa tagihan invoice (%s)", totalAmount.StringFixed(2), remaining.StringFixed(2))
			}

			cnNumber, err := db.NextDocumentNumber(ctx, tx, "CN", nowWIB)
			if err != nil {
				return fmt.Errorf("generate CN number: %w", err)
			}
			cn := &domain.CreditNote{
				CreditNoteNumber: cnNumber,
				CreditNoteDate:   sr.SRDate,
				InvoiceID:        invID,
				InvoiceNumber:    invNumber,
				SRID:             &sr.ID,
				SRNumber:         sr.SRNumber,
				Amount:           totalAmount,
				Status:           "Posted",
				Notes:            sr.Notes,
				CreatedBy:        actorID,
			}
			if err := tx.QueryRow(ctx, `
				INSERT INTO cdt.credit_notes (credit_note_number, credit_note_date, invoice_id, sr_id, amount, status, notes, created_by, updated_by)
				VALUES ($1, $2, $3, $4, $5, 'Posted', $6, $7, $7)
				RETURNING id, created_at, updated_at`,
				cn.CreditNoteNumber, cn.CreditNoteDate, cn.InvoiceID, sr.ID, cn.Amount, cn.Notes, actorID).
				Scan(&cn.ID, &cn.CreatedAt, &cn.UpdatedAt); err != nil {
				return fmt.Errorf("insert credit note: %w", err)
			}
			sr.CreditNote = cn

			if err := audit.Record(ctx, tx, audit.Entry{
				UserID:     actorID,
				Action:     "credit_note.posted",
				EntityType: "credit_note",
				EntityID:   cn.ID,
				After: map[string]any{
					"credit_note_number": cn.CreditNoteNumber,
					"invoice_id":         cn.InvoiceID,
					"sr_id":              sr.ID,
					"amount":             cn.Amount.StringFixed(2),
					"status":             "Posted",
				},
			}); err != nil {
				return err
			}
		}

		return audit.Record(ctx, tx, audit.Entry{
			UserID:     actorID,
			Action:     "sr.posted",
			EntityType: "sales_return",
			EntityID:   sr.ID,
			After: map[string]any{
				"sr_number":  sr.SRNumber,
				"so_id":      sr.SOID,
				"item_count": len(sr.Items),
				"status":     "Posted",
			},
		})
	})
	if err != nil {
		return nil, err
	}
	return sr, nil
}

func (r *SalesReturnRepository) CancelSalesReturn(ctx context.Context, id int64, reason string, actorID int64, validateSR, validateSODelivery StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, srNumber string
		var soID int64
		err := tx.QueryRow(ctx, `SELECT status, so_id, sr_number FROM cdt.sales_returns WHERE id=$1 FOR UPDATE`, id).
			Scan(&status, &soID, &srNumber)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock sales return: %w", err)
		}
		if err := validateStatusTransition(validateSR, status, "Cancelled"); err != nil {
			return err
		}
		if status == "Cancelled" {
			return nil
		}

		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, soID).Scan(&soID); err != nil {
			return fmt.Errorf("lock sales order for SR cancellation: %w", err)
		}

		rows, err := tx.Query(ctx, `
			SELECT so_item_id, product_id, qty, good_qty, defective_qty
			FROM cdt.sales_return_items
			WHERE sr_id=$1
			ORDER BY id`, id)
		if err != nil {
			return fmt.Errorf("load SR items for cancellation: %w", err)
		}
		defer rows.Close()

		type cancelItem struct {
			soItemID     int64
			productID    int64
			qty          int
			goodQty      int
			defectiveQty int
		}
		var items []cancelItem
		productIDs := make([]int64, 0)
		for rows.Next() {
			var it cancelItem
			if err := rows.Scan(&it.soItemID, &it.productID, &it.qty, &it.goodQty, &it.defectiveQty); err != nil {
				return fmt.Errorf("scan SR item for cancellation: %w", err)
			}
			items = append(items, it)
			productIDs = append(productIDs, it.productID)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()

		stocks, err := lockWarehouseStocks(ctx, tx, productIDs)
		if err != nil {
			return err
		}
		neededGood := make(map[int64]int)
		neededDefective := make(map[int64]int)
		for _, it := range items {
			neededGood[it.productID] += it.goodQty
			neededDefective[it.productID] += it.defectiveQty
		}
		for _, pid := range sortedUniqueIDs(productIDs) {
			stock := stocks[pid]
			available := stock.good - stock.reserved
			if available < neededGood[pid] || stock.defective < neededDefective[pid] {
				if available < 0 {
					available = 0
				}
				return fmt.Errorf(
					"stok tidak cukup untuk membatalkan SR produk ID %d: baik tersedia %d (dibutuhkan %d), rusak tersedia %d (dibutuhkan %d)",
					pid, available, neededGood[pid], stock.defective, neededDefective[pid],
				)
			}
		}

		for _, it := range items {
			var returnedQty int
			if err := tx.QueryRow(ctx, `
				SELECT returned_qty FROM cdt.sales_order_items
				WHERE id=$1 AND so_id=$2 FOR UPDATE`, it.soItemID, soID).Scan(&returnedQty); err != nil {
				return fmt.Errorf("lock SO item for SR cancellation: %w", err)
			}
			if returnedQty < it.qty {
				return fmt.Errorf("qty retur pada item SO ID %d tidak cukup untuk dibatalkan", it.soItemID)
			}

			if _, err := tx.Exec(ctx, `
				UPDATE cdt.warehouse_stocks
				SET good_qty = good_qty - $1, defective_qty = defective_qty - $2, updated_at = NOW()
				WHERE product_id = $3`,
				it.goodQty, it.defectiveQty, it.productID); err != nil {
				return fmt.Errorf("reverse warehouse stock for SR cancellation: %w", err)
			}
			if _, err := tx.Exec(ctx, `
				UPDATE cdt.sales_order_items
				SET delivered_qty = delivered_qty + $1, returned_qty = returned_qty - $1
				WHERE id = $2`,
				it.qty, it.soItemID); err != nil {
				return fmt.Errorf("reverse SO item returned_qty: %w", err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cdt.stock_movements (product_id, ref_type, ref_id, good_delta, defective_delta, reserved_delta, notes, created_by)
				VALUES ($1, 'SR_CANCEL', $2, $3, $4, 0, $5, $6)`,
				it.productID, id, -it.goodQty, -it.defectiveQty, reason, actorID); err != nil {
				return fmt.Errorf("insert stock movement for SR cancellation: %w", err)
			}
		}

		cnRows, err := tx.Query(ctx, `
			SELECT id FROM cdt.credit_notes
			WHERE sr_id=$1 AND status='Posted'
			FOR UPDATE`, id)
		if err != nil {
			return fmt.Errorf("lock credit notes for SR cancellation: %w", err)
		}
		var cnIDs []int64
		for cnRows.Next() {
			var cnID int64
			if err := cnRows.Scan(&cnID); err != nil {
				cnRows.Close()
				return err
			}
			cnIDs = append(cnIDs, cnID)
		}
		if err := cnRows.Err(); err != nil {
			cnRows.Close()
			return err
		}
		cnRows.Close()

		for _, cnID := range cnIDs {
			if _, err := tx.Exec(ctx, `
				UPDATE cdt.credit_notes
				SET status='Cancelled', reason=$1, updated_at=NOW(), updated_by=$2
				WHERE id=$3`, reason, actorID, cnID); err != nil {
				return fmt.Errorf("cancel credit note %d: %w", cnID, err)
			}
			if err := audit.Record(ctx, tx, audit.Entry{
				UserID:     actorID,
				Action:     "credit_note.cancelled",
				EntityType: "credit_note",
				EntityID:   cnID,
				Reason:     reason,
				Before:     map[string]string{"status": "Posted"},
				After:      map[string]string{"status": "Cancelled"},
			}); err != nil {
				return err
			}
		}

		if _, err := tx.Exec(ctx, `
			UPDATE cdt.sales_returns
			SET status='Cancelled', cancel_reason=$1, updated_at=NOW(), updated_by=$2
			WHERE id=$3`, reason, actorID, id); err != nil {
			return fmt.Errorf("cancel sales return: %w", err)
		}

		if err := audit.Record(ctx, tx, audit.Entry{
			UserID:     actorID,
			Action:     "sr.cancelled",
			EntityType: "sales_return",
			EntityID:   id,
			Reason:     reason,
			Before:     map[string]string{"status": status},
			After:      map[string]string{"status": "Cancelled"},
		}); err != nil {
			return err
		}

		return recalculateSalesDelivery(ctx, tx, soID, actorID, validateSODelivery)
	})
}
