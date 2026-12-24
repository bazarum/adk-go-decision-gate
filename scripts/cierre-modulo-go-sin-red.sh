#!/bin/sh
# Offline closure checks for the Go module.
# Automates the reproducible judge checks of
# vault/conocimiento/cierre-modulo-go-sin-red.md, deterministically and
# without interaction. Every go command runs with GOPROXY=off and
# GOTOOLCHAIN=local: no network, no toolchain download.
# Usage: sh scripts/cierre-modulo-go-sin-red.sh
set -eu

export GOPROXY=off
export GOTOOLCHAIN=local

cd "$(dirname "$0")/.."

spec="docs/specs/02-arquitectura.md"
fail=0

ok()  { printf 'ok: %s\n' "$1"; }
bad() { printf 'FAIL: %s\n' "$1" >&2; fail=1; }

[ -f go.mod ] || { echo "FAIL: go.mod not found" >&2; exit 1; }
[ -f "$spec" ] || { echo "FAIL: spec not found: $spec" >&2; exit 1; }

# 1. go directive equal, in both directions, to the literal of the Go row of
#    the spec, compared as a full version with sort -V (the partial pattern
#    ^go 1.26 is banned: it would accept a version below the minimum).
spec_go=$(grep -m1 '^| Go |' "$spec" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -n1)
[ -n "$spec_go" ] || { echo "FAIL: no Go version literal found in $spec" >&2; exit 1; }
mod_go=$(awk '/^go /{print $2; exit}' go.mod)
if [ -n "$mod_go" ]; then
  unique=$(printf '%s\n%s\n' "$mod_go" "$spec_go" | sort -V -u)
  if [ "$(printf '%s\n' "$unique" | wc -l)" -eq 1 ]; then
    ok "go directive is exactly $mod_go (literal of the spec Go row)"
  else
    bad "go directive $mod_go != spec literal $spec_go (sort -V -u yields $unique)"
  fi
else
  bad "go.mod has no 'go' directive"
fi

# 2. No replace and no toolchain directives.
if grep -q '^replace' go.mod; then
  bad "go.mod contains a replace directive"
else
  ok "no replace directive in go.mod"
fi
if grep -q '^toolchain' go.mod; then
  bad "go.mod contains a toolchain directive"
else
  ok "no toolchain directive in go.mod"
fi

# 3. go.sum carries no // indirect lines (this looks at go.sum, not go.mod).
indirect=$(grep -c '// indirect' go.sum || true)
if [ "$indirect" -eq 0 ]; then
  ok "grep -c '// indirect' go.sum = 0"
else
  bad "go.sum has $indirect '// indirect' lines, expected 0"
fi

# 4. First require block (the only one without // indirect) lists exactly
#    google.golang.org/adk/v2 and google.golang.org/genai.
first_block=$(awk '/^require \(/{f=1; next} f && /^\)/{exit} f{print $1}' go.mod)
expected=$(printf 'google.golang.org/adk/v2\ngoogle.golang.org/genai\n' | sort)
if [ "$(printf '%s\n' "$first_block" | sort)" = "$expected" ]; then
  ok "first require block lists exactly adk/v2 and genai"
else
  bad "first require block is not exactly adk/v2 + genai: $(printf '%s' "$first_block" | tr '\n' ' ')"
fi

# 5. go list -m of both dependencies. The ADK version is compared against
#    the spec pin literal; genai has no literal in the spec ("La que
#    resuelva ADK"), so it is compared against go.mod.
spec_adk=$(grep -m1 'google\.golang\.org/adk/v2' "$spec" | sed -nE 's/.*`(v[^`]+)`.*/\1/p')
[ -n "$spec_adk" ] || { echo "FAIL: no ADK version literal found in $spec" >&2; exit 1; }
adk_line=$(go list -m google.golang.org/adk/v2)
adk_ver=$(printf '%s\n' "$adk_line" | awk '{print $2}')
if [ "$adk_ver" = "$spec_adk" ]; then
  ok "go list -m adk/v2 = $adk_ver (spec pin)"
else
  bad "go list -m adk/v2 = $adk_ver, spec pin is $spec_adk"
fi
mod_genai=$(awk '/^require \(/{f=1; next} f && /^\)/{exit} f && $1=="google.golang.org/genai"{print $2}' go.mod)
genai_line=$(go list -m google.golang.org/genai)
genai_ver=$(printf '%s\n' "$genai_line" | awk '{print $2}')
if [ -n "$mod_genai" ] && [ "$genai_ver" = "$mod_genai" ]; then
  ok "go list -m genai = $genai_ver (resolves to the go.mod version)"
else
  bad "go list -m genai = $genai_ver, go.mod says ${mod_genai:-<none>}"
fi

# 6. tidy leaves no diff. Only true with a clean tree after committing what
#    tidy wrote (see the dd8fe43 addendum of the note); on drift the files
#    are restored so the script stays re-runnable.
if go mod tidy && git diff --exit-code -- go.mod go.sum >/dev/null 2>&1; then
  ok "go mod tidy leaves go.mod and go.sum unchanged"
else
  bad "go mod tidy changed go.mod or go.sum (commit the change, then rerun)"
  git checkout -- go.mod go.sum
fi

# 7. build, vet and test green without network.
for cmd in "go build ./..." "go vet ./..." "go test ./..."; do
  if $cmd >/dev/null 2>&1; then
    ok "$cmd exit 0"
  else
    bad "$cmd failed (rerun it directly to see the error)"
  fi
done

if [ "$fail" -ne 0 ]; then
  echo "closure checks FAILED" >&2
  exit 1
fi
echo "closure checks passed: module closed without network."