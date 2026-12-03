#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

die() {
  printf 'restore: %s\n' "$1" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

[[ $# -eq 1 ]] || die "usage: restore.sh /path/to/cdt-YYYYMMDDTHHMMSSZ.dump"
backup_file="$1"
[[ -f "$backup_file" && -r "$backup_file" ]] || die "backup file must exist and be readable"

: "${RESTORE_TARGET_ENV:?set RESTORE_TARGET_ENV=test}"
[[ "$RESTORE_TARGET_ENV" == "test" ]] || die "RESTORE_TARGET_ENV must be exactly 'test'"
: "${RESTORE_PGHOST:?set RESTORE_PGHOST to the isolated test database host}"
: "${RESTORE_PGDATABASE:?set RESTORE_PGDATABASE to the isolated test database name}"
: "${RESTORE_PGUSER:?set RESTORE_PGUSER}"
: "${RESTORE_PGPASSFILE:?set RESTORE_PGPASSFILE}"
: "${RESTORE_TARGET_CONFIRM:?confirm the test target explicitly}"

unset PGPASSWORD PGSERVICE
expected_confirmation="RESTORE ${RESTORE_PGDATABASE} AT ${RESTORE_PGHOST}"
[[ "$RESTORE_TARGET_CONFIRM" == "$expected_confirmation" ]] ||
  die "RESTORE_TARGET_CONFIRM must match the test database and host"
[[ -f "$RESTORE_PGPASSFILE" && -r "$RESTORE_PGPASSFILE" ]] ||
  die "RESTORE_PGPASSFILE must point to a readable password file"

restore_port="${RESTORE_PGPORT:-5432}"
require_command pg_restore
require_command psql
require_command grep

pg_restore --list "$backup_file" | grep -E 'SCHEMA - cdt([[:space:]]|$)' >/dev/null ||
  die "archive is invalid or does not contain schema cdt"

printf 'Restoring schema cdt into the explicitly confirmed test target.\n'
PGHOST="$RESTORE_PGHOST" \
PGPORT="$restore_port" \
PGDATABASE="$RESTORE_PGDATABASE" \
PGUSER="$RESTORE_PGUSER" \
PGPASSFILE="$RESTORE_PGPASSFILE" \
PGSSLMODE="${RESTORE_PGSSLMODE:-require}" \
pg_restore \
  --exit-on-error \
  --single-transaction \
  --clean \
  --if-exists \
  --schema=cdt \
  --no-owner \
  --no-acl \
  --dbname="$RESTORE_PGDATABASE" \
  "$backup_file"

printf '\nRestore verification checklist — compare with the source backup or expected test data.\n'
PGHOST="$RESTORE_PGHOST" \
PGPORT="$restore_port" \
PGDATABASE="$RESTORE_PGDATABASE" \
PGUSER="$RESTORE_PGUSER" \
PGPASSFILE="$RESTORE_PGPASSFILE" \
PGSSLMODE="${RESTORE_PGSSLMODE:-require}" \
psql --no-psqlrc --set=ON_ERROR_STOP=1 <<'SQL'
\echo 'Row counts'
SELECT table_name, row_count
FROM (
  SELECT 'companies' AS table_name, count(*)::bigint AS row_count FROM cdt.companies
  UNION ALL SELECT 'roles', count(*) FROM cdt.roles
  UNION ALL SELECT 'users', count(*) FROM cdt.users
  UNION ALL SELECT 'vendors', count(*) FROM cdt.vendors
  UNION ALL SELECT 'customers', count(*) FROM cdt.customers
  UNION ALL SELECT 'products', count(*) FROM cdt.products
  UNION ALL SELECT 'product_prices', count(*) FROM cdt.product_prices
  UNION ALL SELECT 'warehouse_stocks', count(*) FROM cdt.warehouse_stocks
  UNION ALL SELECT 'stock_movements', count(*) FROM cdt.stock_movements
  UNION ALL SELECT 'sales_orders', count(*) FROM cdt.sales_orders
  UNION ALL SELECT 'sales_order_items', count(*) FROM cdt.sales_order_items
  UNION ALL SELECT 'purchase_orders', count(*) FROM cdt.purchase_orders
  UNION ALL SELECT 'purchase_order_items', count(*) FROM cdt.purchase_order_items
  UNION ALL SELECT 'receive_notes', count(*) FROM cdt.receive_notes
  UNION ALL SELECT 'receive_note_items', count(*) FROM cdt.receive_note_items
  UNION ALL SELECT 'delivery_notes', count(*) FROM cdt.delivery_notes
  UNION ALL SELECT 'delivery_note_items', count(*) FROM cdt.delivery_note_items
  UNION ALL SELECT 'sales_invoices', count(*) FROM cdt.sales_invoices
  UNION ALL SELECT 'tax_settings', count(*) FROM cdt.tax_settings
  UNION ALL SELECT 'doc_counter', count(*) FROM cdt.doc_counter
) AS counts
ORDER BY table_name;

\echo 'Latest document and master numbers'
SELECT doc_type, last_number
FROM (
  SELECT 'SO' AS doc_type, max(so_number) AS last_number FROM cdt.sales_orders
  UNION ALL SELECT 'INV', (
    SELECT invoice_number
    FROM cdt.sales_invoices
    WHERE invoice_number ~ '^INV[0-9]{8}[0-9]+$'
    ORDER BY substring(invoice_number FROM 4 FOR 8) DESC,
      substring(invoice_number FROM 12)::integer DESC
    LIMIT 1
  )
  UNION ALL SELECT 'PO', max(po_number) FROM cdt.purchase_orders
  UNION ALL SELECT 'RN', max(rn_number) FROM cdt.receive_notes
  UNION ALL SELECT 'DN', max(dn_number) FROM cdt.delivery_notes
  UNION ALL SELECT 'PRD', max(product_code) FROM cdt.products
  UNION ALL SELECT 'CUS', max(customer_code) FROM cdt.customers
  UNION ALL SELECT 'VND', max(vendor_code) FROM cdt.vendors
) AS latest
ORDER BY doc_type;

\echo 'Document counters by type and period'
SELECT doc_type, period_key, last_value
FROM cdt.doc_counter
ORDER BY doc_type, period_key DESC;
SQL
