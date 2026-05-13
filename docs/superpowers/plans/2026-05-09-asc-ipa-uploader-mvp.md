# ASC IPA Uploader MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a local Wails + Go + React/TypeScript macOS desktop app that visually manages App Store Connect IPA uploads through an external `asc` binary.

**Architecture:** The app is a Wails desktop shell. Go owns filesystem access, settings, env parsing, IPA parsing, permission checks, `asc` subprocess execution, cancellation, redaction, logs, and history. React renders a Codex-style dark workbench with project navigation, configuration, IPA selection, upload confirmation, live logs, history, and settings.

**Tech Stack:** Wails v2, Go, React, TypeScript, Vite, Vitest, Go `testing`, external `asc_macos_arm64` binary.

---

## Current Environment Notes

- Project root: `/Users/Lin/project/app_store_connect/asc-ipa-uploader`
- Current shell has `node v22.22.0` and `npm 10.9.4`.
- Current shell does not have `go` or `wails` on `PATH`.
- Existing workflow files are generated and valid.
- Current `init.sh` still uses template verification and must be updated after scaffold.

## File Structure To Create

```text
/Users/Lin/project/app_store_connect/asc-ipa-uploader/
├── app.go
├── main.go
├── go.mod
├── wails.json
├── internal/
│   ├── appsvc/
│   │   ├── service.go
│   │   └── service_test.go
│   ├── ascbin/
│   │   ├── runner.go
│   │   └── runner_test.go
│   ├── envfile/
│   │   ├── envfile.go
│   │   └── envfile_test.go
│   ├── history/
│   │   ├── history.go
│   │   └── history_test.go
│   ├── ipa/
│   │   ├── ipa.go
│   │   └── ipa_test.go
│   ├── permissions/
│   │   ├── permissions.go
│   │   └── permissions_test.go
│   ├── project/
│   │   ├── project.go
│   │   └── project_test.go
│   ├── redact/
│   │   ├── redact.go
│   │   └── redact_test.go
│   └── settings/
│       ├── settings.go
│       └── settings_test.go
├── frontend/
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   └── src/
│       ├── App.tsx
│       ├── main.tsx
│       ├── styles.css
│       ├── types.ts
│       ├── api.ts
│       ├── components/
│       │   ├── ProjectSidebar.tsx
│       │   ├── ProjectHeader.tsx
│       │   ├── UploadTab.tsx
│       │   ├── ConfigTab.tsx
│       │   ├── HistoryTab.tsx
│       │   ├── LogsTab.tsx
│       │   ├── SettingsView.tsx
│       │   ├── FirstRunView.tsx
│       │   └── ConfirmUploadModal.tsx
│       └── test/
│           └── setup.ts
└── docs/
    ├── asc-ipa-uploader-design.md
    └── superpowers/plans/2026-05-09-asc-ipa-uploader-mvp.md
```

## Task 1: Toolchain And Wails Scaffold

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/go.mod`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/main.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/app.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/wails.json`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/frontend/package.json`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/frontend/src/App.tsx`
- Modify: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/init.sh`

- [ ] **Step 1: Confirm toolchain availability**

Run:

```bash
cd /Users/Lin/project/app_store_connect/asc-ipa-uploader
go version
wails version
node --version
npm --version
```

Expected:

```text
go version ... darwin/arm64
Wails CLI ...
v22.22.0
10.9.4
```

If `go` or `wails` is missing, stop and ask for permission to install or configure the toolchain. Do not scaffold until Go and Wails are available.

- [ ] **Step 2: Scaffold Wails project**

Run:

```bash
cd /Users/Lin/project/app_store_connect/asc-ipa-uploader
wails init -n asc-ipa-uploader -t react-ts
```

Expected:

```text
Project "asc-ipa-uploader" created
```

If Wails refuses because files already exist, create the Wails files manually in place and keep existing `AGENTS.md`, `docs/`, `init.sh`, and `scripts/`.

- [ ] **Step 3: Set app identity**

Ensure `/Users/Lin/project/app_store_connect/asc-ipa-uploader/wails.json` contains:

```json
{
  "$schema": "https://wails.io/schemas/config.v2.json",
  "name": "asc-ipa-uploader",
  "outputfilename": "ASC IPA Uploader",
  "frontend:install": "npm install",
  "frontend:build": "npm run build",
  "frontend:dev:watcher": "npm run dev",
  "frontend:dev:serverUrl": "auto",
  "author": {
    "name": "Lin",
    "email": ""
  }
}
```

- [ ] **Step 4: Update init.sh verification commands**

Set these variables in `/Users/Lin/project/app_store_connect/asc-ipa-uploader/init.sh`:

```bash
PRIMARY_VERIFY_COMMAND='go test ./... && cd frontend && npm test -- --run'
STRICT_VERIFY_COMMAND='go test ./... && cd frontend && npm run build'
TEST_COMMAND='go test ./... && cd frontend && npm test -- --run'
START_COMMAND='wails dev'
DEPENDENCY_SYNC_COMMAND='go mod download && cd frontend && npm install'
```

- [ ] **Step 5: Verify scaffold**

Run:

```bash
cd /Users/Lin/project/app_store_connect/asc-ipa-uploader
SYNC_DEPS=1 VERIFY_MODE=smoke ./init.sh
```

Expected:

```text
go test ./...
npm test -- --run
```

The command exits 0.

## Task 2: Settings Store

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/settings/settings.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/settings/settings_test.go`

