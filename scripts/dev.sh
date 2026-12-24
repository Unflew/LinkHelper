#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

for command in docker pnpm go node curl; do
  if ! command -v "$command" >/dev/null 2>&1; then
    printf 'Не найдена необходимая команда: %s\n' "$command" >&2
    exit 1
  fi
done

# Compose and the API use the same local database settings.
if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi
if [[ -f backend/api/.env ]]; then
  set -a
  # shellcheck disable=SC1091
  source backend/api/.env
  set +a
fi
export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-local_dev}"
export POSTGRES_PORT="${POSTGRES_PORT:-5432}"
export HTTP_ADDR="${HTTP_ADDR:-127.0.0.1:8080}"
if [[ -z "${DATABASE_URL:-}" ]]; then
  export DATABASE_URL="$(node -e 'const u = new URL("postgres://link_helper@127.0.0.1/link_helper?sslmode=disable"); u.password = process.env.POSTGRES_PASSWORD; u.port = process.env.POSTGRES_PORT; process.stdout.write(u.href)')"
fi
export API_URL="${API_URL:-http://$HTTP_ADDR}"

if [[ ! -x web/node_modules/.bin/next ]]; then
  echo 'Устанавливаю зависимости фронтенда…'
  pnpm install --frozen-lockfile
fi

echo 'Запускаю PostgreSQL…'
docker compose up -d --wait postgres

tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/link-helper-dev.XXXXXX")"
api_pid=''
web_pid=''
cleanup() {
  trap - EXIT INT TERM
  [[ -z "$web_pid" ]] || kill "$web_pid" 2>/dev/null || true
  [[ -z "$api_pid" ]] || kill "$api_pid" 2>/dev/null || true
  [[ -z "$web_pid" ]] || wait "$web_pid" 2>/dev/null || true
  [[ -z "$api_pid" ]] || wait "$api_pid" 2>/dev/null || true
  rm -rf -- "$tmp_dir"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

echo 'Собираю и запускаю API…'
go build -o "$tmp_dir/api" ./backend/api/cmd/api
"$tmp_dir/api" &
api_pid=$!
for ((attempt=0; attempt<60; attempt++)); do
  if ! kill -0 "$api_pid" 2>/dev/null; then
    echo 'API завершился с ошибкой. Проверьте настройки базы и порт.' >&2
    exit 1
  fi
  if curl --silent --fail --max-time 1 "$API_URL/readyz" >/dev/null; then
    break
  fi
  if (( attempt == 59 )); then
    echo 'API не стал доступен вовремя. Проверьте API_URL и настройки базы.' >&2
    exit 1
  fi
  sleep 1
done

echo 'Запускаю фронтенд…'
web/node_modules/.bin/next dev web -H 127.0.0.1 -p 3000 &
web_pid=$!
printf '\nОткройте http://localhost:3000/login (регистрация: http://localhost:3000/register)\n'
printf 'Для остановки API и фронтенда нажмите Ctrl+C. PostgreSQL останется запущен.\n\n'

# Stop the other process if either service exits unexpectedly.
set +e
wait -n "$api_pid" "$web_pid"
status=$?
set -e
if (( status != 0 )); then
  echo 'Один из сервисов завершился с ошибкой.' >&2
fi
exit "$status"
