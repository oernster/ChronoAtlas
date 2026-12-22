#!/usr/bin/env bash
# The gate on Linux and macOS: the shared module's gate.sh run over this tree
# (formatting, vet on both targets, staticcheck, the whole suite and the
# coverage floor on domain and application). Exit code 0 means every step
# passed.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
common=$("$here/common.sh")
exec "$common/gate.sh" "$here" chronoatlas cmd internal testkit tests -- ./internal/domain/... ./internal/application/...