- [ ] **Step 1: Write failing tests**

Create tests covering:

```go
func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := settings.NewStore(filepath.Join(dir, ".asc-ipa-uploader", "settings.json"))
	input := settings.Settings{
		WorkspaceRoot:       "/Volumes/bloveAmber/Users/Shared/ipa",
		ASCBinaryPath:       "/Volumes/bloveAmber/Users/Shared/ipa/asc_macos_arm64",
		LastSelectedProject: "clawmate",
		Theme:               "codex-dark",
	}
	if err := store.Save(input); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got != input {
		t.Fatalf("settings mismatch: got %#v want %#v", got, input)
	}
}

func TestLoadMissingReturnsEmptySettings(t *testing.T) {
	store := settings.NewStore(filepath.Join(t.TempDir(), ".asc-ipa-uploader", "settings.json"))
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Theme != "codex-dark" {
		t.Fatalf("Theme = %q, want codex-dark", got.Theme)
	}
}
```

Run:

```bash
go test ./internal/settings
```

Expected: fail because package does not exist.

- [ ] **Step 2: Implement store**

Implement:

```go
package settings

type Settings struct {
	WorkspaceRoot       string `json:"workspaceRoot"`
	ASCBinaryPath       string `json:"ascBinaryPath"`
	LastSelectedProject string `json:"lastSelectedProject,omitempty"`
	Theme               string `json:"theme"`
}

type Store struct {
	path string
}

func DefaultPath() (string, error)
func NewStore(path string) *Store
func (s *Store) Load() (Settings, error)
func (s *Store) Save(next Settings) error
```

`DefaultPath` must resolve to `~/.asc-ipa-uploader/settings.json`.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/settings
```

Expected: pass.

## Task 3: Redaction Module

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/redact/redact.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/redact/redact_test.go`

- [ ] **Step 1: Write failing tests**

Tests must cover PEM blocks, Bearer tokens, JWT-shaped tokens, and `ASC_PRIVATE_KEY` assignments:

```go
func TestRedactSecrets(t *testing.T) {
	input := `ASC_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----
abc
-----END PRIVATE KEY-----"
Authorization: Bearer eyJhbGciOiJFUzI1NiJ9.abc.def
token=eyJhbGciOiJFUzI1NiJ9.abc.def`
	got := redact.Secrets(input)
	for _, leaked := range []string{"abc", "Bearer ey", "PRIVATE KEY-----"} {
		if strings.Contains(got, leaked) {
			t.Fatalf("redacted output leaked %q: %s", leaked, got)
		}
	}
	for _, want := range []string{"ASC_PRIVATE_KEY=\"[REDACTED]\"", "Authorization: Bearer [REDACTED]", "[JWT_REDACTED]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("redacted output missing %q: %s", want, got)
		}
	}
}
```

Run:

```bash
go test ./internal/redact
```

Expected: fail because package does not exist.

- [ ] **Step 2: Implement redaction**

