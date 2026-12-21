#!/usr/bin/env bash
# Sets the Docker Hub description of the image: a short one-line description,
# and the README as the overview, with relative links pointing to GitHub.
# Needs DOCKERHUB_USERNAME and DOCKERHUB_TOKEN. The token must be allowed to
# change repository settings; a read and write token may not be.
# Usage: dockerhub-description.sh [repository, default khzied/filebeat-exporter]
set -euo pipefail
repo=${1:-khzied/filebeat-exporter}
github=https://github.com/${GITHUB_REPOSITORY:-khzied/filebeat-exporter}/blob/main
short="Prometheus exporter for Filebeat 8.x and 9.x, replacing the archived trustpilot/beat-exporter"
here=$(dirname "$0")

# Docker Hub shows the README without the repository around it.
overview=$(sed -E "s#\]\((MONITORING\.md|CHANGELOG\.md|SECURITY\.md|LICENSE)([)#])#](${github}/\1\2#g" "$here/../README.md")

jwt=$(jq -n --arg u "$DOCKERHUB_USERNAME" --arg p "$DOCKERHUB_TOKEN" '{identifier: $u, secret: $p}' |
  curl -fsS -X POST -H 'Content-Type: application/json' --data @- https://hub.docker.com/v2/auth/token | jq -er .access_token)

status=$(jq -n --arg d "$short" --arg f "$overview" '{description: $d, full_description: $f}' |
  curl -sS -o /dev/null -w '%{http_code}' -X PATCH -H "Authorization: Bearer $jwt" -H 'Content-Type: application/json' \
    --data @- "https://hub.docker.com/v2/repositories/$repo/")
case $status in
  200) echo "ok: description of $repo updated" ;;
  401|403) echo "::warning::Docker Hub refused to change the description of $repo (HTTP $status): the token needs the Read, Write, Delete permission"; exit 0 ;;
  *) echo "FAILED: Docker Hub answered HTTP $status" >&2; exit 1 ;;
esac
