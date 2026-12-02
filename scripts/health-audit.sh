#!/usr/bin/env bash
# Prove the local OpsGrid stack is healthy for a human: anon HTTP + cookie
# policy + real dana OIDC login + /v1/me + one tenant read.
# Usage:
#   ./scripts/health-audit.sh           # full gate (default)
#   ./scripts/health-audit.sh --quick   # used by stack-up after boot
set -euo pipefail

MODE=full
if [[ "${1:-}" == "--quick" ]]; then
  MODE=quick
fi

BASE="${OPSGRID_BASE_URL:-http://localhost:8080}"
READYZ="${OPSGRID_READYZ_URL:-http://localhost:9090/readyz}"
ORG_ID="${OPSGRID_DEMO_ORG_ID:-01939a00-0001-7000-8000-000000000001}"
DEMO_USER="${OPSGRID_DEMO_USER:-dana}"
DEMO_PASS="${OPSGRID_DEMO_PASSWORD:-opsgrid-dev-password}"
TMPD="$(mktemp -d)"
JAR="$TMPD/cookies"
trap 'rm -rf "$TMPD"' EXIT

fail=0
pass() { printf '  \033[32m✓\033[0m %s\n' "$1"; }
bad()  { printf '  \033[31m✗\033[0m %s\n' "$1"; fail=$((fail + 1)); }

echo "OpsGrid health-audit (${MODE}) against ${BASE}"

echo "Anon HTTP"
code=$(curl -sS -o "$TMPD/spa.html" -w '%{http_code}' --max-time 10 "${BASE}/" || echo 000)
if [[ "$code" == "200" ]] && grep -q 'id="root"' "$TMPD/spa.html"; then
  pass "SPA / → 200"
else
  bad "SPA / → ${code}"
fi

code=$(curl -sS -o "$TMPD/meta.json" -w '%{http_code}' --max-time 10 "${BASE}/v1/meta" || echo 000)
if [[ "$code" == "200" ]] && grep -q opsgrid "$TMPD/meta.json"; then
  pass "/v1/meta → 200"
else
  bad "/v1/meta → ${code}"
fi

code=$(curl -sS -o "$TMPD/me-anon.json" -w '%{http_code}' --max-time 10 "${BASE}/v1/me" || echo 000)
if [[ "$code" == "401" ]] && grep -q AUTHENTICATION_REQUIRED "$TMPD/me-anon.json"; then
  pass "/v1/me anonymous → 401"
else
  bad "/v1/me anonymous → ${code}"
fi

code=$(curl -sS -o "$TMPD/ready.json" -w '%{http_code}' --max-time 10 "${READYZ}" || echo 000)
if [[ "$code" == "200" ]] && grep -q '"status":"ok"' "$TMPD/ready.json"; then
  pass "readyz → 200"
else
  bad "readyz → ${code}"
fi

echo "Cookie policy (http local)"
hdrs=$(curl -sS -D - -o /dev/null --max-time 10 "${BASE}/auth/login" | tr -d '\r' || true)
if echo "$hdrs" | grep -qi 'Set-Cookie: opsgrid_oidc='; then
  pass "login sets opsgrid_oidc"
else
  bad "login must set opsgrid_oidc (not __Host-oidc) on http"
fi
if echo "$hdrs" | grep -i 'Set-Cookie: opsgrid_oidc=' | grep -qi 'Secure'; then
  bad "opsgrid_oidc must not be Secure on http origin"
else
  pass "opsgrid_oidc is not Secure"
fi
if echo "$hdrs" | grep -qi 'Set-Cookie: __Host-oidc='; then
  bad "login still sets __Host-oidc"
else
  pass "no __Host-oidc cookie"
fi

echo "Callback HTML error UX"
cb=$(curl -sS -D - -o /dev/null --max-time 10 \
  -H 'Accept: text/html,application/xhtml+xml' \
  "${BASE}/auth/callback?code=x&state=y" | tr -d '\r' || true)
