#!/usr/bin/env bash
# Include each linked module's upstream license text, plus the Go runtime.
set -euo pipefail
printf 'Go runtime %s\n' "$(go env GOVERSION)"
cat "$(go env GOROOT)/LICENSE"
go list -deps -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}} {{.Module.Version}} {{.Module.Dir}}{{end}}{{end}}' ./cmd/7orchbridge |
  sort -u | while read -r module version dir; do
    [[ -n $module ]] || continue
    [[ -f "$dir/LICENSE" ]] || { echo "Missing notice for $module" >&2; exit 1; }
    for file in "$dir"/LICENSE* "$dir"/NOTICE*; do
      [[ -f $file ]] || continue
      printf '\n%s %s %s\n' "$module" "$version" "${file##*/}"
      cat "$file"
    done
  done
