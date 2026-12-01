#!/usr/bin/env bash
# Серверный деплой Берлоги и Vivid из исходников /opt/releases/vivid-<SHA>/src.
# Вызывается из GitHub Actions (.github/workflows/deploy.yml) или вручную:
#   bash /opt/releases/vivid-<SHA>/src/deploy/server-deploy.sh <SHA>
# Что делает: сборка образа -> правка compose -> up -d -> ожидание healthz.
# При неудаче откатывает compose и возвращает предыдущий контейнер.
set -euo pipefail

SHA="${1:?usage: server-deploy.sh <commit-sha>}"
ROOT=/opt
BERLOGA_DIR="$ROOT/vivid-go-production-20261116"
VIVID_DIR="$ROOT/vivid-independent"

update_instance() {
  local dir="$1" repo="$2" port="$3"
  local image="$repo:release-$SHA"
  local compose="$dir/compose.yml"

  cp "$compose" "$compose.pre-$SHA"
  sed -i -E "s|image: $repo:[^[:space:]]+|image: $image|" "$compose"

  echo "== $repo -> $image"
  (cd "$dir" && docker compose -f compose.yml up -d)

  local i
  for i in $(seq 1 24); do
    if curl -fsS -o /dev/null "http://127.0.0.1:$port/healthz"; then
      echo "== $repo healthy on :$port"
      return 0
    fi
    sleep 5
  done

  echo "ERROR: $repo did not become healthy, rolling back compose" >&2
  cp "$compose.pre-$SHA" "$compose"
  (cd "$dir" && docker compose -f compose.yml up -d)
  return 1
}

echo "== building $SHA"
docker build -t "vivid-bot:release-$SHA" -t "berloga-bot:release-$SHA" .

update_instance "$BERLOGA_DIR" berloga-bot 38080
update_instance "$VIVID_DIR" vivid-bot 38081

# Ротация каталогов релизов: оставляем 3 последних.
cd "$ROOT/releases"
ls -1dt vivid-*/ 2>/dev/null | tail -n +4 | xargs -r rm -rf

echo "== deploy $SHA done"
