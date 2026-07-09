#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

mkdir -p "${ROOT_DIR}/api/gen/go"

protoc \
  -I "${ROOT_DIR}/api/proto" \
  --go_out="${ROOT_DIR}/api/gen/go" \
  --go_opt=paths=source_relative \
  --go-grpc_out="${ROOT_DIR}/api/gen/go" \
  --go-grpc_opt=paths=source_relative \
  "${ROOT_DIR}/api/proto/rbac/v1/rbac.proto"
