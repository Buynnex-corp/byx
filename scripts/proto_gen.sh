#!/usr/bin/env bash
# Regenera x/*/types/*.pb.go a partir de proto/, sem depender do ignite.
set -euo pipefail
cd "$(dirname "$0")/.."
out=$(mktemp -d); trap 'rm -rf "$out"' EXIT
go tool buf generate proto --template proto/buf.gen.gogo.yaml -o "$out"
for m in certificados lojas payments; do cp "$out/byx/x/$m/types/"*.go "x/$m/types/"; done
for m in exchange proof; do mkdir -p "x/$m/types"; cp "$out/github.com/buynnex-corp/byx/x/$m/types/"*.go "x/$m/types/"; done
