package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
)

type Milestone5Repository struct {
	pool *pgxpool.Pool
}

func NewMilestone5Repository(pool *pgxpool.Pool) *Milestone5Repository {
	return &Milestone5Repository{pool: pool}
}

func (r *Milestone5Repository) ListTaxSettings(ctx context.Context) ([]domain.TaxSetting, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id,ppn_rate,pph22_rate,effective_date,description,is_active,created_at,updated_at
		FROM cdt.tax_settings
		ORDER BY effective_date DESC,id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list tax settings: %w", err)
	}
	defer rows.Close()
	var list []domain.TaxSetting
	for rows.Next() {
		var t domain.TaxSetting
		if err := rows.Scan(&t.ID, &t.PPNRate, &t.PPh22Rate, &t.EffectiveDate, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *Milestone5Repository) GetActiveTax(ctx context.Context) (*domain.TaxSetting, error) {
	t := &domain.TaxSetting{}
	err := r.pool.QueryRow(ctx, `
		SELECT id,ppn_rate,pph22_rate,effective_date,description,is_active,created_at,updated_at
		FROM cdt.tax_settings WHERE is_active=TRUE LIMIT 1`).Scan(
		&t.ID, &t.PPNRate, &t.PPh22Rate, &t.EffectiveDate, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get active tax: %w", err)
	}
	return t, nil
}

func (r *Milestone5Repository) CreateTax(ctx context.Context, t *domain.TaxSetting, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if t.IsActive {
			if err := deactivateActiveTaxes(ctx, tx, actorID, 0); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.tax_settings (ppn_rate,pph22_rate,effective_date,description,is_active,created_by,updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$6) RETURNING id,created_at,updated_at`,
			t.PPNRate, t.PPh22Rate, t.EffectiveDate, t.Description, t.IsActive, actorID).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return fmt.Errorf("create tax setting: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "master_tax.created", EntityType: "tax_setting", EntityID: t.ID,
			After: taxAuditData(t),
		})
	})
}

func (r *Milestone5Repository) UpdateTax(ctx context.Context, t *domain.TaxSetting, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		before, err := getTaxSettingForUpdate(ctx, tx, t.ID)
		if err != nil {
			return err
		}
		if t.IsActive {
			if err := deactivateActiveTaxes(ctx, tx, actorID, t.ID); err != nil {
				return err
			}
		}
		ct, err := tx.Exec(ctx, `
			UPDATE cdt.tax_settings SET ppn_rate=$1,pph22_rate=$2,effective_date=$3,description=$4,is_active=$5,
			 updated_at=NOW(),updated_by=$6 WHERE id=$7`,
			t.PPNRate, t.PPh22Rate, t.EffectiveDate, t.Description, t.IsActive, actorID, t.ID)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "master_tax.updated", EntityType: "tax_setting", EntityID: t.ID,
			Before: taxAuditData(before), After: taxAuditData(t),
		})
	})
}

func (r *Milestone5Repository) SetTaxActive(ctx context.Context, id int64, active bool, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		before, err := getTaxSettingForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if active {
			if err := deactivateActiveTaxes(ctx, tx, actorID, id); err != nil {
				return err
			}
		}
		ct, err := tx.Exec(ctx, `UPDATE cdt.tax_settings SET is_active=$1,updated_at=NOW(),updated_by=$2 WHERE id=$3`, active, actorID, id)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return ErrNotFound
		}
		after := *before
		after.IsActive = active
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "master_tax.status_changed", EntityType: "tax_setting", EntityID: id,
			Before: taxAuditData(before), After: taxAuditData(&after),
		})
	})
}

func (r *Milestone5Repository) DeleteTax(ctx context.Context, id, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		before, err := getTaxSettingForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if before.IsActive {
			return fmt.Errorf("konfigurasi pajak aktif tidak dapat dihapus")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cdt.tax_settings WHERE id=$1`, id); err != nil {
			return fmt.Errorf("delete tax setting: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "master_tax.deleted", EntityType: "tax_setting", EntityID: id,
			Before: taxAuditData(before),
		})
	})
}

