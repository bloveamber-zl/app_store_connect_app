#!/usr/bin/env bash

set -euo pipefail

if [[ "${1:-}" == "--version" ]]; then
  echo "asc fake 1.0.0"
  exit 0
fi

case "$*" in
  "auth status --validate --output json")
    echo '{"status":"ok","source":"fake"}'
    ;;
  apps\ view*)
    app_id=""
    while [[ $# -gt 0 ]]; do
      case "$1" in
        --id) app_id="$2"; shift 2 ;;
        *) shift ;;
      esac
    done
    echo "{\"data\":{\"id\":\"${app_id:-6759231657}\",\"attributes\":{\"name\":\"Fake App\",\"bundleId\":\"com.example.fake\"}}}"
    ;;
  builds\ uploads\ list*)
    echo '{"data":[{"id":"upload-1","attributes":{"state":"COMPLETE","version":"1.2.3","buildNumber":"42","createdDate":"2026-05-13T00:00:00Z"}}]}'
    ;;
  builds\ upload*)
    ipa=""
    version=""
    build=""
    while [[ $# -gt 0 ]]; do
      case "$1" in
        --ipa) ipa="$2"; shift 2 ;;
        --version) version="$2"; shift 2 ;;
        --build-number) build="$2"; shift 2 ;;
        *) shift ;;
      esac
    done
    echo "fake upload accepted: ${ipa}"
    echo "{\"uploaded\":true,\"ipa\":\"${ipa}\",\"version\":\"${version}\",\"buildNumber\":\"${build}\",\"id\":\"upload-1\"}"
    ;;
  *)
    echo "unexpected fake asc args: $*" >&2
    exit 64
    ;;
esac
