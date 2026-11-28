#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: bash scripts/smoke-ecosystem.sh /path/to/registry.json" >&2
  exit 2
fi

cli_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
workspace=$(mktemp -d)
collector=keel-smoke-otelcol-$$
cleanup() {
  if [[ -n ${app_pid:-} ]]; then kill "$app_pid" 2>/dev/null || true; fi
  docker rm -f "$collector" >/dev/null 2>&1 || true
  rm -rf -- "$workspace"
}
trap cleanup EXIT
export GOWORK=off
export KEEL_TELEMETRY=off
export XDG_CACHE_HOME="$workspace/xdg-cache"
export XDG_CONFIG_HOME="$workspace/xdg-config"

python3 - "$1" > "$workspace/aliases" <<'PY'
import json
import re
import sys

with open(sys.argv[1], encoding="utf-8") as registry:
    aliases = [addon["alias"] for addon in json.load(registry)["addons"]]
if (not aliases or len(aliases) != len(set(aliases))
        or any(not re.fullmatch(r"[a-z0-9]+(?:-[a-z0-9]+)*", alias) for alias in aliases)):
    sys.exit("Registry must contain unique, non-empty addon aliases")
print(*aliases, sep="\n")
PY

(cd "$cli_dir" && go build -o "$workspace/keel" .)
cli="$workspace/keel"
"$cli" --version

run_project() {
  local name=$1 module_flag=$2 addon
  shift 2
  cd "$workspace" || return
  "$cli" new "$name" --yes || return
  cd "$name" || return
  for file in cmd/main.go go.mod keel.toml application.properties .air.toml; do
    if [[ ! -f $file ]]; then
      echo "Missing scaffold file: $file" >&2
      return 1
    fi
  done
  for addon in "$@"; do
    "$cli" add "$addon" --yes || return
    if ! addon_recorded "$addon"; then
      echo "Addon not recorded in keel.toml: $addon" >&2
      return 1
    fi
  done
  if [[ $name == dr-platform ]] && ! addon_recorded jwt; then
    echo "OAuth did not install its JWT dependency" >&2
    return 1
  fi
  if [[ -n $module_flag ]]; then
    "$cli" generate module items "$module_flag" || return
  fi
  "$cli" doctor || return
  go build ./... || return
  go vet ./... || return
  go test ./...
}

failed=()
run_case() {
  local name=$1
  if (run_project "$@") > "$workspace/$name.log" 2>&1; then
    echo "PASS $name"
  else
    failed+=("$name")
    echo "FAIL $name" >&2
    cat "$workspace/$name.log" >&2
  fi
}

has_addon() { grep -Fxq "$1" "$workspace/aliases"; }
addon_recorded() { grep -Eq "^id[[:space:]]*=[[:space:]]*\"$1\"[[:space:]]*$" keel.toml; }

covered=' '
if has_addon gorm && has_addon jwt; then
  run_case dr-tasks --gorm gorm jwt
  covered+='gorm jwt '
fi
if has_addon mongo && has_addon jwt; then
  run_case dr-blog --mongo mongo jwt
  covered+='mongo jwt '
fi
if has_addon oauth && has_addon jwt && has_addon gorm; then
  run_case dr-platform --gorm oauth gorm
  covered+='oauth '
fi
if has_addon gorm && has_addon devpanel; then
  run_case dr-obs '' gorm devpanel
  covered+='gorm devpanel '
fi
while IFS= read -r addon; do
  if [[ $covered != *" $addon "* ]]; then
    run_case "dr-$addon" '' "$addon"
  fi
done < "$workspace/aliases"

# Every component the generator knows, in one project. Each variant used to be
# tested alone, which missed code that only breaks next to another component
# ("declared and not used", entities from another template).
run_generators() {
  local spec
  cd "$workspace" || return
  "$cli" new dr-generators --yes || return
  cd dr-generators || return
  "$cli" add gorm --yes || return
  "$cli" add mongo --yes || return
  for spec in "module users" "module orders --gorm" "module posts --mongo" \
    "module jobs --transactional" "module pay --transactional --gorm" \
    "controller users/profile" "service users/billing" \
    "repository orders/ledger --gorm" "repository posts/feed --mongo" \
    "guard admin" "middleware trace" "checker disk" "hook startup" \
    "event created" "scheduler cleanup"; do
    # shellcheck disable=SC2086
    "$cli" generate $spec || { echo "keel generate $spec failed" >&2; return 1; }
  done
  go mod tidy || return
  local unformatted
  unformatted=$(gofmt -l .)
  if [[ -n $unformatted ]]; then
    echo "Generated code is not gofmt-clean:" >&2
    echo "$unformatted" >&2
    return 1
  fi
  "$cli" doctor || return
  CGO_ENABLED=0 go build ./... || return
  go vet ./... || return
  go test ./...
}

free_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'; }

expect_status() {
  local want=$1 method=$2 path=$3 body=${4:-} got
  if [[ -n $body ]]; then
    got=$(curl -s -o "$workspace/last-body" -w '%{http_code}' -X "$method" -H 'Content-Type: application/json' -d "$body" "$base_url$path")
  else
    got=$(curl -s -o "$workspace/last-body" -w '%{http_code}' -X "$method" "$base_url$path")
  fi
  if [[ $got != "$want" ]]; then
    echo "$method $path: got $got, want $want" >&2
    cat "$workspace/last-body" >&2
    return 1
  fi
}

