#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: bash scripts/smoke-ecosystem.sh /path/to/registry.json" >&2
  exit 2
fi

cli_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
workspace=$(mktemp -d)
trap 'rm -rf -- "$workspace"' EXIT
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

if (( ${#failed[@]} )); then
  printf 'Failing projects: %s\n' "${failed[*]}" >&2
  exit 1
fi
