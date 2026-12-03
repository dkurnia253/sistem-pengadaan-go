package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

// MasterRepository handles parameterized SQL for all master-data tables.
type MasterRepository struct {
	pool *pgxpool.Pool
}

// NewMasterRepository creates a MasterRepository.
func NewMasterRepository(pool *pgxpool.Pool) *MasterRepository {
	return &MasterRepository{pool: pool}
}

// ─── Master Perusahaan ───────────────────────────────────────────────────────

func (r *MasterRepository) GetCompany(ctx context.Context) (*domain.Company, error) {
	const q = `
		SELECT id, name, address, phone, email, npwp,
		       director_name, director_title,
		       bank_name, bank_account_no, bank_account_name,
		       legal_notes, logo_path, created_at, updated_at
		FROM cdt.companies
		ORDER BY id ASC LIMIT 1
	`
	c := &domain.Company{}
	err := r.pool.QueryRow(ctx, q).Scan(
		&c.ID, &c.Name, &c.Address, &c.Phone, &c.Email, &c.NPWP,
		&c.DirectorName, &c.DirectorTitle,
		&c.BankName, &c.BankAccountNo, &c.BankAccountName,
		&c.LegalNotes, &c.LogoPath, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // no company row yet
	}
	if err != nil {
		return nil, fmt.Errorf("get company: %w", err)
	}
	return c, nil
}

