#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

die() {
  printf 'backup: %s\n' "$1" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

: "${BACKUP_PGHOST:?set BACKUP_PGHOST}"
: "${BACKUP_PGDATABASE:?set BACKUP_PGDATABASE}"
: "${BACKUP_PGUSER:?set BACKUP_PGUSER}"
: "${BACKUP_PGPASSFILE:?set BACKUP_PGPASSFILE}"
: "${BACKUP_DIR:?set BACKUP_DIR to separate backup storage}"

unset PGPASSWORD PGSERVICE
backup_port="${BACKUP_PGPORT:-5432}"
backup_dir="$BACKUP_DIR"
retention_days="${BACKUP_RETENTION_DAYS:-30}"
[[ "$retention_days" =~ ^[1-9][0-9]*$ ]] || die "BACKUP_RETENTION_DAYS must be a positive integer"
[[ -f "$BACKUP_PGPASSFILE" && -r "$BACKUP_PGPASSFILE" ]] ||
  die "BACKUP_PGPASSFILE must point to a readable password file"

require_command pg_dump
require_command pg_restore
require_command find
require_command grep
require_command realpath

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
repo_root="$(cd -- "$script_dir/.." && pwd -P)"
mkdir -p -- "$backup_dir"
backup_dir="$(realpath "$backup_dir")"
[[ "$backup_dir" != "/" ]] || die "BACKUP_DIR cannot be the filesystem root"
case "$backup_dir/" in
  "$repo_root/"*) die "BACKUP_DIR must be outside the repository" ;;
esac

timestamp="$(date -u '+%Y%m%dT%H%M%SZ')"
backup_file="$backup_dir/cdt-$timestamp.dump"
[[ ! -e "$backup_file" ]] || die "backup file already exists"
temporary_file="$(mktemp "$backup_dir/.cdt-backup.XXXXXX")"
trap 'rm -f -- "$temporary_file"' EXIT

PGHOST="$BACKUP_PGHOST" \
PGPORT="$backup_port" \
PGDATABASE="$BACKUP_PGDATABASE" \
PGUSER="$BACKUP_PGUSER" \
PGPASSFILE="$BACKUP_PGPASSFILE" \
PGSSLMODE="${BACKUP_PGSSLMODE:-require}" \
pg_dump --schema=cdt --format=custom --no-owner --no-acl --file="$temporary_file"

[[ -s "$temporary_file" ]] || die "pg_dump produced an empty archive"
pg_restore --list "$temporary_file" | grep -E 'SCHEMA - cdt([[:space:]]|$)' >/dev/null ||
  die "archive does not contain schema cdt"
mv -- "$temporary_file" "$backup_file"
trap - EXIT

find "$backup_dir" -maxdepth 1 -type f -name 'cdt-*.dump' -mtime "+$retention_days" -print0 |
  while IFS= read -r -d '' expired_file; do
    rm -f -- "$expired_file"
  done

printf 'Backup created: %s\n' "$backup_file"