# A generated CRUD app running for real: built without cgo (the default in
# distroless images), schema applied, every verb exercised. When Docker is
# available, an OTel Collector receives its telemetry and the result is
# checked: spans, database spans nested under requests, HTTP metrics.
run_runtime() {
  local port otlp_port out id
  # Runs in a subshell: the top-level trap does not see app_pid.
  trap 'if [[ -n ${app_pid:-} ]]; then kill "$app_pid" 2>/dev/null; fi; docker rm -f "$collector" >/dev/null 2>&1 || true' EXIT
  cd "$workspace" || return
  "$cli" new dr-runtime --yes || return
  cd dr-runtime || return
  "$cli" add gorm --yes || return
  "$cli" add devpanel --yes || return
  "$cli" add otel --yes || return
  "$cli" generate module items --gorm || return
  # keel add registers each addon with DevPanel on its own.
  local reg
  for reg in "db.RegisterWithPanel(panel)" "otelProvider.RegisterWithPanel(panel)"; do
    grep -qF "$reg" cmd/main.go || { echo "keel add did not write $reg" >&2; cat cmd/main.go >&2; return 1; }
  done
  CGO_ENABLED=0 go build -o app ./cmd || return
  python3 -c 'import sqlite3, sys; c = sqlite3.connect("app.db"); c.executescript(open(sys.argv[1]).read()); c.commit()' db/schema/items.sql || return

  out="$workspace/otel-out"
  local with_otel=false
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    with_otel=true
    otlp_port=$(free_port)
    mkdir -p "$out" && chmod 777 "$out"
    cat > "$workspace/collector.yaml" <<'YAML'
receivers:
  otlp:
    protocols:
      http: { endpoint: 0.0.0.0:4318 }
processors:
  batch: { timeout: 1s }
exporters:
  file/traces: { path: /out/traces.jsonl }
  file/metrics: { path: /out/metrics.jsonl }
service:
  pipelines:
    traces: { receivers: [otlp], processors: [batch], exporters: [file/traces] }
    metrics: { receivers: [otlp], processors: [batch], exporters: [file/metrics] }
YAML
    docker run -d --name "$collector" -p "127.0.0.1:$otlp_port:4318" \
      -v "$workspace/collector.yaml:/etc/otelcol-contrib/config.yaml:ro" -v "$out:/out" \
      otel/opentelemetry-collector-contrib:latest >/dev/null || return
    for _ in $(seq 1 30); do
      curl -s -o /dev/null "http://127.0.0.1:$otlp_port/v1/traces" -X POST -H 'Content-Type: application/json' -d '{}' && break
      sleep 1
    done
  else
    echo "SKIP telemetry checks: Docker is not available"
  fi

  port=$(free_port)
  base_url="http://127.0.0.1:$port"
  PORT=$port OTEL_ENABLED=$with_otel OTEL_SERVICE_NAME=dr-runtime \
    OTEL_EXPORTER_OTLP_ENDPOINT="http://127.0.0.1:${otlp_port:-4318}" \
    OTEL_METRIC_EXPORT_INTERVAL=1000 ./app > app.log 2>&1 &
  app_pid=$!
  for _ in $(seq 1 30); do curl -s -o /dev/null "$base_url/health" && break; sleep 0.5; done

  expect_status 200 GET /health || return
  expect_status 201 POST /items '{"name":"first"}' || return
  expect_status 201 POST /items '{"name":"second"}' || return
  expect_status 200 GET /items || return
  id=$(python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$workspace/last-body") || return
  expect_status 200 GET "/items/$id" || return
  expect_status 200 PUT "/items/$id" '{"name":"renamed"}' || return
  expect_status 200 PATCH "/items/$id" '{"name":"patched"}' || return
  expect_status 204 DELETE "/items/$id" || return
  expect_status 404 GET "/items/$id" || return
  expect_status 422 POST /items '{}' || return
  expect_status 404 GET /no/such/route || return
  # Both registered addons appear in the running DevPanel.
  expect_status 200 GET /keel/panel/addons || return
  for reg in /keel/panel/addons/otel /keel/panel/addons/gorm; do
    grep -qF "href=\"$reg\"" "$workspace/last-body" || { echo "DevPanel does not list $reg" >&2; return 1; }
  done

  sleep 2 # let one metric export interval pass
  kill -TERM "$app_pid"
  local status=0
  wait "$app_pid" || status=$?
  app_pid=
  if (( status != 0 )); then
    echo "app exited with $status on SIGTERM" >&2
    cat app.log >&2
    return 1
  fi

  if [[ $with_otel == true ]]; then
    sleep 3 # collector batch timeout
    python3 "$cli_dir/scripts/smoke-check-telemetry.py" "$out/traces.jsonl" "$out/metrics.jsonl"
  fi
}

run_check() {
  local name=$1 fn=$2
  if ("$fn") > "$workspace/$name.log" 2>&1; then
    echo "PASS $name"
    grep -h '^SKIP\|^telemetry:' "$workspace/$name.log" || true
  else
    failed+=("$name")
    echo "FAIL $name" >&2
    cat "$workspace/$name.log" >&2
  fi
}

if has_addon gorm && has_addon mongo; then
  run_check dr-generators run_generators
fi
if has_addon gorm && has_addon devpanel && has_addon otel; then
  run_check dr-runtime run_runtime
fi

if (( ${#failed[@]} )); then
  printf 'Failing projects: %s\n' "${failed[*]}" >&2
  exit 1
fi