func (r *MasterRepository) UpsertCompany(ctx context.Context, c *domain.Company, actorID int64) error {
	if c.ID == 0 {
		// insert new
		const ins = `
			INSERT INTO cdt.companies
			  (name, address, phone, email, npwp,
			   director_name, director_title,
			   bank_name, bank_account_no, bank_account_name,
			   legal_notes, logo_path, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$13)
			RETURNING id
		`
		return r.pool.QueryRow(ctx, ins,
			c.Name, c.Address, c.Phone, c.Email, c.NPWP,
			c.DirectorName, c.DirectorTitle,
			c.BankName, c.BankAccountNo, c.BankAccountName,
			c.LegalNotes, c.LogoPath, actorID,
		).Scan(&c.ID)
	}
	const upd = `
		UPDATE cdt.companies SET
		  name=$1, address=$2, phone=$3, email=$4, npwp=$5,
		  director_name=$6, director_title=$7,
		  bank_name=$8, bank_account_no=$9, bank_account_name=$10,
		  legal_notes=$11, logo_path=$12, updated_at=NOW(), updated_by=$13
		WHERE id=$14
	`
	ct, err := r.pool.Exec(ctx, upd,
		c.Name, c.Address, c.Phone, c.Email, c.NPWP,
		c.DirectorName, c.DirectorTitle,
		c.BankName, c.BankAccountNo, c.BankAccountName,
		c.LegalNotes, c.LogoPath, actorID, c.ID,
	)
	if err != nil {
		return fmt.Errorf("update company: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ─── Master Vendor ───────────────────────────────────────────────────────────

func (r *MasterRepository) CreateVendor(ctx context.Context, v *domain.Vendor, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		code, err := db.NextMasterCode(ctx, tx, "VND", db.NowWIB().Year())
		if err != nil {
			return err
		}
		v.VendorCode = code
		const q = `
			INSERT INTO cdt.vendors
			  (vendor_code, name, address, pic, phone, mobile, email, notes, is_active, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10)
			RETURNING id, created_at, updated_at
		`
		return tx.QueryRow(ctx, q,
			v.VendorCode, v.Name, v.Address, v.PIC, v.Phone, v.Mobile, v.Email, v.Notes, v.IsActive, actorID,
		).Scan(&v.ID, &v.CreatedAt, &v.UpdatedAt)
	})
}

func (r *MasterRepository) UpdateVendor(ctx context.Context, v *domain.Vendor, actorID int64) error {
	const q = `
		UPDATE cdt.vendors SET
		  name=$1, address=$2, pic=$3, phone=$4, mobile=$5, email=$6, notes=$7,
		  updated_at=NOW(), updated_by=$8
		WHERE id=$9
	`
	ct, err := r.pool.Exec(ctx, q, v.Name, v.Address, v.PIC, v.Phone, v.Mobile, v.Email, v.Notes, actorID, v.ID)
	if err != nil {
		return fmt.Errorf("update vendor: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) ToggleVendorActive(ctx context.Context, id int64, active bool, actorID int64) error {
	ct, err := r.pool.Exec(ctx,
		`UPDATE cdt.vendors SET is_active=$1, updated_at=NOW(), updated_by=$2 WHERE id=$3`,
		active, actorID, id,
	)
	if err != nil {
		return fmt.Errorf("toggle vendor: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) DeleteVendor(ctx context.Context, id int64) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM cdt.vendors WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete vendor: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) GetVendorByID(ctx context.Context, id int64) (*domain.Vendor, error) {
	const q = `
		SELECT id, vendor_code, name, address, pic, phone, mobile, email, notes, is_active, created_at, updated_at
		FROM cdt.vendors WHERE id=$1
	`
	v := &domain.Vendor{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&v.ID, &v.VendorCode, &v.Name, &v.Address, &v.PIC,
		&v.Phone, &v.Mobile, &v.Email, &v.Notes, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return v, err
}

func (r *MasterRepository) ListVendors(ctx context.Context) ([]domain.Vendor, error) {
	const q = `
		SELECT id, vendor_code, name, address, pic, phone, mobile, email, notes, is_active, created_at, updated_at
		FROM cdt.vendors ORDER BY vendor_code ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list vendors: %w", err)
	}
	defer rows.Close()
	var list []domain.Vendor
	for rows.Next() {
		var v domain.Vendor
		if err := rows.Scan(
			&v.ID, &v.VendorCode, &v.Name, &v.Address, &v.PIC,
			&v.Phone, &v.Mobile, &v.Email, &v.Notes, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

// ─── Master Customer ─────────────────────────────────────────────────────────

func (r *MasterRepository) CreateCustomer(ctx context.Context, c *domain.Customer, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		code, err := db.NextMasterCode(ctx, tx, "CUS", db.NowWIB().Year())
		if err != nil {
			return err
		}
		c.CustomerCode = code
		const q = `
			INSERT INTO cdt.customers
			  (customer_code, name, address, pic, phone, mobile, email, notes, is_active, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10)
			RETURNING id, created_at, updated_at
		`
		return tx.QueryRow(ctx, q,
			c.CustomerCode, c.Name, c.Address, c.PIC, c.Phone, c.Mobile, c.Email, c.Notes, c.IsActive, actorID,
		).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	})
}

func (r *MasterRepository) UpdateCustomer(ctx context.Context, c *domain.Customer, actorID int64) error {
	const q = `
		UPDATE cdt.customers SET
		  name=$1, address=$2, pic=$3, phone=$4, mobile=$5, email=$6, notes=$7,
		  updated_at=NOW(), updated_by=$8
		WHERE id=$9
	`
	ct, err := r.pool.Exec(ctx, q, c.Name, c.Address, c.PIC, c.Phone, c.Mobile, c.Email, c.Notes, actorID, c.ID)
	if err != nil {
		return fmt.Errorf("update customer: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) ToggleCustomerActive(ctx context.Context, id int64, active bool, actorID int64) error {
	ct, err := r.pool.Exec(ctx,
		`UPDATE cdt.customers SET is_active=$1, updated_at=NOW(), updated_by=$2 WHERE id=$3`,
		active, actorID, id,
	)
	if err != nil {
		return fmt.Errorf("toggle customer: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) DeleteCustomer(ctx context.Context, id int64) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM cdt.customers WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete customer: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) GetCustomerByID(ctx context.Context, id int64) (*domain.Customer, error) {
	const q = `
		SELECT id, customer_code, name, address, pic, phone, mobile, email, notes, is_active, created_at, updated_at
		FROM cdt.customers WHERE id=$1
	`
	c := &domain.Customer{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&c.ID, &c.CustomerCode, &c.Name, &c.Address, &c.PIC,
		&c.Phone, &c.Mobile, &c.Email, &c.Notes, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (r *MasterRepository) ListCustomers(ctx context.Context) ([]domain.Customer, error) {
	const q = `
		SELECT id, customer_code, name, address, pic, phone, mobile, email, notes, is_active, created_at, updated_at
		FROM cdt.customers ORDER BY customer_code ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list customers: %w", err)
	}
	defer rows.Close()
	var list []domain.Customer
	for rows.Next() {
		var c domain.Customer
		if err := rows.Scan(
			&c.ID, &c.CustomerCode, &c.Name, &c.Address, &c.PIC,
			&c.Phone, &c.Mobile, &c.Email, &c.Notes, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// ─── Master Produk ───────────────────────────────────────────────────────────

func (r *MasterRepository) CreateProduct(ctx context.Context, p *domain.Product, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		code, err := db.NextMasterCode(ctx, tx, "PRD", db.NowWIB().Year())
		if err != nil {
			return err
		}
		p.ProductCode = code
		const q = `
			INSERT INTO cdt.products
			  (product_code, name, vendor_id, category, unit, is_active, created_by, updated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$7)
			RETURNING id, created_at, updated_at
		`
		return tx.QueryRow(ctx, q,
			p.ProductCode, p.Name, p.VendorID, p.Category, p.Unit, p.IsActive, actorID,
		).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	})
}

func (r *MasterRepository) UpdateProduct(ctx context.Context, p *domain.Product, actorID int64) error {
	const q = `
		UPDATE cdt.products SET
		  name=$1, vendor_id=$2, category=$3, unit=$4,
		  updated_at=NOW(), updated_by=$5
		WHERE id=$6
	`
	ct, err := r.pool.Exec(ctx, q, p.Name, p.VendorID, p.Category, p.Unit, actorID, p.ID)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) ToggleProductActive(ctx context.Context, id int64, active bool, actorID int64) error {
	ct, err := r.pool.Exec(ctx,
		`UPDATE cdt.products SET is_active=$1, updated_at=NOW(), updated_by=$2 WHERE id=$3`,
		active, actorID, id,
	)
	if err != nil {
		return fmt.Errorf("toggle product: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) DeleteProduct(ctx context.Context, id int64) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM cdt.products WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MasterRepository) GetProductByID(ctx context.Context, id int64) (*domain.Product, error) {
	const q = `
		SELECT p.id, p.product_code, p.name, p.vendor_id, v.vendor_code, v.name,
		       p.category, p.unit, p.is_active, p.created_at, p.updated_at
		FROM cdt.products p
		JOIN cdt.vendors v ON v.id = p.vendor_id
		WHERE p.id=$1
	`
	p := &domain.Product{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&p.ID, &p.ProductCode, &p.Name, &p.VendorID, &p.VendorCode, &p.VendorName,
		&p.Category, &p.Unit, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *MasterRepository) ListProducts(ctx context.Context) ([]domain.Product, error) {
	const q = `
		SELECT p.id, p.product_code, p.name, p.vendor_id, v.vendor_code, v.name,
		       p.category, p.unit, p.is_active, p.created_at, p.updated_at
		FROM cdt.products p
		JOIN cdt.vendors v ON v.id = p.vendor_id
		ORDER BY p.product_code ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()
	var list []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(
			&p.ID, &p.ProductCode, &p.Name, &p.VendorID, &p.VendorCode, &p.VendorName,
			&p.Category, &p.Unit, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// ─── Master Harga ─────────────────────────────────────────────────────────────

func (r *MasterRepository) UpsertProductPrice(ctx context.Context, pp *domain.ProductPrice, actorID int64) error {
	const q = `
		INSERT INTO cdt.product_prices (product_id, buy_price, margin_percent, sell_price, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $5)
		ON CONFLICT (product_id) DO UPDATE SET
		  buy_price=$2, margin_percent=$3, sell_price=$4,
		  updated_at=NOW(), updated_by=$5
		RETURNING id, created_at, updated_at
	`
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var lockedProductID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.products WHERE id=$1 FOR UPDATE`, pp.ProductID).Scan(&lockedProductID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("lock product before price update: %w", err)
		}
		var before map[string]string
		var buyPrice, marginPercent, sellPrice string
		err := tx.QueryRow(ctx, `
			SELECT buy_price::text,margin_percent::text,sell_price::text
			FROM cdt.product_prices WHERE product_id=$1 FOR UPDATE`, pp.ProductID).
			Scan(&buyPrice, &marginPercent, &sellPrice)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("load previous product price: %w", err)
		}
		created := errors.Is(err, pgx.ErrNoRows)
		if !created {
			before = map[string]string{
				"buy_price": buyPrice, "margin_percent": marginPercent, "sell_price": sellPrice,
			}
		}
		if err := tx.QueryRow(ctx, q,
			pp.ProductID, pp.BuyPrice, pp.MarginPercent, pp.SellPrice, actorID,
		).Scan(&pp.ID, &pp.CreatedAt, &pp.UpdatedAt); err != nil {
			return err
		}
		action := "master_price.updated"
		var beforeData any = before
		if created {
			action = "master_price.created"
			beforeData = nil
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: action, EntityType: "product_price", EntityID: pp.ProductID,
			Before: beforeData,
			After: map[string]string{
				"buy_price":      pp.BuyPrice.StringFixed(2),
				"margin_percent": pp.MarginPercent.StringFixed(2),
				"sell_price":     pp.SellPrice.StringFixed(2),
			},
		})
	})
}

func (r *MasterRepository) GetProductPriceByProductID(ctx context.Context, productID int64) (*domain.ProductPrice, error) {
	const q = `
		SELECT pp.id, pp.product_id, p.product_code, p.name, v.vendor_code, v.name,
		       pp.buy_price, pp.margin_percent, pp.sell_price, pp.created_at, pp.updated_at
		FROM cdt.product_prices pp
		JOIN cdt.products p ON p.id = pp.product_id
		JOIN cdt.vendors v ON v.id = p.vendor_id
		WHERE pp.product_id=$1
	`
	pp := &domain.ProductPrice{}
	err := r.pool.QueryRow(ctx, q, productID).Scan(
		&pp.ID, &pp.ProductID, &pp.ProductCode, &pp.ProductName, &pp.VendorCode, &pp.VendorName,
		&pp.BuyPrice, &pp.MarginPercent, &pp.SellPrice, &pp.CreatedAt, &pp.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return pp, err
}

func (r *MasterRepository) ListProductPrices(ctx context.Context) ([]domain.ProductPrice, error) {
	const q = `
		SELECT pp.id, pp.product_id, p.product_code, p.name, v.vendor_code, v.name,
		       pp.buy_price, pp.margin_percent, pp.sell_price, pp.created_at, pp.updated_at
		FROM cdt.product_prices pp
		JOIN cdt.products p ON p.id = pp.product_id
		JOIN cdt.vendors v ON v.id = p.vendor_id
		ORDER BY p.product_code ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list product prices: %w", err)
	}
	defer rows.Close()
	var list []domain.ProductPrice
	for rows.Next() {
		var pp domain.ProductPrice
		if err := rows.Scan(
			&pp.ID, &pp.ProductID, &pp.ProductCode, &pp.ProductName, &pp.VendorCode, &pp.VendorName,
			&pp.BuyPrice, &pp.MarginPercent, &pp.SellPrice, &pp.CreatedAt, &pp.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, pp)
	}
	return list, rows.Err()
}

// DeleteProductPrice removes a price entry by product_id.
func (r *MasterRepository) DeleteProductPrice(ctx context.Context, productID, actorID int64) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var lockedProductID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM cdt.products WHERE id=$1 FOR UPDATE`, productID).Scan(&lockedProductID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("lock product before price delete: %w", err)
		}
		var before map[string]string
		var buyPrice, marginPercent, sellPrice string
		err := tx.QueryRow(ctx, `
			SELECT buy_price::text,margin_percent::text,sell_price::text
			FROM cdt.product_prices WHERE product_id=$1 FOR UPDATE`, productID).
			Scan(&buyPrice, &marginPercent, &sellPrice)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("load product price before delete: %w", err)
		}
		before = map[string]string{"buy_price": buyPrice, "margin_percent": marginPercent, "sell_price": sellPrice}
		if _, err := tx.Exec(ctx, `DELETE FROM cdt.product_prices WHERE product_id=$1`, productID); err != nil {
			return fmt.Errorf("delete product price: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			UserID: actorID, Action: "master_price.deleted", EntityType: "product_price", EntityID: productID,
			Before: before,
		})
	})
}
