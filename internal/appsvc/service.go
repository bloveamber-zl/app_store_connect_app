package appsvc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"asc-ipa-uploader/internal/ascbin"
	"asc-ipa-uploader/internal/envfile"
	"asc-ipa-uploader/internal/history"
	"asc-ipa-uploader/internal/ipa"
	"asc-ipa-uploader/internal/project"
	"asc-ipa-uploader/internal/redact"
	"asc-ipa-uploader/internal/settings"
)

type SettingsStore interface {
	Load() (settings.Settings, error)
	Save(settings.Settings) error
}

type Runner interface {
	Version(context.Context) (string, error)
	AuthStatus(context.Context, ascbin.Env) (ascbin.Result, error)
	AppView(context.Context, ascbin.Env) (ascbin.Result, error)
	UploadsList(context.Context, ascbin.Env) (ascbin.Result, error)
	Upload(context.Context, ascbin.Env, string, string, string, func(string)) (ascbin.Result, error)
}

type Options struct {
	SettingsStore SettingsStore
	Runner        Runner
}

type Service struct {
	settings SettingsStore
	runner   Runner

	mu        sync.Mutex
	auth      map[string]AuthResult
	cancelRun context.CancelFunc
}

type BootstrapData struct {
	FirstRun bool              `json:"firstRun"`
	Settings settings.Settings `json:"settings"`
	Projects []project.Project `json:"projects"`
}

type AuthResult struct {
	Status      string `json:"status"`
	AppName     string `json:"appName,omitempty"`
	AppIDMasked string `json:"appIdMasked,omitempty"`
	BundleID    string `json:"bundleId,omitempty"`
	Log         string `json:"log,omitempty"`
	Error       string `json:"error,omitempty"`
}

type ProjectConfig struct {
	ASCConfigPath     string   `json:"ascConfigPath,omitempty"`
	ASCKeyID          string   `json:"ascKeyID"`
	ASCIssuerID       string   `json:"ascIssuerID"`
	ASCPrivateKey     string   `json:"ascPrivateKey"`
	ASCAppID          string   `json:"ascAppID"`
	ASCBypassKeychain string   `json:"ascBypassKeychain,omitempty"`
	ASCDefaultOutput  string   `json:"ascDefaultOutput,omitempty"`
	UnknownLines      []string `json:"unknownLines,omitempty"`
	HasPrivateKey     bool     `json:"hasPrivateKey"`
}

type UploadRecordsResult struct {
	RawJSON string `json:"rawJson"`
	Log     string `json:"log"`
}

type UploadRequest struct {
	ProjectName string `json:"projectName"`
	IPAPath     string `json:"ipaPath"`
	Version     string `json:"version,omitempty"`
	BuildNumber string `json:"buildNumber,omitempty"`
}

type UploadStartResult struct {
	Status    string         `json:"status"`
	LogPath   string         `json:"logPath"`
	Log       string         `json:"log"`
	ASCResult ascbin.Result  `json:"ascResult"`
	History   history.Record `json:"history"`
}

func New(options Options) *Service {
	return &Service{
		settings: options.SettingsStore,
		runner:   options.Runner,
		auth:     map[string]AuthResult{},
	}
}

func NewASCRunner(binaryPath string) Runner {
	return ascbin.Runner{BinaryPath: binaryPath}
}

func (s *Service) Bootstrap() (BootstrapData, error) {
	cfg, err := s.loadSettings()
	if err != nil {
		return BootstrapData{}, err
	}
	out := BootstrapData{Settings: cfg}
	if cfg.WorkspaceRoot == "" || !isReadableDir(cfg.WorkspaceRoot) {
		out.FirstRun = true
		return out, nil
	}
	projects, err := project.ScanWorkspace(cfg.WorkspaceRoot)
	if err != nil {
		return BootstrapData{}, err
	}
	out.Projects = projects
	return out, nil
}

