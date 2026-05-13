package main

import (
	"context"

	"asc-ipa-uploader/internal/appsvc"
	"asc-ipa-uploader/internal/history"
	"asc-ipa-uploader/internal/ipa"
	"asc-ipa-uploader/internal/project"
	"asc-ipa-uploader/internal/settings"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
	svc *appsvc.Service
}

// NewApp creates a new App application struct
func NewApp() *App {
	settingsPath, err := settings.DefaultPath()
	if err != nil {
		settingsPath = ".asc-ipa-uploader/settings.json"
	}
	return &App{
		svc: appsvc.New(appsvc.Options{
			SettingsStore: settings.NewStore(settingsPath),
		}),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) Bootstrap() (appsvc.BootstrapData, error) {
	return a.svc.Bootstrap()
}

func (a *App) SaveSettings(next settings.Settings) (settings.Settings, error) {
	return a.svc.SaveSettings(next)
}

func (a *App) ScanProjects() ([]project.Project, error) {
	return a.svc.ScanProjects()
}

func (a *App) LoadProjectConfig(projectName string) (appsvc.ProjectConfig, error) {
	return a.svc.LoadProjectConfig(projectName)
}

func (a *App) SaveProject(projectName string, cfg appsvc.ProjectConfig) (project.Project, error) {
	return a.svc.SaveProject(projectName, cfg)
}

func (a *App) ScanIPAs(projectName string) ([]ipa.Info, error) {
	return a.svc.ScanIPAs(projectName)
}

func (a *App) TestAuth(projectName string) (appsvc.AuthResult, error) {
	return a.svc.TestAuth(projectName)
}

func (a *App) ListUploads(projectName string) (appsvc.UploadRecordsResult, error) {
	return a.svc.ListUploads(projectName)
}

func (a *App) StartUpload(req appsvc.UploadRequest) (appsvc.UploadStartResult, error) {
	return a.svc.StartUpload(req)
}

func (a *App) CancelUpload() error {
	return a.svc.CancelUpload()
}

func (a *App) LoadHistory(projectName string) ([]history.Record, error) {
	return a.svc.LoadHistory(projectName)
}

func (a *App) RevealPath(path string) error {
	return appsvc.RevealPath(path)
}

func (a *App) CopyText(text string) error {
	runtime.ClipboardSetText(a.ctx, text)
	return nil
}