func getTaxSettingForUpdate(ctx context.Context, tx pgx.Tx, id int64) (*domain.TaxSetting, error) {
	t := &domain.TaxSetting{}
	err := tx.QueryRow(ctx, `
		SELECT id,ppn_rate,pph22_rate,effective_date,description,is_active,created_at,updated_at
		FROM cdt.tax_settings WHERE id=$1 FOR UPDATE`, id).
		Scan(&t.ID, &t.PPNRate, &t.PPh22Rate, &t.EffectiveDate, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load tax setting: %w", err)
	}
	return t, nil
}

func deactivateActiveTaxes(ctx context.Context, tx pgx.Tx, actorID, exceptID int64) error {
	rows, err := tx.Query(ctx, `
		SELECT id,ppn_rate,pph22_rate,effective_date,description,is_active,created_at,updated_at
		FROM cdt.tax_settings
		WHERE is_active=TRUE AND ($1=0 OR id<>$1)
		ORDER BY id FOR UPDATE`, exceptID)
	if err != nil {
		return fmt.Errorf("load active tax settings: %w", err)
	}
	var active []*domain.TaxSetting
	for rows.Next() {
		t := &domain.TaxSetting{}
		if err := rows.Scan(&t.ID, &t.PPNRate, &t.PPh22Rate, &t.EffectiveDate, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			rows.Close()
			return fmt.Errorf("scan active tax setting: %w", err)
		}
		active = append(active, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate active tax settings: %w", err)
	}
	rows.Close()
	for _, before := range active {
		if _, err := tx.Exec(ctx, `
			UPDATE cdt.tax_settings SET is_active=FALSE,updated_at=NOW(),updated_by=$1 WHERE id=$2`,
			actorID, before.ID); err != nil {
			return fmt.Errorf("deactivate tax setting: %w", err)
		}
		after := *before
		after.IsActive = false
		if err := audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "master_tax.status_changed", EntityType: "tax_setting", EntityID: before.ID,
			Before: taxAuditData(before), After: taxAuditData(&after),
		}); err != nil {
			return err
		}
	}
	return nil
}

func taxAuditData(t *domain.TaxSetting) map[string]any {
	return map[string]any{
		"ppn_rate": t.PPNRate.StringFixed(2), "pph22_rate": t.PPh22Rate.StringFixed(2),
		"effective_date": t.EffectiveDate.Format("2006-01-02"),
		"description":    t.Description, "is_active": t.IsActive,
	}
}

func (r *Milestone5Repository) ListEligibleInvoices(ctx context.Context) ([]domain.InvoiceOption, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id,s.so_number,s.so_date,s.gross_total,c.name
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active' AND s.delivery_status='Delivered'
		  AND NOT EXISTS(SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		  AND NOT EXISTS(
		    SELECT 1 FROM cdt.delivery_notes dn
		    WHERE dn.so_id=s.id AND dn.status='On Delivery'
		  )
		  AND NOT EXISTS(
		    SELECT 1 FROM cdt.sales_order_items i
		    WHERE i.so_id=s.id AND i.delivered_qty<i.qty
		  )
		ORDER BY s.so_date DESC,s.so_number DESC`)
	if err != nil {
		return nil, fmt.Errorf("list eligible invoices: %w", err)
	}
	defer rows.Close()
	var list []domain.InvoiceOption
	for rows.Next() {
		var v domain.InvoiceOption
		if err := rows.Scan(&v.ID, &v.SONumber, &v.Date, &v.Gross, &v.Customer); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *Milestone5Repository) SearchEligibleInvoices(ctx context.Context, query string) ([]domain.LookupOption, error) {
	pattern := lookupPattern(query)
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.so_number || ' — ' || c.name
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active' AND s.delivery_status='Delivered'
		  AND NOT EXISTS (SELECT 1 FROM cdt.sales_invoices inv WHERE inv.so_id=s.id)
		  AND NOT EXISTS (
		    SELECT 1 FROM cdt.delivery_notes dn
		    WHERE dn.so_id=s.id AND dn.status='On Delivery'
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM cdt.sales_order_items i
		    WHERE i.so_id=s.id AND i.delivered_qty<i.qty
		  )
		  AND (s.so_number ILIKE $1 ESCAPE '!' OR c.name ILIKE $1 ESCAPE '!')
		ORDER BY s.so_date DESC, s.so_number DESC
		LIMIT 25`, pattern)
	if err != nil {
		return nil, fmt.Errorf("search eligible invoice SO: %w", err)
	}
	defer rows.Close()
	return scanLookupOptions(rows)
}

