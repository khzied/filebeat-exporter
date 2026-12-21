#!/usr/bin/env bash
# Runs the image next to a real Filebeat and checks what it reports while
# Filebeat is running, stopped and started again.
# Usage: e2e.sh <image> <filebeat version>
set -euo pipefail
image=$1 version=$2
id=fbx-e2e-$$
dir=$(mktemp -d)
trap 'docker rm -f $id-fb $id-ex >/dev/null 2>&1 || true; docker network rm $id >/dev/null 2>&1 || true; rm -r "$dir"' EXIT

for i in $(seq 200); do echo "line $i"; done > "$dir/a.log"
cat > "$dir/filebeat.yml" <<'YML'
filebeat.inputs:
  - type: filestream
    id: e2e
    paths: ["/logs/*.log"]
    prospector.scanner.fingerprint.enabled: false
    file_identity.native: ~
output.file: {path: /tmp/out, filename: out}
http: {enabled: true, host: 0.0.0.0, port: 5066}
YML
chmod 755 "$dir"; chmod 644 "$dir"/*

docker network create "$id" >/dev/null
docker run -d --name "$id-ex" --network "$id" -p 127.0.0.1::9479 --read-only --cap-drop ALL \
  "$image" -beat.uri "http://$id-fb:5066" -beat.timeout 3s >/dev/null
url=http://$(docker port "$id-ex" 9479/tcp)/metrics

await() { # description, exact metric line
  for _ in $(seq 60); do
    if curl -fsS "$url" 2>/dev/null | grep -Fx "$2" >/dev/null; then echo "ok: $1"; return; fi
    sleep 1
  done
  echo "FAILED: $1 (no line '$2')"; curl -sS "$url" || true; docker logs "$id-fb" 2>&1 | tail -5; exit 1
}

await "up 0 before filebeat starts" 'filebeat_up 0'
docker run -d --name "$id-fb" --network "$id" -v "$dir/filebeat.yml:/usr/share/filebeat/filebeat.yml:ro" \
  -v "$dir:/logs:ro" "docker.elastic.co/beats/filebeat:$version" filebeat -e --strict.perms=false >/dev/null
await "up 1 once filebeat runs" 'filebeat_up 1'
await "200 events acked by the output" 'filebeat_libbeat_output_events{type="acked"} 200'
# Before 8.9, Filebeat does not count filestream files in its harvester stats.
if [ "$(printf '%s\n' 8.9.0 "$version" | sort -V | head -1)" = 8.9.0 ]; then
  await "harvester counts the open file" 'filebeat_filebeat_harvester{harvester="open_files"} 1'
fi
docker stop "$id-fb" >/dev/null
await "up 0 after filebeat stops" 'filebeat_up 0'
docker start "$id-fb" >/dev/null
await "up 1 after filebeat restarts" 'filebeat_up 1'

docker stop "$id-ex" >/dev/null
code=$(docker inspect -f '{{.State.ExitCode}}' "$id-ex")
[ "$code" = 0 ] || { echo "FAILED: exit code $code on SIGTERM"; exit 1; }
echo "ok: clean exit on SIGTERM"