Implement:

```go
package redact

func Secrets(input string) string
func MaskID(value string) string
```

`MaskID("6759231657")` returns `******1657`. Values with four or fewer characters return `****`.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/redact
```

Expected: pass.

## Task 4: Env File Parser And Writer

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/envfile/envfile.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/envfile/envfile_test.go`

- [ ] **Step 1: Write failing tests**

Tests:

- Parse managed fields from shell-style `KEY=value`.
- Preserve unknown fields.
- Support multi-line PEM private key.
- Write managed fields while preserving unknown fields.

Sample test fixture:

```go
const envText = `ASC_APP_ID="6759231657"
ASC_KEY_ID="A5XXXX"
ASC_ISSUER_ID="issuer-1"
ASC_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----
abc
-----END PRIVATE KEY-----"
HTTP_PROXY="http://127.0.0.1:8888"
`
```

Run:

```bash
go test ./internal/envfile
```

Expected: fail because package does not exist.

- [ ] **Step 2: Implement parser/writer**

Implement:

```go
package envfile

type Config struct {
	ASCConfigPath    string
	ASCKeyID         string
	ASCIssuerID      string
	ASCPrivateKey    string
	ASCAppID         string
	ASCBypassKeychain string
	ASCDefaultOutput string
	UnknownLines     []string
}

func Parse(data string) (Config, error)
func Render(existing Config, managed Config) string
func Load(path string) (Config, error)
func Save(path string, cfg Config) error
```

Render must output managed fields first, then unknown lines. Private key must be quoted and preserve newlines.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/envfile
```

Expected: pass.

## Task 5: IPA Scanner And Info.plist Parser

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/ipa/ipa.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/ipa/ipa_test.go`

- [ ] **Step 1: Write failing tests**

Tests:

- Recursively find `.ipa`.
- Ignore `.asc`, `.asc-uploader`, `logs`, `.git`, `node_modules`, `Pods`, `DerivedData`.
- Do not ignore `build`.
- Sort by modified time descending.
- Parse `CFBundleIdentifier`, `CFBundleShortVersionString`, `CFBundleVersion`.
- Reject symlink IPA for upload validation.

Run:

```bash
go test ./internal/ipa
```

Expected: fail because package does not exist.

- [ ] **Step 2: Implement scanner/parser**

Implement:

```go
package ipa

type Info struct {
	Path          string `json:"path"`
	RelativePath  string `json:"relativePath"`
	FileName      string `json:"fileName"`
	BundleID      string `json:"bundleId"`
	Version       string `json:"version"`
	BuildNumber   string `json:"buildNumber"`
	SizeBytes     int64  `json:"sizeBytes"`
	ModifiedAt    string `json:"modifiedAt"`
	ParseError    string `json:"parseError,omitempty"`
	IsSymlink     bool   `json:"isSymlink"`
}

func ScanProject(root string) ([]Info, error)
func ParseInfo(path string) (bundleID, version, buildNumber string, err error)
func ValidateForUpload(path string) error
```

Use `archive/zip` and `howett.net/plist`.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/ipa
```

Expected: pass.

## Task 6: Project Scanner, Permissions, History

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/permissions/permissions.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/permissions/permissions_test.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/history/history.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/history/history_test.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/project/project.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/project/project_test.go`

- [ ] **Step 1: Write failing tests**

Project tests must cover:

- Workspace directory scan.
- Files are ignored as projects.
- Missing `env` yields `unconfigured`.
- Broken env yields `config_error`.
- Valid env yields `untested`.
- Creating project writes `env`, `.asc/config.json`, `.asc-uploader`, and `logs`.

History tests must cover append and round-trip.

Permissions tests must cover safe mode detection on POSIX files.

- [ ] **Step 2: Implement modules**

Implement:

```go
package project

type Status string

const (
	StatusUnconfigured Status = "unconfigured"
	StatusConfigError  Status = "config_error"
	StatusUntested     Status = "untested"
	StatusAuthPassed   Status = "auth_passed"
)

type Project struct {
	Name             string `json:"name"`
	Path             string `json:"path"`
	Status           Status `json:"status"`
	AppIDMasked      string `json:"appIdMasked,omitempty"`
	KeyIDMasked      string `json:"keyIdMasked,omitempty"`
	ConfigError      string `json:"configError,omitempty"`
	PermissionStatus string `json:"permissionStatus"`
}

func ScanWorkspace(root string) ([]Project, error)
func CreateOrUpdate(root, name string, cfg envfile.Config) (Project, error)
```

