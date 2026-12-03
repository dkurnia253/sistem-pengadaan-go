package repository

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

type warehouseStockLevels struct {
	good      int
	defective int
	reserved  int
}

func ensureWarehouseStockRows(ctx context.Context, tx pgx.Tx, productIDs []int64) error {
	for _, productID := range sortedUniqueIDs(productIDs) {
		if _, err := tx.Exec(ctx, `
			INSERT INTO cdt.warehouse_stocks (product_id,good_qty,defective_qty,reserved_qty)
			VALUES ($1,0,0,0) ON CONFLICT (product_id) DO NOTHING`, productID); err != nil {
			return fmt.Errorf("ensure warehouse stock row for product %d: %w", productID, err)
		}
	}
	return nil
}

func lockWarehouseStocks(ctx context.Context, tx pgx.Tx, productIDs []int64) (map[int64]warehouseStockLevels, error) {
	ids := sortedUniqueIDs(productIDs)
	stocks := make(map[int64]warehouseStockLevels, len(ids))
	if len(ids) == 0 {
		return stocks, nil
	}

	rows, err := tx.Query(ctx, `
		SELECT product_id,good_qty,defective_qty,reserved_qty
		FROM cdt.warehouse_stocks
		WHERE product_id=ANY($1)
		ORDER BY product_id
		FOR UPDATE`, ids)
	if err != nil {
		return nil, fmt.Errorf("lock warehouse stock rows: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var productID int64
		var levels warehouseStockLevels
		if err := rows.Scan(&productID, &levels.good, &levels.defective, &levels.reserved); err != nil {
			return nil, fmt.Errorf("scan locked warehouse stock: %w", err)
		}
		stocks[productID] = levels
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read locked warehouse stocks: %w", err)
	}
	for _, productID := range ids {
		if _, ok := stocks[productID]; !ok {
			return nil, fmt.Errorf("stok gudang tidak ditemukan untuk produk ID %d", productID)
		}
	}
	return stocks, nil
}

func sortedUniqueIDs(values []int64) []int64 {
	ids := append([]int64(nil), values...)
	slices.Sort(ids)
	return slices.Compact(ids)
}

func validateAvailableStock(productID int64, stock warehouseStockLevels, needed int) error {
	available := stock.good - stock.reserved
	if available >= needed {
		return nil
	}
	if available < 0 {
		available = 0
	}
	return fmt.Errorf("stok tersedia tidak cukup untuk produk ID %d: tersedia %d, dibutuhkan %d", productID, available, needed)
}

func validateReceiveNoteCancellationStock(productID int64, stock warehouseStockLevels, goodQty, defectiveQty int) error {
	available := stock.good - stock.reserved
	if available < 0 {
		available = 0
	}
	if available >= goodQty && stock.defective >= defectiveQty {
		return nil
	}
	return fmt.Errorf(
		"stok tidak cukup untuk membatalkan RN produk ID %d: baik tersedia %d (dibutuhkan %d), rusak tersedia %d (dibutuhkan %d)",
		productID, available, goodQty, stock.defective, defectiveQty,
	)
}
