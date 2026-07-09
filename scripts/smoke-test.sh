#!/usr/bin/env bash
set -euo pipefail

RBAC_HTTP_URL="${RBAC_HTTP_URL:-http://localhost:8080}"
RBAC_GRPC_ADDRESS="${RBAC_GRPC_ADDRESS:-localhost:9090}"
BILLING_URL="${BILLING_URL:-http://localhost:8081}"
SERVICE_NAME="${RBAC_SERVICE_NAME:-billing-service}"
SERVICE_KEY="${RBAC_SERVICE_KEY:-rbac_sk_demo_billing_service_key}"
CURL_TIMEOUT_SECONDS="${CURL_TIMEOUT_SECONDS:-15}"
CURL_CONNECT_TIMEOUT_SECONDS="${CURL_CONNECT_TIMEOUT_SECONDS:-3}"

curl_base() {
  curl -sS \
    --connect-timeout "$CURL_CONNECT_TIMEOUT_SECONDS" \
    --max-time "$CURL_TIMEOUT_SECONDS" \
    "$@"
}

require_tool() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required tool: $1" >&2
    exit 1
  fi
}

log() {
  printf '\n==> %s\n' "$1"
}

pass() {
  printf 'ok: %s\n' "$1"
}

http_json() {
  local method="$1"
  local url="$2"
  local body="$3"
  shift 3

  curl_base -X "$method" "$url" \
    -H 'Content-Type: application/json' \
    "$@" \
    -d "$body"
}

expect_http_status() {
  local expected_status="$1"
  local method="$2"
  local url="$3"
  shift 3

  local body_file
  body_file="$(mktemp)"
  local status
  status="$(curl_base -o "$body_file" -w '%{http_code}' -X "$method" "$url" "$@")"
  if [[ "$status" != "$expected_status" ]]; then
    echo "expected HTTP $expected_status from $url, got $status" >&2
    cat "$body_file" >&2
    rm -f "$body_file"
    exit 1
  fi

  cat "$body_file"
  rm -f "$body_file"
}

expect_success() {
  local method="$1"
  local url="$2"
  local jq_filter="$3"
  shift 3

  local body_file
  body_file="$(mktemp)"
  local status
  status="$(curl_base -o "$body_file" -w '%{http_code}' -X "$method" "$url" "$@")"
  if [[ "$status" -lt 200 || "$status" -ge 300 ]]; then
    echo "expected 2xx from $url, got $status" >&2
    cat "$body_file" >&2
    rm -f "$body_file"
    exit 1
  fi
  if ! jq -e "$jq_filter" "$body_file" >/dev/null; then
    echo "unexpected response from $url" >&2
    cat "$body_file" >&2
    rm -f "$body_file"
    exit 1
  fi

  rm -f "$body_file"
}

login() {
  local email="$1"
  local password="$2"

  http_json POST "$RBAC_HTTP_URL/api/v1/auth/login" \
    "{\"email\":\"$email\",\"password\":\"$password\"}" |
    jq -er '.data.session'
}

require_tool curl
require_tool jq
require_tool grpcurl

log "Login admin"
ADMIN_SESSION="$(login admin@example.com Admin@123456!)"
pass "admin login"

log "Call protected users endpoint"
expect_success GET "$RBAC_HTTP_URL/api/v1/users" '.success == true' \
  -H "Authorization: $ADMIN_SESSION"
pass "protected users endpoint"

log "Call REST authorize"
http_json POST "$RBAC_HTTP_URL/api/v1/authorize" \
  '{"identity_provider":"local","subject":"demo-finance-sub","service":"billing","resource":"invoices","action":"approve"}' \
  -H "X-Service-Name: $SERVICE_NAME" \
  -H "X-Service-Key: $SERVICE_KEY" |
  jq -e '.success == true and .data.allowed == true' >/dev/null
pass "REST authorize"