Implement `history.Record`, `history.Append`, `history.Load`.

Implement `permissions.CheckProject` and `permissions.FixProject`.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/permissions ./internal/history ./internal/project
```

Expected: pass.

## Task 7: asc Runner And Cancellation

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/ascbin/runner.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/ascbin/runner_test.go`

- [ ] **Step 1: Write failing tests**

Tests must use a temporary fake executable shell script and cover:

- `Version` captures stdout.
- `RunJSON` passes env vars without exposing private key in returned log.
- `RunStreaming` emits redacted lines.
- `Cancel` terminates long-running process and returns canceled status.

- [ ] **Step 2: Implement runner**

Implement:

```go
package ascbin

type Env struct {
	Home          string
	ASCConfigPath string
	ASCKeyID      string
	ASCIssuerID   string
	ASCPrivateKey string
	ASCAppID      string
}

type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
	Log      string
}

type Runner struct {
	BinaryPath string
}

func (r Runner) Version(ctx context.Context) (string, error)
func (r Runner) AuthStatus(ctx context.Context, env Env) (Result, error)
func (r Runner) AppView(ctx context.Context, env Env) (Result, error)
func (r Runner) UploadsList(ctx context.Context, env Env) (Result, error)
func (r Runner) Upload(ctx context.Context, env Env, ipaPath, version, buildNumber string, onLine func(string)) (Result, error)
```

Upload must call `builds upload --app "$ASC_APP_ID" --ipa "$IPA" --output json`, adding version/build flags only when provided.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/ascbin
```

Expected: pass.

## Task 8: Application Service And Wails Bindings

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/appsvc/service.go`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/internal/appsvc/service_test.go`
- Modify: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/app.go`

- [ ] **Step 1: Write service tests**

Cover:

- First-run state when settings missing.
- Save settings validates workspace.
- Scan projects delegates to project scanner.
- Scan IPAs delegates to IPA scanner.
- Validate upload blocks when auth not passed.
- Validate upload blocks when Bundle ID mismatch.
- Upload records success/failure/canceled history with redacted log path.

- [ ] **Step 2: Implement service**

Expose Wails methods:

```go
func (a *App) Bootstrap() (appsvc.BootstrapData, error)
func (a *App) SaveSettings(settings.Settings) (settings.Settings, error)
func (a *App) ScanProjects() ([]project.Project, error)
func (a *App) SaveProject(projectName string, cfg envfile.Config) (project.Project, error)
func (a *App) ScanIPAs(projectName string) ([]ipa.Info, error)
func (a *App) TestAuth(projectName string) (appsvc.AuthResult, error)
func (a *App) ListUploads(projectName string) (appsvc.UploadRecordsResult, error)
func (a *App) StartUpload(req appsvc.UploadRequest) (appsvc.UploadStartResult, error)
func (a *App) CancelUpload() error
func (a *App) LoadHistory(projectName string) ([]history.Record, error)
func (a *App) RevealPath(path string) error
func (a *App) CopyText(text string) error
```

Keep only one active upload at a time.

- [ ] **Step 3: Verify**

Run:

```bash
go test ./internal/appsvc ./...
```

Expected: pass.

## Task 9: Frontend Workbench UI

**Files:**
- Create or modify files under `/Users/Lin/project/app_store_connect/asc-ipa-uploader/frontend/src/`

- [ ] **Step 1: Define frontend types and API wrapper**

Create `/frontend/src/types.ts` matching Wails JSON shapes:

```ts
export type ProjectStatus = "unconfigured" | "config_error" | "untested" | "auth_passed" | "auth_failed" | "app_inaccessible";
export interface Project { name: string; path: string; status: ProjectStatus; appIdMasked?: string; keyIdMasked?: string; configError?: string; permissionStatus: string; }
export interface IPAInfo { path: string; relativePath: string; fileName: string; bundleId: string; version: string; buildNumber: string; sizeBytes: number; modifiedAt: string; parseError?: string; isSymlink: boolean; }
```