func (r *Milestone5Repository) GetEligibleInvoiceItems(ctx context.Context, soID int64) ([]domain.SalesOrderItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.id,i.so_id,i.product_id,p.product_code,p.name,i.qty,i.delivered_qty,i.unit_price,i.subtotal
		FROM cdt.sales_order_items i
		JOIN cdt.products p ON p.id=i.product_id
		WHERE i.so_id=$1
		ORDER BY i.id`, soID)
	if err != nil {
		return nil, fmt.Errorf("get eligible invoice items: %w", err)
	}
	defer rows.Close()
	var items []domain.SalesOrderItem
	for rows.Next() {
		var item domain.SalesOrderItem
		if err := rows.Scan(&item.ID, &item.SOID, &item.ProductID, &item.ProductCode, &item.ProductName,
			&item.Qty, &item.DeliveredQty, &item.UnitPrice, &item.Subtotal); err != nil {
			return nil, fmt.Errorf("scan eligible invoice item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Milestone5Repository) ListInvoices(ctx context.Context) ([]domain.Invoice, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT inv.id,inv.invoice_number,inv.invoice_date,inv.so_id,s.so_number,inv.tax_type,
		       inv.gross_amount,inv.dpp,inv.ppn_rate,inv.ppn_amount,inv.pph22_rate,inv.pph22_amount,
		       inv.net_amount,inv.payment_status,inv.paid_at,COALESCE(inv.notes,''),inv.created_at,
		       c.name,c.customer_code,
		       COALESCE((SELECT string_agg(DISTINCT po.po_number,', ' ORDER BY po.po_number) FROM cdt.purchase_orders po WHERE po.so_id=s.id),''),
		       COALESCE((SELECT string_agg(DISTINCT dn.dn_number,', ' ORDER BY dn.dn_number) FROM cdt.delivery_notes dn WHERE dn.so_id=s.id AND dn.status='Delivered'),'')
		FROM cdt.sales_invoices inv
		JOIN cdt.sales_orders s ON s.id=inv.so_id
		JOIN cdt.customers c ON c.id=s.customer_id
		ORDER BY inv.invoice_date DESC,inv.invoice_number DESC`)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}
	defer rows.Close()
	var list []domain.Invoice
	for rows.Next() {
		var v domain.Invoice
		if err := rows.Scan(&v.ID, &v.InvoiceNumber, &v.InvoiceDate, &v.SOID, &v.SONumber, &v.TaxType,
			&v.GrossAmount, &v.DPP, &v.PPNRate, &v.PPNAmount, &v.PPh22Rate, &v.PPh22Amount, &v.NetAmount, &v.PaymentStatus, &v.PaidAt, &v.Notes, &v.CreatedAt,
			&v.CustomerName, &v.CustomerCode, &v.PONumbers, &v.DNNumbers); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *Milestone5Repository) GetInvoice(ctx context.Context, id int64) (*domain.Invoice, error) {
	inv := &domain.Invoice{}
	err := r.pool.QueryRow(ctx, `
		SELECT inv.id,inv.invoice_number,inv.invoice_date,inv.so_id,s.so_number,inv.tax_type,
		       inv.gross_amount,inv.dpp,inv.ppn_rate,inv.ppn_amount,inv.pph22_rate,inv.pph22_amount,
		       inv.net_amount,inv.payment_status,inv.paid_at,COALESCE(inv.notes,''),inv.created_at,
		       c.name,c.customer_code,
		       COALESCE((SELECT string_agg(DISTINCT po.po_number,', ' ORDER BY po.po_number) FROM cdt.purchase_orders po WHERE po.so_id=s.id),''),
		       COALESCE((SELECT string_agg(DISTINCT dn.dn_number,', ' ORDER BY dn.dn_number) FROM cdt.delivery_notes dn WHERE dn.so_id=s.id AND dn.status='Delivered'),'')
		FROM cdt.sales_invoices inv
		JOIN cdt.sales_orders s ON s.id=inv.so_id
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE inv.id=$1`, id).Scan(
		&inv.ID, &inv.InvoiceNumber, &inv.InvoiceDate, &inv.SOID, &inv.SONumber, &inv.TaxType,
		&inv.GrossAmount, &inv.DPP, &inv.PPNRate, &inv.PPNAmount, &inv.PPh22Rate, &inv.PPh22Amount,
		&inv.NetAmount, &inv.PaymentStatus, &inv.PaidAt, &inv.Notes, &inv.CreatedAt,
		&inv.CustomerName, &inv.CustomerCode, &inv.PONumbers, &inv.DNNumbers)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT i.id,i.so_id,i.product_id,p.product_code,p.name,i.qty,i.delivered_qty,i.unit_price,i.subtotal
		FROM cdt.sales_order_items i JOIN cdt.products p ON p.id=i.product_id
		WHERE i.so_id=$1 ORDER BY i.id`, inv.SOID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var i domain.SalesOrderItem
		if err := rows.Scan(&i.ID, &i.SOID, &i.ProductID, &i.ProductCode, &i.ProductName, &i.Qty, &i.DeliveredQty, &i.UnitPrice, &i.Subtotal); err != nil {
			return nil, err
		}
		inv.Items = append(inv.Items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	c := &domain.Company{}
	err = r.pool.QueryRow(ctx, `
		SELECT id,name,address,phone,email,npwp,director_name,director_title,
		       bank_name,bank_account_no,bank_account_name,legal_notes,logo_path
		FROM cdt.companies ORDER BY id LIMIT 1`).Scan(
		&c.ID, &c.Name, &c.Address, &c.Phone, &c.Email, &c.NPWP, &c.DirectorName, &c.DirectorTitle,
		&c.BankName, &c.BankAccountNo, &c.BankAccountName, &c.LegalNotes, &c.LogoPath)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	if err == nil {
		inv.Company = c
	}
	return inv, nil
}

func (r *Milestone5Repository) CreateInvoice(ctx context.Context, soID int64, date time.Time, taxType, notes string, ppnRate, pph22Rate decimal.Decimal, amounts domain.InvoiceTaxAmounts, actorID int64) (*domain.Invoice, error) {
	if !financial.FitsNumeric6_2(ppnRate) || !financial.FitsNumeric6_2(pph22Rate) ||
		!financial.FitsNumeric18_2(amounts.Gross) || !financial.FitsNumeric18_2(amounts.DPP) ||
		!financial.FitsNumeric18_2(amounts.PPNAmount) || !financial.FitsNumeric18_2(amounts.PPh22Amount) ||
		!financial.FitsNumeric18_2(amounts.NetAmount) {
		return nil, fmt.Errorf("nilai invoice berada di luar presisi database")
	}
	inv := &domain.Invoice{}
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, delivery string
		err := tx.QueryRow(ctx, `SELECT status,delivery_status,gross_total FROM cdt.sales_orders WHERE id=$1 FOR UPDATE`, soID).Scan(&status, &delivery, &inv.GrossAmount)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !inv.GrossAmount.Equal(amounts.Gross) {
			return fmt.Errorf("total item SO berubah sebelum invoice disimpan")
		}
		if status != "Active" {
			return fmt.Errorf("SO tidak aktif")
		}
		if delivery != "Delivered" {
			return fmt.Errorf("SO belum fully Delivered")
		}
		var incomplete bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM cdt.sales_order_items WHERE so_id=$1 AND delivered_qty<qty)`, soID).Scan(&incomplete); err != nil {
			return err
		}
		if incomplete {
			return fmt.Errorf("masih ada item SO yang belum terkirim")
		}
		var onDelivery bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM cdt.delivery_notes WHERE so_id=$1 AND status='On Delivery')`, soID).Scan(&onDelivery); err != nil {
			return err
		}
		if onDelivery {
			return fmt.Errorf("masih ada Delivery Note aktif")
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.sales_invoices WHERE so_id=$1)`, soID).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("invoice untuk SO ini sudah ada")
		}

		number, err := db.NextDocumentNumber(ctx, tx, "INV", db.NowWIB())
		if err != nil {
			return err
		}
		inv.InvoiceNumber = number
		inv.InvoiceDate = date
		inv.SOID = soID
		inv.TaxType = taxType
		inv.DPP = amounts.DPP
		inv.PPNRate = ppnRate
		inv.PPNAmount = amounts.PPNAmount
		inv.PPh22Rate = pph22Rate
		inv.PPh22Amount = amounts.PPh22Amount
		inv.NetAmount = amounts.NetAmount
		inv.PaymentStatus = "Menunggu SP2D"
		inv.Notes = notes
		err = tx.QueryRow(ctx, `
			INSERT INTO cdt.sales_invoices
			  (invoice_number,invoice_date,so_id,tax_type,gross_amount,dpp,ppn_rate,ppn_amount,pph22_rate,pph22_amount,net_amount,payment_status,notes,created_by,updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'Menunggu SP2D',$12,$13,$13)
			RETURNING id,created_at`,
			number, date, soID, taxType, inv.GrossAmount, inv.DPP, ppnRate, inv.PPNAmount, pph22Rate, inv.PPh22Amount, inv.NetAmount, notes, actorID).Scan(&inv.ID, &inv.CreatedAt)
		return err
	})
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func (r *Milestone5Repository) UpdatePaymentStatus(ctx context.Context, id int64, status string, actorID int64, validateTransition StatusTransitionValidator) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var current string
		err := tx.QueryRow(ctx, `
			SELECT payment_status FROM cdt.sales_invoices WHERE id=$1 FOR UPDATE`, id).Scan(&current)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("load invoice payment status: %w", err)
		}
		if err := validateStatusTransition(validateTransition, current, status); err != nil {
			return err
		}
		if current == status {
			return nil
		}
		before := map[string]string{"payment_status": current}
		if status == "Cair Lunas" {
			_, err = tx.Exec(ctx, `
				UPDATE cdt.sales_invoices SET payment_status=$1,paid_at=NOW(),updated_at=NOW(),updated_by=$2 WHERE id=$3`,
				status, actorID, id)
		} else {
			_, err = tx.Exec(ctx, `
				UPDATE cdt.sales_invoices SET payment_status=$1,paid_at=NULL,updated_at=NOW(),updated_by=$2 WHERE id=$3`,
				status, actorID, id)
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "invoice.payment_status_changed", EntityType: "sales_invoice", EntityID: id,
			Before: before,
			After:  map[string]string{"payment_status": status},
		})
	})
}