func (s *Service) SaveSettings(next settings.Settings) (settings.Settings, error) {
	if !isReadableDir(next.WorkspaceRoot) {
		return settings.Settings{}, fmt.Errorf("工作区根目录不可读: %s", next.WorkspaceRoot)
	}
	if strings.TrimSpace(next.ASCBinaryPath) == "" {
		next.ASCBinaryPath = filepath.Join(next.WorkspaceRoot, "asc_macos_arm64")
	} else if !isExecutableFile(next.ASCBinaryPath) {
		return settings.Settings{}, fmt.Errorf("asc 二进制路径必须是可执行文件: %s", next.ASCBinaryPath)
	}
	if s.settings == nil {
		return settings.Settings{}, errors.New("settings store is not configured")
	}
	if err := s.settings.Save(next); err != nil {
		return settings.Settings{}, err
	}
	return s.settings.Load()
}

func (s *Service) ScanProjects() ([]project.Project, error) {
	cfg, err := s.loadSettings()
	if err != nil {
		return nil, err
	}
	return project.ScanWorkspace(cfg.WorkspaceRoot)
}

func (s *Service) LoadProjectConfig(projectName string) (ProjectConfig, error) {
	projectPath, err := s.projectPath(projectName)
	if err != nil {
		return ProjectConfig{}, err
	}
	cfg, err := envfile.Load(filepath.Join(projectPath, "env"))
	if err != nil {
		return ProjectConfig{}, err
	}
	return ProjectConfig{
		ASCConfigPath:     cfg.ASCConfigPath,
		ASCKeyID:          cfg.ASCKeyID,
		ASCIssuerID:       cfg.ASCIssuerID,
		ASCPrivateKey:     "",
		ASCAppID:          cfg.ASCAppID,
		ASCBypassKeychain: cfg.ASCBypassKeychain,
		ASCDefaultOutput:  cfg.ASCDefaultOutput,
		UnknownLines:      cfg.UnknownLines,
		HasPrivateKey:     strings.TrimSpace(cfg.ASCPrivateKey) != "",
	}, nil
}

func (s *Service) SaveProject(projectName string, cfg ProjectConfig) (project.Project, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return project.Project{}, err
	}
	projectPath := filepath.Join(settings.WorkspaceRoot, projectName)
	existing, existingErr := envfile.Load(filepath.Join(projectPath, "env"))
	if existingErr != nil && !os.IsNotExist(existingErr) {
		return project.Project{}, existingErr
	}
	next := envfile.Config{
		ASCConfigPath:     cfg.ASCConfigPath,
		ASCKeyID:          cfg.ASCKeyID,
		ASCIssuerID:       cfg.ASCIssuerID,
		ASCPrivateKey:     cfg.ASCPrivateKey,
		ASCAppID:          cfg.ASCAppID,
		ASCBypassKeychain: cfg.ASCBypassKeychain,
		ASCDefaultOutput:  cfg.ASCDefaultOutput,
		UnknownLines:      cfg.UnknownLines,
	}
	if strings.TrimSpace(next.ASCPrivateKey) == "" {
		next.ASCPrivateKey = existing.ASCPrivateKey
	}
	if len(next.UnknownLines) == 0 {
		next.UnknownLines = existing.UnknownLines
	}
	return project.CreateOrUpdate(settings.WorkspaceRoot, projectName, next)
}

func (s *Service) ScanIPAs(projectName string) ([]ipa.Info, error) {
	path, err := s.projectPath(projectName)
	if err != nil {
		return nil, err
	}
	return ipa.ScanProject(path)
}

