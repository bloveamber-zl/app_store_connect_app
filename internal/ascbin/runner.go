package ascbin

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"asc-ipa-uploader/internal/redact"
)

const ExitCanceled = -1

var ErrCanceled = errors.New("asc command canceled")

type Env struct {
	Home          string
	ASCConfigPath string
	ASCKeyID      string
	ASCIssuerID   string
	ASCPrivateKey string
	ASCAppID      string
}

type Result struct {
	ExitCode int    `json:"exitCode"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	Log      string `json:"log"`
}

type Runner struct {
	BinaryPath string
}

func (r Runner) Version(ctx context.Context) (string, error) {
	result, err := r.run(ctx, Env{}, []string{"--version"}, nil)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (r Runner) AuthStatus(ctx context.Context, env Env) (Result, error) {
	return r.run(ctx, env, []string{"auth", "status", "--validate", "--output", "json"}, nil)
}

func (r Runner) AppView(ctx context.Context, env Env) (Result, error) {
	return r.run(ctx, env, []string{"apps", "view", "--id", env.ASCAppID, "--output", "json"}, nil)
}

func (r Runner) UploadsList(ctx context.Context, env Env) (Result, error) {
	return r.run(ctx, env, []string{"builds", "uploads", "list", "--app", env.ASCAppID, "--output", "json"}, nil)
}

func (r Runner) Upload(ctx context.Context, env Env, ipaPath, version, buildNumber string, onLine func(string)) (Result, error) {
	args := []string{"builds", "upload", "--app", env.ASCAppID, "--ipa", ipaPath, "--output", "json"}
	if strings.TrimSpace(version) != "" {
		args = append(args, "--version", strings.TrimSpace(version))
	}
	if strings.TrimSpace(buildNumber) != "" {
		args = append(args, "--build-number", strings.TrimSpace(buildNumber))
	}
	return r.run(ctx, env, args, onLine)
}

func IsCanceled(err error) bool {
	return errors.Is(err, ErrCanceled) || errors.Is(err, context.Canceled)
}

func (r Runner) run(ctx context.Context, env Env, args []string, onLine func(string)) (Result, error) {
	if strings.TrimSpace(r.BinaryPath) == "" {
		return Result{}, fmt.Errorf("asc binary path is empty")
	}
	cmd := exec.CommandContext(ctx, r.BinaryPath, args...)
	cmd.Env = mergeEnv(os.Environ(), env)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return Result{}, err
	}
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}

	var outBuf, errBuf, logBuf safeBuffer
	var wg sync.WaitGroup
	wg.Add(2)
	go captureStream(&wg, stdout, &outBuf, &logBuf, "stdout", onLine)
	go captureStream(&wg, stderr, &errBuf, &logBuf, "stderr", onLine)
	waitErr := cmd.Wait()
	wg.Wait()

	result := Result{
		ExitCode: exitCode(waitErr),
		Stdout:   redact.Secrets(outBuf.String()),
		Stderr:   redact.Secrets(errBuf.String()),
		Log:      logBuf.String(),
	}
	if ctx.Err() != nil {
		result.ExitCode = ExitCanceled
		return result, ErrCanceled
	}
	if waitErr != nil {
		return result, waitErr
	}
	return result, nil
}

func captureStream(wg *sync.WaitGroup, reader io.Reader, stream, log *safeBuffer, label string, onLine func(string)) {
	defer wg.Done()
	scanner := bufio.NewScanner(reader)
	buffer := make([]byte, 0, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	redactor := lineRedactor{}
	for scanner.Scan() {
		line := scanner.Text()
		stream.WriteString(line + "\n")
		redacted := redactor.Redact(line)
		log.WriteString(label + ": " + redacted + "\n")
		if onLine != nil {
			onLine(redacted)
		}
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}

func mergeEnv(base []string, env Env) []string {
	next := append([]string{}, base...)
	if strings.TrimSpace(env.Home) != "" {
		next = upsertEnv(next, "HOME", env.Home)
	}
	for key, value := range map[string]string{
		"ASC_CONFIG_PATH":     env.ASCConfigPath,
		"ASC_KEY_ID":          env.ASCKeyID,
		"ASC_ISSUER_ID":       env.ASCIssuerID,
		"ASC_PRIVATE_KEY":     env.ASCPrivateKey,
		"ASC_APP_ID":          env.ASCAppID,
		"ASC_BYPASS_KEYCHAIN": "1",
		"ASC_DEFAULT_OUTPUT":  "json",
	} {
		if strings.TrimSpace(value) != "" {
			next = upsertEnv(next, key, value)
		}
	}
	return next
}

func upsertEnv(env []string, key, value string) []string {
	prefix := key + "="
	for i, item := range env {
		if strings.HasPrefix(item, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) WriteString(value string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, _ = b.buf.WriteString(value)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type lineRedactor struct {
	inPrivateKey bool
}

func (r *lineRedactor) Redact(line string) string {
	if r.inPrivateKey {
		if strings.Contains(line, "-----END ") && strings.Contains(line, "PRIVATE KEY-----") {
			r.inPrivateKey = false
		}
		return "[PRIVATE_KEY_REDACTED]"
	}
	if strings.Contains(line, "-----BEGIN ") && strings.Contains(line, "PRIVATE KEY-----") {
		if !(strings.Contains(line, "-----END ") && strings.Contains(line, "PRIVATE KEY-----")) {
			r.inPrivateKey = true
		}
		return redact.Secrets(line)
	}
	return redact.Secrets(line)
}