func (r *Milestone5Repository) GetDashboard(ctx context.Context, filter domain.DashboardFilter) (*domain.DashboardData, error) {
	d := &domain.DashboardData{}
	if err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COALESCE(SUM(gross_total),0) FROM cdt.sales_orders
			 WHERE status='Active' AND ($1::date IS NULL OR so_date >= $1::date) AND ($2::date IS NULL OR so_date <= $2::date)),
			(SELECT COALESCE(SUM(gross_amount),0) FROM cdt.sales_invoices
			 WHERE ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COALESCE(SUM(net_amount),0) FROM cdt.sales_invoices
			 WHERE ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COALESCE(SUM(total_amount),0) FROM cdt.purchase_orders
			 WHERE approval_status NOT IN ('Rejected','Cancelled')
			   AND ($1::date IS NULL OR po_date >= $1::date) AND ($2::date IS NULL OR po_date <= $2::date)),
			(SELECT COALESCE(SUM(total_amount),0) FROM cdt.purchase_orders
			 WHERE approval_status='Approved'
			   AND ($1::date IS NULL OR po_date >= $1::date) AND ($2::date IS NULL OR po_date <= $2::date)),
			(SELECT COALESCE(SUM(gross_amount),0) FROM cdt.sales_invoices
			 WHERE payment_status='Cair Lunas'
			   AND ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COUNT(*) FROM cdt.sales_invoices
			 WHERE payment_status='Cair Lunas'
			   AND ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COALESCE(SUM(gross_amount),0) FROM cdt.sales_invoices
			 WHERE payment_status<>'Cair Lunas'
			   AND ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COUNT(*) FROM cdt.sales_invoices
			 WHERE payment_status<>'Cair Lunas'
			   AND ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COALESCE(SUM(gross_amount),0) FROM cdt.sales_invoices
			 WHERE payment_status='Menunggu SP2D'
			   AND ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COUNT(*) FROM cdt.sales_invoices
			 WHERE payment_status='Menunggu SP2D'
			   AND ($1::date IS NULL OR invoice_date >= $1::date) AND ($2::date IS NULL OR invoice_date <= $2::date)),
			(SELECT COALESCE(SUM(po.total_amount),0)
			 FROM cdt.sales_invoices inv
			 JOIN cdt.purchase_orders po ON po.so_id=inv.so_id AND po.approval_status='Approved'
			 WHERE inv.payment_status='Cair Lunas'
			   AND ($1::date IS NULL OR inv.invoice_date >= $1::date) AND ($2::date IS NULL OR inv.invoice_date <= $2::date)),
			(SELECT COALESCE(SUM(GREATEST(COALESCE(w.good_qty,0)-COALESCE(w.reserved_qty,0),0)*COALESCE(pp.buy_price,0)),0)
			 FROM cdt.products p
			 LEFT JOIN cdt.warehouse_stocks w ON w.product_id=p.id
			 LEFT JOIN cdt.product_prices pp ON pp.product_id=p.id
			 WHERE p.is_active=TRUE)`,
		filter.StartDate, filter.EndDate).Scan(
		&d.ContractAmount, &d.IssuedAmount, &d.NetInvoiceAmount,
		&d.TotalPOAmount, &d.ApprovedPOAmount,
		&d.SettledAmount, &d.SettledCount,
		&d.OutstandingAmount, &d.OutstandingCount,
		&d.PendingAmount, &d.PendingCount,
		&d.SettledPOCost, &d.StockValuation,
	); err != nil {
		return nil, fmt.Errorf("dashboard KPI query: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		WITH months AS (
			SELECT to_char(so_date,'YYYY-MM') AS month_key,
			       COALESCE(SUM(gross_total),0) contract_amount,
			       0::NUMERIC issued_amount,
			       0::NUMERIC settled_amount
			FROM cdt.sales_orders
			WHERE status='Active'
			  AND ($1::date IS NULL OR so_date >= $1::date)
			  AND ($2::date IS NULL OR so_date <= $2::date)
			GROUP BY to_char(so_date,'YYYY-MM')
			UNION ALL
			SELECT to_char(invoice_date,'YYYY-MM'),
			       0::NUMERIC,
			       COALESCE(SUM(gross_amount),0),
			       COALESCE(SUM(CASE WHEN payment_status='Cair Lunas' THEN gross_amount ELSE 0 END),0)
			FROM cdt.sales_invoices
			WHERE ($1::date IS NULL OR invoice_date >= $1::date)
			  AND ($2::date IS NULL OR invoice_date <= $2::date)
			GROUP BY to_char(invoice_date,'YYYY-MM')
		)
		SELECT month_key,
		       SUM(contract_amount),
		       SUM(issued_amount),
		       SUM(settled_amount)
		FROM months
		GROUP BY month_key
		ORDER BY month_key DESC`, filter.StartDate, filter.EndDate)
	if err != nil {
		return nil, fmt.Errorf("dashboard monthly trend query: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m domain.DashboardMonth
		if err := rows.Scan(&m.Month, &m.ContractAmount, &m.IssuedAmount, &m.SettledAmount); err != nil {
			return nil, fmt.Errorf("scan dashboard monthly trend: %w", err)
		}
		d.Monthly = append(d.Monthly, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard monthly trend: %w", err)
	}
	rows.Close()

	rows, err = r.pool.Query(ctx, `
		SELECT payment_status,COUNT(*),COALESCE(SUM(gross_amount),0)
		FROM cdt.sales_invoices
		WHERE ($1::date IS NULL OR invoice_date >= $1::date)
		  AND ($2::date IS NULL OR invoice_date <= $2::date)
		GROUP BY payment_status
		ORDER BY payment_status`, filter.StartDate, filter.EndDate)
	if err != nil {
		return nil, fmt.Errorf("dashboard billing summary query: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var b domain.BillingStatus
		if err := rows.Scan(&b.Status, &b.Count, &b.Amount); err != nil {
			return nil, fmt.Errorf("scan dashboard billing summary: %w", err)
		}
		d.Billing = append(d.Billing, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard billing summary: %w", err)
	}
	rows.Close()

	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(i.subtotal),0)
		FROM cdt.sales_orders s
		JOIN cdt.sales_order_items i ON i.so_id=s.id
		WHERE s.status='Active'
		  AND ($1::date IS NULL OR s.so_date >= $1::date)
		  AND ($2::date IS NULL OR s.so_date <= $2::date)`,
		filter.StartDate, filter.EndDate).Scan(&d.ProductSalesTotal); err != nil {
		return nil, fmt.Errorf("dashboard product sales total: %w", err)
	}

	rows, err = r.pool.Query(ctx, `
		SELECT p.product_code,p.name,SUM(i.qty)::BIGINT,SUM(i.subtotal)
		FROM cdt.sales_orders s
		JOIN cdt.sales_order_items i ON i.so_id=s.id
		JOIN cdt.products p ON p.id=i.product_id
		WHERE s.status='Active'
		  AND ($1::date IS NULL OR s.so_date >= $1::date)
		  AND ($2::date IS NULL OR s.so_date <= $2::date)
		GROUP BY p.id,p.product_code,p.name
		ORDER BY SUM(i.subtotal) DESC,SUM(i.qty) DESC,p.name,p.product_code
		LIMIT 10`, filter.StartDate, filter.EndDate)
	if err != nil {
		return nil, fmt.Errorf("dashboard top products query: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var product domain.DashboardProduct
		if err := rows.Scan(&product.ProductCode, &product.ProductName, &product.Quantity, &product.Revenue); err != nil {
			return nil, fmt.Errorf("scan dashboard top product: %w", err)
		}
		d.TopProducts = append(d.TopProducts, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard top products: %w", err)
	}
	rows.Close()

	rows, err = r.pool.Query(ctx, `
		SELECT c.customer_code,c.name,COUNT(s.id)::BIGINT,SUM(s.gross_total)
		FROM cdt.sales_orders s
		JOIN cdt.customers c ON c.id=s.customer_id
		WHERE s.status='Active'
		  AND ($1::date IS NULL OR s.so_date >= $1::date)
		  AND ($2::date IS NULL OR s.so_date <= $2::date)
		GROUP BY c.id,c.customer_code,c.name
		ORDER BY SUM(s.gross_total) DESC,COUNT(s.id) DESC,c.name,c.customer_code
		LIMIT 10`, filter.StartDate, filter.EndDate)
	if err != nil {
		return nil, fmt.Errorf("dashboard top customers query: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var customer domain.DashboardCustomer
		if err := rows.Scan(&customer.CustomerCode, &customer.CustomerName, &customer.OrderCount, &customer.Revenue); err != nil {
			return nil, fmt.Errorf("scan dashboard top customer: %w", err)
		}
		d.TopCustomers = append(d.TopCustomers, customer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dashboard top customers: %w", err)
	}
	return d, nil
}
