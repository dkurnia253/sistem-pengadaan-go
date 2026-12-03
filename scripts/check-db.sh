#!/usr/bin/env bash
set -Eeuo pipefail

fail() {
  printf 'Koneksi database gagal.\n' >&2
  exit 1
}

read_env() {
  local name="$1"
  local file="$2"
  local line key value

  while IFS= read -r line || [[ -n "$line" ]]; do
    line="${line#"${line%%[![:space:]]*}"}"
    [[ -z "$line" || "$line" == \#* || "$line" != *=* ]] && continue

    key="${line%%=*}"
    key="${key#"${key%%[![:space:]]*}"}"
    key="${key%"${key##*[![:space:]]}"}"
    [[ "$key" == "$name" ]] || continue

    value="${line#*=}"
    value="${value#"${value%%[![:space:]]*}"}"
    value="${value%"${value##*[![:space:]]}"}"
    if [[ ${#value} -ge 2 ]] &&
      { [[ "${value:0:1}" == "'" && "${value: -1}" == "'" ]] ||
        [[ "${value:0:1}" == '"' && "${value: -1}" == '"' ]]; }; then
      value="${value:1:${#value}-2}"
    fi

    if [[ -n "$value" ]]; then
      printf '%s' "$value"
      return
    fi
  done < "$file"
}

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
repo_root="$(cd -- "$script_dir/.." && pwd -P)"
env_file="$repo_root/.env"

database_url="${DATABASE_URL:-}"
if [[ -f "$env_file" ]]; then
  [[ -n "$database_url" ]] || database_url="$(read_env DATABASE_URL "$env_file")"
fi

[[ -n "$database_url" ]] || fail
command -v psql >/dev/null 2>&1 || fail

unset PGPASSWORD PGSERVICE

if psql \
  --no-psqlrc \
  --no-password \
  --quiet \
  --dbname="$database_url" \
  --command='SELECT 1' >/dev/null 2>&1; then
  printf 'Koneksi database berhasil.\n'
else
  fail
fi
