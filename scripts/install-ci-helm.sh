#!/usr/bin/env bash
set -euo pipefail

helm_dir=$(mktemp -d "${RUNNER_TEMP:?Use a hosted CI runner}/argoorbit-helm.XXXXXXXX")
filename=helm-v3.22.2-linux-amd64.tar.gz
archive="$helm_dir/$filename"
curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 --max-time 60 \
  --output "$archive" "https://get.helm.sh/$filename"
printf '%s  %s\n' ceb5ab7ba9f8e973a79c23fe68b5932dbf4f943cb2de0679aaf54e68794a9ffd "$archive" | sha256sum --check
tar -xzf "$archive" -C "$helm_dir" linux-amd64/helm
printf '%s\n' "$helm_dir/linux-amd64" >> "${GITHUB_PATH:?Use a hosted CI runner}"
