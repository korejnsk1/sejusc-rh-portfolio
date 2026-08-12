#!/usr/bin/env bash
# Gera os segredos necessários para o .env (JWT_SECRET, FIELD_ENCRYPTION_KEY,
# BLIND_INDEX_KEY) e imprime prontos para colar no arquivo.
#
# Uso:
#   bash scripts/gen-secrets.sh
set -euo pipefail

echo "JWT_SECRET=$(openssl rand -hex 32)"
echo "FIELD_ENCRYPTION_KEY=$(openssl rand -base64 32)"
echo "BLIND_INDEX_KEY=$(openssl rand -base64 32)"
