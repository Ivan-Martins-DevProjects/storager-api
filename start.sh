#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")"

if [ ! -f .env ]; then
  echo "Arquivo .env não encontrado em $(pwd)." >&2
  echo "Copie .env.example para .env e ajuste as variáveis." >&2
  exit 1
fi

DEPLOY_NETWORK="${DEPLOY_NETWORK:-storager-net}"

if ! docker network inspect "$DEPLOY_NETWORK" >/dev/null 2>&1; then
  docker network create "$DEPLOY_NETWORK" >/dev/null 2>&1 || true
fi

echo "==> Subindo backend na network $DEPLOY_NETWORK"
docker compose up -d --build --remove-orphans
docker compose ps

echo "==> Limpando imagens sem referência"
docker image prune -f >/dev/null