cb_code=$(printf '%s\n' "$cb" | awk 'NR==1{print $2}')
cb_loc=$(printf '%s\n' "$cb" | awk -F': ' 'tolower($1)=="location"{print $2; exit}')
if [[ "$cb_code" == "302" && ( "$cb_loc" == "/?authError=1" || "$cb_loc" == "${BASE}/?authError=1" ) ]]; then
  pass "HTML callback error → /?authError=1"
else
  bad "HTML callback error got ${cb_code} loc=${cb_loc}"
fi

echo "OIDC login (${DEMO_USER})"
LOC=$(curl -sS -c "$JAR" -b "$JAR" -D - -o /dev/null --max-time 15 \
  "${BASE}/auth/login?returnTo=/" | tr -d '\r' | awk -F': ' 'tolower($1)=="location"{print $2}')
if [[ -z "$LOC" ]]; then
  bad "auth/login missing Keycloak Location"
else
  FORM=$(curl -sS -c "$JAR" -b "$JAR" --max-time 20 "$LOC" || true)
  ACTION=$(printf '%s' "$FORM" | sed -n 's/.*action="\([^"]*\)".*/\1/p' | head -1 | sed 's/\&amp;/\&/g')
  if [[ -z "$ACTION" ]]; then
    bad "Keycloak login form action missing"
  else
    CBLOC=$(curl -sS -c "$JAR" -b "$JAR" -D - -o /dev/null --max-time 20 \
      -X POST -H 'Content-Type: application/x-www-form-urlencoded' \
      --data-urlencode "username=${DEMO_USER}" \
      --data-urlencode "password=${DEMO_PASS}" \
      --data-urlencode 'credentialId=' \
      "$ACTION" | tr -d '\r' | awk -F': ' 'tolower($1)=="location"{print $2; exit}')
    if [[ "$CBLOC" != *"/auth/callback"* ]]; then
      bad "Keycloak did not redirect to callback"
    else
      AFTER=$(curl -sS -c "$JAR" -b "$JAR" -D - -o /dev/null --max-time 15 \
        -H 'Accept: text/html,application/xhtml+xml' "$CBLOC" | tr -d '\r')
      acode=$(printf '%s\n' "$AFTER" | awk 'NR==1{print $2}')
      aloc=$(printf '%s\n' "$AFTER" | awk -F': ' 'tolower($1)=="location"{print $2; exit}')
      if echo "$AFTER" | grep -qiE 'Set-Cookie: opsgrid_session=[^;]+'; then
        pass "callback sets opsgrid_session"
      else
        bad "callback missing opsgrid_session"
      fi
      if [[ "$acode" == "302" && ( "$aloc" == "/" || "$aloc" == "${BASE}/" ) ]]; then
        pass "callback 302 → /"
      else
        bad "callback redirect ${acode} loc=${aloc}"
      fi
    fi
  fi
fi

ME=$(curl -sS -b "$JAR" --max-time 10 "${BASE}/v1/me" || true)
if echo "$ME" | grep -q 'Dana Reyes' && echo "$ME" | grep -q 'cascade-facilities'; then
  pass "/v1/me → Dana + Cascade"
else
  bad "/v1/me unexpected body"
fi

if [[ "$MODE" == "full" ]]; then
  echo "Tenant read"
  code=$(curl -sS -o "$TMPD/customers.json" -w '%{http_code}' -b "$JAR" --max-time 15 \
    "${BASE}/v1/organizations/${ORG_ID}/customers" || echo 000)
  if [[ "$code" == "200" ]]; then
    pass "GET .../customers → 200"
  else
    bad "GET .../customers → ${code}"
  fi
fi

echo
if [[ "$fail" -eq 0 ]]; then
  printf 'health-audit: \033[32mOK\033[0m\n'
  exit 0
fi
printf 'health-audit: \033[31m%d failure(s)\033[0m\n' "$fail"
exit 1
