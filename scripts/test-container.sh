#!/usr/bin/env bash
# Test the exact native image with test-only settings. The disposable volume
# is shared with the previous digest in the rollback run, never a real library.
set -euo pipefail
: "${ONELEFT_TEST_IMAGE:?}"
if [[ ${1-} == --rollback ]]; then
  if [[ ${ONELEFT_ROLLBACK_IMAGE:?} == bootstrap ]]; then
    test "${ONELEFT_ROLLBACK_VERSION:?}" = none
    echo 'Initial release, no prior image'
    exit 0
  fi
  [[ $ONELEFT_ROLLBACK_IMAGE =~ ^ghcr.io/ulzuhan/oneleft@sha256:[a-f0-9]{64}$ ]]
  docker pull --platform "linux/$ONELEFT_TEST_ARCH" "$ONELEFT_ROLLBACK_IMAGE"
  test "$(docker run --network none --rm "$ONELEFT_ROLLBACK_IMAGE" version)" = "$ONELEFT_ROLLBACK_VERSION"
fi
name=oneleft-check-"$RANDOM"-$$
volume=$(docker volume create)
cleanup() {
  docker rm -f "$name" >/dev/null 2>&1 || true
  docker volume rm "$volume" >/dev/null
}
trap cleanup EXIT
export ONELEFT_KEY="$(openssl rand -hex 32)" ONELEFT_CLIENT_SECRET="$(openssl rand -hex 30)"
# Docker may accept TCP on the published port before the process listens.
# Retry only startup transport failures. Any HTTP error or bad body must fail.
wait_for_health() {
  local attempt response status
  for attempt in {1..12}; do
    if response=$(curl --max-time 3 "$@"); then
      grep -q '"ok":true' <<<"$response"
      return
    else
      status=$?
    fi
    case "$status" in
      7|52|56) ;;
      *) return "$status" ;;
    esac
    if [[ $attempt == 12 ]]; then return "$status"; fi
    sleep 0.5
  done
}

probe() {
  docker run --name "$name" -d --read-only --cap-drop ALL --security-opt no-new-privileges \
    --tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m --memory 512m --memory-swap 512m \
    -p 127.0.0.1::3477 -v "$volume:/data" \
    -e ONELEFT_KEY -e ONELEFT_CLIENT_SECRET -e ONELEFT_CLIENT_ID=test -e ONELEFT_GROUP=oneleft \
    -e ONELEFT_ORIGIN=https://games.example.org -e ONELEFT_ACCOUNT=https://account.example.org \
    -e ONELEFT_ISSUER=https://id.example.org/auth/v1 "$1" >/dev/null
  local url="http://$(docker port "$name" 3477/tcp)"
  local opts=(-fsS -H "Host: games.example.org")
  wait_for_health "${opts[@]}" "$url/healthz"
  docker exec "$name" /oneleft healthcheck
  curl "${opts[@]}" "$url/" | grep -q OneLeft
  curl "${opts[@]}" "$url/api/v1/session" | grep -q '"signedIn":false'
  curl "${opts[@]}" "$url/.well-known/oauth-protected-resource/mcp" | grep -q 'https://games.example.org/mcp'
  for path in app.css app.js favicon.svg fonts/inter.woff2 art/sol.webp; do
    curl "${opts[@]}" "$url/$path" -o /dev/null
  done
  test "$(curl -s -H 'Host: games.example.org' -o /dev/null -w '%{http_code}' "$url/api/v1/library")" = 401
  test "$(curl -s -o /dev/null -w '%{http_code}' "$url/")" = 403
  docker stop -t 12 "$name" >/dev/null
  test "$(docker inspect "$name" --format '{{.State.ExitCode}}')" = 0
  docker rm "$name" >/dev/null
}
probe "$ONELEFT_TEST_IMAGE"
if [[ ${1-} == --rollback ]]; then probe "$ONELEFT_ROLLBACK_IMAGE"; fi
probe "$ONELEFT_TEST_IMAGE"