log "Call gRPC authorize"
grpcurl -plaintext \
  -H "x-service-name: $SERVICE_NAME" \
  -H "x-service-key: $SERVICE_KEY" \
  -d '{
    "identity_provider": "local",
    "subject": "demo-finance-sub",
    "service": "billing",
    "resource": "invoices",
    "action": "approve"
  }' \
  "$RBAC_GRPC_ADDRESS" rbac.v1.RBACService/Authorize |
  jq -e '.allowed == true' >/dev/null
pass "gRPC authorize"

log "Login finance"
FINANCE_SESSION="$(login finance@example.com Finance@123456!)"
pass "finance login"

log "Introspect finance session"
curl_base -X POST "$RBAC_HTTP_URL/api/v1/auth/introspect" \
  -H "X-Service-Name: $SERVICE_NAME" \
  -H "X-Service-Key: $SERVICE_KEY" \
  -H "X-User-Session: $FINANCE_SESSION" |
  jq -e '.success == true and .data.email == "finance@example.com"' >/dev/null
pass "finance session introspection"

log "Billing finance read"
expect_success GET "$BILLING_URL/api/v1/invoices" '.success == true' \
  -H "Authorization: $FINANCE_SESSION"
pass "finance can read invoices"

log "Billing without auth should be forbidden"
expect_http_status 401 GET "$BILLING_URL/api/v1/invoices" |
  jq -e '.success == false and .error.code == "AUTH_REQUIRED"' >/dev/null
pass "billing no auth denied"

log "Billing fake header mode"
expect_success GET "$BILLING_URL/api/v1/invoices" '.success == true' \
  -H "X-Identity-Provider: local" \
  -H "X-User-Subject: demo-finance-sub"
pass "explicit fake header mode works"

log "Billing fake header missing subject should fail"
expect_http_status 401 GET "$BILLING_URL/api/v1/invoices" \
  -H "X-Identity-Provider: local" |
  jq -e '.success == false and .error.code == "AUTH_REQUIRED"' >/dev/null
pass "fake header missing subject denied"

log "Billing finance approve"
expect_success POST "$BILLING_URL/api/v1/invoices/inv_001/approve" '.success == true' \
  -H "Authorization: $FINANCE_SESSION"
pass "finance can approve invoice"

log "Billing finance delete should be forbidden"
expect_http_status 403 DELETE "$BILLING_URL/api/v1/invoices/inv_001" \
  -H "Authorization: $FINANCE_SESSION" |
  jq -e '.success == false and .error.code == "PERMISSION_DENIED"' >/dev/null
pass "finance delete denied"

log "Refresh finance session"
FINANCE_SESSION="$(curl_base -X POST "$RBAC_HTTP_URL/api/v1/auth/refresh" \
  -H "Authorization: $FINANCE_SESSION" |
  jq -er '.data.session')"
pass "finance refresh"

log "Billing finance read with refreshed session"
expect_success GET "$BILLING_URL/api/v1/invoices" '.success == true' \
  -H "Authorization: $FINANCE_SESSION"
pass "finance refreshed session works"

log "Login viewer"
VIEWER_SESSION="$(login viewer@example.com Viewer@123456!)"
pass "viewer login"

log "Refresh viewer session"
VIEWER_SESSION="$(curl_base -X POST "$RBAC_HTTP_URL/api/v1/auth/refresh" \
  -H "Authorization: $VIEWER_SESSION" |
  jq -er '.data.session')"
pass "viewer refresh"

log "Billing viewer read"
expect_success GET "$BILLING_URL/api/v1/invoices" '.success == true' \
  -H "Authorization: $VIEWER_SESSION"
pass "viewer can read invoices"

log "Billing viewer approve should be forbidden"
expect_http_status 403 POST "$BILLING_URL/api/v1/invoices/inv_001/approve" \
  -H "Authorization: $VIEWER_SESSION" |
  jq -e '.success == false and .error.code == "PERMISSION_DENIED"' >/dev/null
pass "viewer approve denied"

printf '\nSmoke test passed.\n'
