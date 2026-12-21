#!/usr/bin/env bash
set -euo pipefail

if (( $# == 0 )); then
  printf 'Provide at least one local Docker image to scan\n' >&2
  exit 1
fi

workdir=$(mktemp -d)
trap 'rm -rf -- "$workdir"' EXIT
version=0.124.0
filename="grype_${version}_linux_amd64.tar.gz"
archive="$workdir/$filename"
checksum=eac3d7bfde660dcf286c32da3e470e1dd957fe5fe31bf4b32967587b35fb28fe
curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 --max-time 90 \
  --output "$archive" "https://github.com/anchore/grype/releases/download/v$version/$filename"
printf '%s  %s\n' "$checksum" "$archive" | sha256sum --check
tar -xzf "$archive" -C "$workdir" grype

export GRYPE_DB_CACHE_DIR="$workdir/db"
export GRYPE_CHECK_FOR_APP_UPDATE=false
scanner="$workdir/grype"
"$scanner" version
"$scanner" db update
"$scanner" db status
export GRYPE_DB_AUTO_UPDATE=false

result=0
for image in "$@"; do
  docker image inspect "$image" --format 'Scanning {{.Id}} ({{.Os}}/{{.Architecture}})'
  "$scanner" --from docker --fail-on high "$image" || result=$?
done
exit "$result"
