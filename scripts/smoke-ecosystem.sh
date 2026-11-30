#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: bash scripts/smoke-ecosystem.sh /path/to/registry.json" >&2
  exit 2
fi

cli_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
workspace=$(mktemp -d)
collector=keel-smoke-otelcol-$$
mongo_ctr=keel-smoke-mongo-$$
redis_ctr=keel-smoke-redis-$$
cleanup() {
  if [[ -n ${app_pid:-} ]]; then kill "$app_pid" 2>/dev/null || true; fi
  docker rm -f "$collector" "$mongo_ctr" "$redis_ctr" >/dev/null 2>&1 || true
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
# SMOKE_ONLY=dr-services runs just that check (local debugging).
selected() { [[ -z ${SMOKE_ONLY:-} || " $SMOKE_ONLY " == *" $1 "* ]]; }

run_case() {
  local name=$1
  selected "$name" || return 0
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
  local with_cron=false
  if has_addon cron; then
    "$cli" add cron --yes || return
    with_cron=true
  fi
  for spec in "module users" "module orders --gorm" "module posts --mongo" \
    "module jobs --transactional" "module pay --transactional --gorm" \
    "controller users/profile" "service users/billing" \
    "repository orders/ledger --gorm" "repository posts/feed --mongo" \
    "guard admin" "middleware trace" "checker disk" "hook startup" \
    "event created" "scheduler cleanup"; do
    # shellcheck disable=SC2086
    "$cli" generate $spec || { echo "keel generate $spec failed" >&2; return 1; }
  done
  if [[ $with_cron == true ]]; then
    grep -qF "scheduler.RegisterCleanupJobs(cronScheduler, appLogger)" cmd/main.go &&
      ! grep -q "NewInMemoryScheduler" cmd/main.go ||
      { echo "keel generate scheduler did not register the job with cronScheduler" >&2; cat cmd/main.go >&2; return 1; }
  fi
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

# Starts the OTel Collector with file exporters into $1; sets otlp_port.
start_collector() {
  local out=$1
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
    curl -s -o /dev/null "http://127.0.0.1:$otlp_port/v1/traces" -X POST -H 'Content-Type: application/json' -d '{}' && return 0
    sleep 1
  done
  echo "OTel Collector did not start" >&2
  return 1
}

docker_ready() { command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; }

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
  if docker_ready; then
    with_otel=true
    start_collector "$out" || return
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
    python3 "$cli_dir/scripts/smoke-check-telemetry.py" "$out/traces.jsonl" "$out/metrics.jsonl" \
      --resource items --db-system sqlite
  fi
}

# jwt_claims TOKEN prints the payload of a JWT as JSON.
jwt_claims() {
  python3 -c 'import base64, sys; p = sys.argv[1].split(".")[1]; print(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)).decode())' "$1"
}

# expect_json FILTER checks the last response body with a Python expression
# over `b` (the parsed JSON).
expect_json() {
  python3 -c 'import json, sys; b = json.load(open(sys.argv[1])); sys.exit(0 if eval(sys.argv[2]) else 1)' "$workspace/last-body" "$1" || {
    echo "body does not match $1:" >&2
    cat "$workspace/last-body" >&2
    return 1
  }
}

# The data and auth addons against real services: MongoDB, Redis with a
# password, and a fake GitLab (scripts/testdata/fakeidp) for the OAuth flow
# with PKCE. The scaffold wires redis and jwt without using them, so a probe
# module (scripts/testdata/probe) calls the cache and a JWT-guarded route.
run_services() {
  local port idp_port mongo_port redis_port otlp_port out id token redis_pw=smoke-redis-pw-$$
  trap 'for p in ${app_pid:-} ${idp_pid:-}; do kill "$p" 2>/dev/null; done; docker rm -f "$collector" "$mongo_ctr" "$redis_ctr" >/dev/null 2>&1 || true' EXIT
  if ! docker_ready; then
    echo "SKIP dr-services: Docker is not available"
    return 0
  fi
  cd "$workspace" || return
  "$cli" new dr-services --yes || return
  cd dr-services || return
  local addon
  for addon in mongo redis oauth devpanel otel; do
    "$cli" add "$addon" --yes || return
  done
  "$cli" generate module posts --mongo || return
  local reg
  for reg in mongoClient redisClient jwtProvider oauthManager otelProvider; do
    grep -qF "$reg.RegisterWithPanel(panel)" cmd/main.go || { echo "keel add did not register $reg with DevPanel" >&2; cat cmd/main.go >&2; return 1; }
  done

  local module
  module=$(awk '/^module /{print $2}' go.mod)
  mkdir -p internal/modules/probe
  cp "$cli_dir/scripts/testdata/probe/probe.go" internal/modules/probe/ || return
  python3 - "$module" <<'PY' || return
import sys
path = "cmd/main.go"
src = open(path).read()
src = src.replace("import (\n", f'import (\n\t"{sys.argv[1]}/internal/modules/probe"\n', 1)
anchor = "// Register your modules here:\n"
assert anchor in src, "main.go has no module anchor"
src = src.replace(anchor, anchor + "\tapp.Use(probe.NewModule(redisClient, jwtProvider))\n", 1)
open(path, "w").write(src)
PY
  gofmt -w cmd/main.go || return
  "$cli" doctor || return
  CGO_ENABLED=0 go build -o app ./cmd || return
  go vet ./... || return
  go test ./... || return
  (cd "$cli_dir" && CGO_ENABLED=0 go build -o "$workspace/fakeidp" ./scripts/testdata/fakeidp) || return

  mongo_port=$(free_port)
  redis_port=$(free_port)
  docker run -d --name "$mongo_ctr" -p "127.0.0.1:$mongo_port:27017" mongo:8 >/dev/null || return
  docker run -d --name "$redis_ctr" -p "127.0.0.1:$redis_port:6379" redis:7-alpine redis-server --requirepass "$redis_pw" >/dev/null || return
  out="$workspace/services-otel-out"
  start_collector "$out" || return
  idp_port=$(free_port)
  "$workspace/fakeidp" "127.0.0.1:$idp_port" > fakeidp.log 2>&1 &
  idp_pid=$!
  for _ in $(seq 1 60); do
    docker exec "$mongo_ctr" mongosh --quiet --eval 'db.runCommand({ping: 1}).ok' >/dev/null 2>&1 &&
      docker exec "$redis_ctr" redis-cli -a "$redis_pw" --no-auth-warning ping >/dev/null 2>&1 && break
    sleep 1
  done

  port=$(free_port)
  base_url="http://127.0.0.1:$port"
  PORT=$port MONGO_URI="mongodb://127.0.0.1:$mongo_port" MONGO_DATABASE=smoke \
    REDIS_URL="redis://:$redis_pw@127.0.0.1:$redis_port/0" \
    JWT_SECRET=smoke-jwt-secret-0123456789abcdef \
    OAUTH_GITLAB_CLIENT_ID=smoke OAUTH_GITLAB_CLIENT_SECRET=smoke-secret \
    OAUTH_GITLAB_BASE_URL="http://127.0.0.1:$idp_port" OAUTH_REDIRECT_BASE_URL="$base_url" \
    OTEL_ENABLED=true OTEL_EXPORTER_OTLP_ENDPOINT="http://127.0.0.1:$otlp_port" \
    OTEL_METRIC_EXPORT_INTERVAL=1000 ./app > app.log 2>&1 &
  app_pid=$!
  for _ in $(seq 1 30); do curl -s -o /dev/null "$base_url/health" && break; sleep 0.5; done

  echo "== health"
  expect_status 200 GET /health || return
  expect_json 'b["checks"]["mongodb"] == "UP" and b["checks"]["redis"] == "UP"' || return
  if grep -qF "$redis_pw" app.log; then echo "the Redis password is in the log" >&2; return 1; fi

  echo "== mongo CRUD"
  expect_status 201 POST /posts '{"name":"first"}' || return
  expect_json 'len(b["id"]) == 36 and b["created_at"] > 0' || return
  expect_status 201 POST /posts '{"name":"second"}' || return
  expect_status 200 GET /posts || return
  expect_json 'b["total"] == 2 and len(b["data"]) == 2' || return
  id=$(python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$workspace/last-body") || return
  expect_status 200 GET "/posts/$id" || return
  expect_status 200 PUT "/posts/$id" '{"name":"renamed"}' || return
  expect_status 200 PATCH "/posts/$id" '{"name":"patched"}' || return
  expect_json 'b["name"] == "patched"' || return
  expect_status 204 DELETE "/posts/$id" || return
  expect_status 404 GET "/posts/$id" || return
  expect_status 422 POST /posts '{}' || return
  expect_status 404 GET /no/such/route || return

  echo "== redis cache"
  expect_status 204 PUT /probe/cache/greeting 'hello' || return
  expect_status 200 GET /probe/cache/greeting || return
  expect_json 'b["value"] == "hello"' || return
  [[ $(docker exec "$redis_ctr" redis-cli -a "$redis_pw" --no-auth-warning TTL greeting) -gt 0 ]] || { echo "cache key has no TTL" >&2; return 1; }
  expect_status 204 DELETE /probe/cache/greeting || return
  expect_status 404 GET /probe/cache/greeting || return

  echo "== oauth: GitLab with PKCE"
  curl -s -X POST "http://127.0.0.1:$idp_port/next-user" -d '{"id":501,"name":"Ana","email":"ana@example.org","confirmed":true}' || return
  local jar="$workspace/jar" final
  final=$(curl -s -L -c "$jar" -b "$jar" -o "$workspace/last-body" -w '%{http_code} %{url_effective}' "$base_url/auth/gitlab") || return
  [[ $final == "200 $base_url/auth/gitlab/callback?"* ]] || { echo "oauth flow ended at $final" >&2; cat "$workspace/last-body" >&2; return 1; }
  token=$(python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["token"])' "$workspace/last-body") || return
  jwt_claims "$token" > "$workspace/last-body" || return
  expect_json 'b["sub"] == "gitlab:501" and b["iss"] == "dr-services" and b["data"]["email"] == "ana@example.org" and b["data"]["email_verified"] is True' || return
  local got
  got=$(curl -s -o "$workspace/last-body" -w '%{http_code}' -H "Authorization: Bearer $token" "$base_url/probe/me")
  [[ $got == 200 ]] || { echo "GET /probe/me with the OAuth token: $got" >&2; cat "$workspace/last-body" >&2; return 1; }
  expect_status 401 GET /probe/me || return
  # The state must match the browser's flow cookie.
  local location state
  location=$(curl -s -o /dev/null -D - -c "$workspace/jar2" "$base_url/auth/gitlab" | tr -d '\r' | awk 'tolower($1) == "location:" {print $2}')
  state=$(python3 -c 'import sys, urllib.parse as u; print(u.parse_qs(u.urlparse(sys.argv[1]).query)["state"][0])' "$location") || return
  expect_status 400 GET "/auth/gitlab/callback?code=stolen&state=$state" || return
  got=$(curl -s -o /dev/null -w '%{http_code}' -b "$workspace/jar2" "$base_url/auth/gitlab/callback?code=stolen&state=forged")
  [[ $got == 401 ]] || { echo "forged state: got $got, want 401" >&2; return 1; }

  echo "== devpanel"
  expect_status 200 GET /keel/panel/addons || return
  for reg in mongo redis jwt oauth otel; do
    grep -qF "href=\"/keel/panel/addons/$reg\"" "$workspace/last-body" || { echo "DevPanel does not list $reg" >&2; return 1; }
  done

  echo "== redis down and back"
  docker stop "$redis_ctr" >/dev/null || return
  expect_status 503 GET /health || return
  expect_json 'b["checks"]["redis"] != "UP" and b["checks"]["mongodb"] == "UP"' || return
  docker start "$redis_ctr" >/dev/null || return
  for _ in $(seq 1 30); do
    [[ $(curl -s -o /dev/null -w '%{http_code}' "$base_url/health") == 200 ]] && break
    sleep 0.5
  done
  expect_status 200 GET /health || return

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
  sleep 3 # collector batch timeout
  python3 "$cli_dir/scripts/smoke-check-telemetry.py" "$out/traces.jsonl" "$out/metrics.jsonl" \
    --resource posts --db-system mongodb --db-system redis --http-client "/oauth/token" --http-client "/api/v4/user"
}

run_check() {
  local name=$1 fn=$2
  selected "$name" || return 0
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

if has_addon mongo && has_addon redis && has_addon oauth && has_addon devpanel && has_addon otel; then
  run_check dr-services run_services
fi

if (( ${#failed[@]} )); then
  printf 'Failing projects: %s\n' "${failed[*]}" >&2
  exit 1
fi