func (s *Service) TestAuth(projectName string) (AuthResult, error) {
	env, err := s.projectEnv(projectName)
	if err != nil {
		return AuthResult{}, err
	}
	runner, err := s.activeRunner()
	if err != nil {
		return AuthResult{}, err
	}
	authResult, authErr := runner.AuthStatus(context.Background(), env)
	if authErr != nil || authResult.ExitCode != 0 {
		out := AuthResult{Status: "auth_failed", AppIDMasked: redact.MaskID(env.ASCAppID), Log: authResult.Log, Error: errorSummary(authErr, authResult)}
		s.rememberAuth(projectName, out)
		return out, nil
	}
	appResult, appErr := runner.AppView(context.Background(), env)
	if appErr != nil || appResult.ExitCode != 0 {
		out := AuthResult{Status: "app_inaccessible", AppIDMasked: redact.MaskID(env.ASCAppID), Log: authResult.Log + appResult.Log, Error: errorSummary(appErr, appResult)}
		s.rememberAuth(projectName, out)
		return out, nil
	}
	appName, bundleID := parseAppView(appResult.Stdout)
	out := AuthResult{
		Status:      "auth_passed",
		AppName:     appName,
		AppIDMasked: redact.MaskID(env.ASCAppID),
		BundleID:    bundleID,
		Log:         authResult.Log + appResult.Log,
	}
	s.rememberAuth(projectName, out)
	return out, nil
}

func (s *Service) ListUploads(projectName string) (UploadRecordsResult, error) {
	env, err := s.projectEnv(projectName)
	if err != nil {
		return UploadRecordsResult{}, err
	}
	runner, err := s.activeRunner()
	if err != nil {
		return UploadRecordsResult{}, err
	}
	result, runErr := runner.UploadsList(context.Background(), env)
	return UploadRecordsResult{RawJSON: result.Stdout, Log: result.Log}, runErr
}

func (s *Service) StartUpload(req UploadRequest) (UploadStartResult, error) {
	projectPath, err := s.projectPath(req.ProjectName)
	if err != nil {
		return UploadStartResult{}, err
	}
	env, err := s.projectEnv(req.ProjectName)
	if err != nil {
		return UploadStartResult{}, err
	}
	auth := s.authResult(req.ProjectName)
	if auth.Status != "auth_passed" {
		return UploadStartResult{}, errors.New("请先完成本次会话的认证测试")
	}
	if err := ipa.ValidateForUpload(req.IPAPath); err != nil {
		return UploadStartResult{}, err
	}
	bundleID, version, buildNumber, err := ipa.ParseInfo(req.IPAPath)
	if err != nil {
		return UploadStartResult{}, err
	}
	version = firstNonEmpty(req.Version, version)
	buildNumber = firstNonEmpty(req.BuildNumber, buildNumber)
	if strings.TrimSpace(version) == "" || strings.TrimSpace(buildNumber) == "" {
		return UploadStartResult{}, errors.New("IPA 版本号和 Build Number 必须可用")
	}
	if bundleID != "" && auth.BundleID != "" && bundleID != auth.BundleID {
		return UploadStartResult{}, fmt.Errorf("IPA Bundle ID 与当前 App 不一致，禁止上传。IPA: %s App: %s", bundleID, auth.BundleID)
	}
	runner, err := s.activeRunner()
	if err != nil {
		return UploadStartResult{}, err
	}
	ctx, cancel, err := s.beginUpload()
	if err != nil {
		return UploadStartResult{}, err
	}
	defer s.endUpload()
	defer cancel()

	result, runErr := runner.Upload(ctx, env, req.IPAPath, version, buildNumber, nil)
	status := history.StatusSuccess
	if runErr != nil || result.ExitCode != 0 {
		status = history.StatusFailed
	}
	if ascbin.IsCanceled(runErr) {
		status = history.StatusCanceled
	}
	logPath, writeErr := writeUploadLog(projectPath, result.Log)
	if writeErr != nil {
		return UploadStartResult{}, writeErr
	}
	record := history.Record{
		ProjectName:  req.ProjectName,
		AppIDMasked:  redact.MaskID(env.ASCAppID),
		IPAFileName:  filepath.Base(req.IPAPath),
		IPAVersion:   version,
		IPABuild:     buildNumber,
		Status:       status,
		LogPath:      logPath,
		ASCExitCode:  result.ExitCode,
		ErrorSummary: errorSummary(runErr, result),
	}
	if err := history.Append(historyPath(projectPath), record); err != nil {
		return UploadStartResult{}, err
	}
	out := UploadStartResult{Status: status, LogPath: logPath, Log: result.Log, ASCResult: result, History: record}
	if status == history.StatusSuccess {
		return out, nil
	}
	return out, runErr
}

