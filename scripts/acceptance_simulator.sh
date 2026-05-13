#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

export PATH="/opt/homebrew/bin:$HOME/go/bin:$PATH"
export GOCACHE="${GOCACHE:-/tmp/asc-ipa-uploader-go-build}"

echo "==> go test ./..."
go test ./...

echo "==> frontend tests"
cd "$ROOT_DIR/frontend"
npm test -- --run

echo "==> frontend build"
npm run build

echo "==> fake asc smoke"
cd "$ROOT_DIR"
scripts/fake_asc.sh --version >/tmp/asc_ipa_fake_asc_version.out
scripts/fake_asc.sh auth status --validate --output json >/tmp/asc_ipa_fake_asc_auth.json
scripts/fake_asc.sh apps view --id 6759231657 --output json >/tmp/asc_ipa_fake_asc_app.json
scripts/fake_asc.sh builds uploads list --app 6759231657 --output json >/tmp/asc_ipa_fake_asc_uploads.json
scripts/fake_asc.sh builds upload --app 6759231657 --ipa /tmp/demo.ipa --output json >/tmp/asc_ipa_fake_asc_upload.json

echo "==> acceptance passed"