Create `/frontend/src/api.ts` wrapping Wails calls.

- [ ] **Step 2: Build Codex-style shell**

Implement:

- `FirstRunView`
- `ProjectSidebar`
- `ProjectHeader`
- `UploadTab`
- `ConfigTab`
- `HistoryTab`
- `LogsTab`
- `SettingsView`
- `ConfirmUploadModal`

Use dark UI in `styles.css`.

- [ ] **Step 3: Frontend tests**

Add Vitest tests for:

- First-run view when no workspace.
- IPA table filters by file name and relative path.
- Upload button disabled when auth not passed.
- Bundle ID mismatch message displays.
- Confirm modal shows App ID, IPA Bundle ID, version, build.

Run:

```bash
cd frontend
npm test -- --run
```

Expected: pass.

## Task 10: End-To-End Local Smoke With Fake asc

**Files:**
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/scripts/fake_asc.sh`
- Create: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/testdata/workspace/`
- Modify: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/docs/verification.md`
- Modify: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/scripts/acceptance_simulator.sh`

- [ ] **Step 1: Create fake asc**

`scripts/fake_asc.sh` must support:

```bash
--version
auth status --validate
apps view --id APP_ID --output json
builds uploads list --app APP_ID --output json
builds upload --app APP_ID --ipa IPA --output json
```

It must output deterministic JSON and never require network.

- [ ] **Step 2: Create local acceptance script**

Update `scripts/acceptance_simulator.sh` to:

```bash
#!/usr/bin/env bash
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"
go test ./...
cd frontend
npm test -- --run
npm run build
```

- [ ] **Step 3: Update verification docs**

Document:

```bash
./init.sh
VERIFY_MODE=test ./init.sh
scripts/acceptance_simulator.sh
```

- [ ] **Step 4: Verify**

Run:

```bash
cd /Users/Lin/project/app_store_connect/asc-ipa-uploader
./init.sh
VERIFY_MODE=test ./init.sh
scripts/acceptance_simulator.sh
```

Expected: all exit 0.

## Task 11: Final Manual Run

**Files:**
- Modify: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/docs/coding-progress.md`
- Modify: `/Users/Lin/project/app_store_connect/asc-ipa-uploader/docs/feature_list.json`

- [ ] **Step 1: Start app locally**

Run:

```bash
cd /Users/Lin/project/app_store_connect/asc-ipa-uploader
wails dev
```

Expected:

- Window opens.
- First-run setup appears if settings are missing.
- User can choose workspace root.
- Main UI shows project sidebar.

- [ ] **Step 2: Manual fake-workspace smoke**

With a workspace using `scripts/fake_asc.sh`:

- Add or edit project config.
- Test auth.
- Refresh IPA list.
- Select IPA.
- Confirm upload.
- See live redacted log.
- See history record.
- List uploads.

- [ ] **Step 3: Update status**

Update `docs/feature_list.json`:

```json
"status": "passing"
```

Only do this after `./init.sh`, `VERIFY_MODE=test ./init.sh`, `scripts/acceptance_simulator.sh`, and manual Wails smoke have passed.

Update `docs/coding-progress.md` with exact commands and outcome summaries.

## Self-Review Checklist

- Spec coverage: plan covers first-run settings, project scanning, env parsing, permissions, IPA parsing, auth, App info, Bundle ID gate, upload, cancellation, logs, history, upload records, UI, and verification.
- Placeholder scan: no implementation step relies on unspecified behavior; every module has explicit interfaces and verification.
- Type consistency: backend JSON field names match frontend type names.
- Scope check: packaging `.app`, Keychain storage, proxy UI, file watching, drag/drop, processed builds, and Apple processing wait remain outside MVP.

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-05-09-asc-ipa-uploader-mvp.md`.

Two execution options:

1. **Subagent-Driven (recommended)** - dispatch a fresh subagent per task, review between tasks, fast iteration.
2. **Inline Execution** - execute tasks in this session using executing-plans, batch execution with checkpoints.

Before execution, resolve the local toolchain blocker: `go` and `wails` are not currently available on `PATH`.