func (s *Service) CancelUpload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancelRun == nil {
		return nil
	}
	s.cancelRun()
	return nil
}

func (s *Service) LoadHistory(projectName string) ([]history.Record, error) {
	projectPath, err := s.projectPath(projectName)
	if err != nil {
		return nil, err
	}
	return history.Load(historyPath(projectPath))
}

func (s *Service) activeRunner() (Runner, error) {
	if s.runner != nil {
		return s.runner, nil
	}
	cfg, err := s.loadSettings()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.ASCBinaryPath) == "" {
		return nil, errors.New("asc 二进制路径未设置")
	}
	if !isExecutableFile(cfg.ASCBinaryPath) {
		return nil, fmt.Errorf("asc 二进制路径必须是可执行文件: %s", cfg.ASCBinaryPath)
	}
	return ascbin.Runner{BinaryPath: cfg.ASCBinaryPath}, nil
}

func (s *Service) beginUpload() (context.Context, context.CancelFunc, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancelRun != nil {
		return nil, nil, errors.New("已有上传任务正在运行")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelRun = cancel
	return ctx, cancel, nil
}

func (s *Service) endUpload() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelRun = nil
}

func (s *Service) rememberAuth(projectName string, result AuthResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auth[projectName] = result
}

func (s *Service) authResult(projectName string) AuthResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.auth[projectName]
}

func (s *Service) projectEnv(projectName string) (ascbin.Env, error) {
	projectPath, err := s.projectPath(projectName)
	if err != nil {
		return ascbin.Env{}, err
	}
	cfg, err := envfile.Load(filepath.Join(projectPath, "env"))
	if err != nil {
		return ascbin.Env{}, err
	}
	return ascbin.Env{
		Home:          projectPath,
		ASCConfigPath: cfg.ASCConfigPath,
		ASCKeyID:      cfg.ASCKeyID,
		ASCIssuerID:   cfg.ASCIssuerID,
		ASCPrivateKey: cfg.ASCPrivateKey,
		ASCAppID:      cfg.ASCAppID,
	}, nil
}

func (s *Service) projectPath(projectName string) (string, error) {
	if strings.TrimSpace(projectName) == "" || strings.ContainsAny(projectName, `/\:`) || projectName == "." || projectName == ".." {
		return "", fmt.Errorf("项目名无效: %q", projectName)
	}
	cfg, err := s.loadSettings()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg.WorkspaceRoot, projectName), nil
}

func (s *Service) loadSettings() (settings.Settings, error) {
	if s.settings == nil {
		return settings.Settings{}, errors.New("settings store is not configured")
	}
	return s.settings.Load()
}

func isReadableDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
}

func historyPath(projectPath string) string {
	return filepath.Join(projectPath, ".asc-uploader", "history.json")
}

func writeUploadLog(projectPath, log string) (string, error) {
	logDir := filepath.Join(projectPath, "logs")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(logDir, time.Now().Format("2006-01-02_15-04-05")+"_upload.log")
	return path, os.WriteFile(path, []byte(redact.Secrets(log)), 0o600)
}

func errorSummary(err error, result ascbin.Result) string {
	if err != nil {
		return redact.Secrets(err.Error())
	}
	if result.ExitCode != 0 {
		return redact.Secrets(strings.TrimSpace(result.Stderr))
	}
	return ""
}

func parseAppView(stdout string) (name, bundleID string) {
	var payload struct {
		Data struct {
			Attributes struct {
				Name     string `json:"name"`
				BundleID string `json:"bundleId"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		return "", ""
	}
	return payload.Data.Attributes.Name, payload.Data.Attributes.BundleID
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func RevealPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	return exec.Command("open", "-R", path).Run()
}
