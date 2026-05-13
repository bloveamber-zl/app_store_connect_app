package ascbin_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"asc-ipa-uploader/internal/ascbin"
)

func TestVersionCapturesStdout(t *testing.T) {
	runner := ascbin.Runner{BinaryPath: fakeASC(t)}

	got, err := runner.Version(context.Background())
	if err != nil {
		t.Fatalf("Version() error = %v", err)
	}
	if got != "asc fake 1.0.0" {
		t.Fatalf("Version() = %q", got)
	}
}

func TestRunJSONPassesEnvAndRedactsPrivateKey(t *testing.T) {
	runner := ascbin.Runner{BinaryPath: fakeASC(t)}
	env := testEnv(t)

	got, err := runner.AuthStatus(context.Background(), env)
	if err != nil {
		t.Fatalf("AuthStatus() error = %v", err)
	}
	if got.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, log:\n%s", got.ExitCode, got.Log)
	}
	if !strings.Contains(got.Stdout, `"app":"6759231657"`) {
		t.Fatalf("stdout missing env-provided app id: %s", got.Stdout)
	}
	assertNoSecrets(t, got.Log, env.ASCPrivateKey)
	assertNoSecrets(t, got.Stdout, env.ASCPrivateKey)
}

func TestRunStreamingEmitsRedactedLines(t *testing.T) {
	runner := ascbin.Runner{BinaryPath: fakeASC(t)}
	env := testEnv(t)
	var lines []string

	got, err := runner.Upload(context.Background(), env, "/tmp/demo.ipa", "1.2.3", "42", func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}
	if got.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, log:\n%s", got.ExitCode, got.Log)
	}
	if !strings.Contains(got.Stdout, `"ipa":"/tmp/demo.ipa"`) {
		t.Fatalf("stdout missing ipa path: %s", got.Stdout)
	}
	if !strings.Contains(got.Stdout, `"version":"1.2.3"`) || !strings.Contains(got.Stdout, `"build":"42"`) {
		t.Fatalf("stdout missing version/build: %s", got.Stdout)
	}
	if len(lines) == 0 {
		t.Fatal("expected streaming lines")
	}
	for _, line := range lines {
		assertNoSecrets(t, line, env.ASCPrivateKey)
	}
	assertNoSecrets(t, got.Log, env.ASCPrivateKey)
}

func TestCancelTerminatesLongRunningProcess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fake uses POSIX signals")
	}
	runner := ascbin.Runner{BinaryPath: fakeASC(t)}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan ascbin.Result, 1)
	errs := make(chan error, 1)

	go func() {
		result, err := runner.Upload(ctx, testEnv(t), "sleep.ipa", "", "", nil)
		done <- result
		errs <- err
	}()

	time.Sleep(150 * time.Millisecond)
	cancel()

	select {
	case result := <-done:
		err := <-errs
		if !ascbin.IsCanceled(err) {
			t.Fatalf("error = %v, want canceled", err)
		}
		if result.ExitCode != ascbin.ExitCanceled {
			t.Fatalf("ExitCode = %d, want %d", result.ExitCode, ascbin.ExitCanceled)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("upload did not stop after cancel")
	}
}

func fakeASC(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake_asc.sh")
	script := `#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" == "--version" ]]; then
  echo "asc fake 1.0.0"
  exit 0
fi

case "$*" in
  "auth status --validate --output json")
    echo "{\"status\":\"ok\",\"app\":\"${ASC_APP_ID}\",\"key\":\"${ASC_KEY_ID}\",\"private\":\"${ASC_PRIVATE_KEY}\"}"
    echo "Authorization: Bearer eyJabc.def.ghi" >&2
    ;;
  apps\ view*)
    echo "{\"data\":{\"id\":\"${ASC_APP_ID}\",\"attributes\":{\"bundleId\":\"com.example.demo\",\"name\":\"Demo\"}}}"
    ;;
  builds\ uploads\ list*)
    echo "{\"data\":[]}"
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
    if [[ "$ipa" == "sleep.ipa" ]]; then
      echo "starting with ${ASC_PRIVATE_KEY}"
      sleep 10
      exit 0
    fi
    echo "uploading ${ASC_PRIVATE_KEY}"
    echo "{\"uploaded\":true,\"ipa\":\"${ipa}\",\"version\":\"${version}\",\"build\":\"${build}\"}"
    ;;
  *)
    echo "unexpected args: $*" >&2
    exit 7
    ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatalf("write fake asc: %v", err)
	}
	return path
}

func testEnv(t *testing.T) ascbin.Env {
	t.Helper()
	return ascbin.Env{
		Home:          t.TempDir(),
		ASCConfigPath: filepath.Join(t.TempDir(), ".asc", "config.json"),
		ASCKeyID:      "KEY12345",
		ASCIssuerID:   "ISSUER",
		ASCPrivateKey: "-----BEGIN PRIVATE KEY-----\nsecret\n-----END PRIVATE KEY-----",
		ASCAppID:      "6759231657",
	}
}

func assertNoSecrets(t *testing.T, got, secret string) {
	t.Helper()
	if strings.Contains(got, secret) || strings.Contains(got, "secret") || strings.Contains(got, "eyJabc.def.ghi") {
		t.Fatalf("secret leaked in:\n%s", got)
	}
}
