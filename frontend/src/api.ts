import type { AuthResult, BootstrapData, EnvConfig, HistoryRecord, IPAInfo, Project, Settings, UploadRequest, UploadResult } from "./types";

type WailsApp = {
  Bootstrap?: () => Promise<BootstrapData>;
  SaveSettings?: (settings: Settings) => Promise<Settings>;
  ScanProjects?: () => Promise<Project[]>;
  SaveProject?: (projectName: string, config: EnvConfig) => Promise<Project>;
  LoadProjectConfig?: (projectName: string) => Promise<EnvConfig>;
  ScanIPAs?: (projectName: string) => Promise<IPAInfo[]>;
  TestAuth?: (projectName: string) => Promise<AuthResult>;
  StartUpload?: (request: UploadRequest) => Promise<UploadResult>;
  CancelUpload?: () => Promise<void>;
  LoadHistory?: (projectName: string) => Promise<HistoryRecord[]>;
};

function app(): WailsApp {
  return ((window as unknown as { go?: { main?: { App?: WailsApp } } }).go?.main?.App ?? {}) as WailsApp;
}

function missing<T>(name: string): Promise<T> {
  return Promise.reject(new Error(`Wails method is not available: ${name}`));
}

export const api = {
  bootstrap: () => app().Bootstrap?.() ?? missing<BootstrapData>("Bootstrap"),
  saveSettings: (settings: Settings) => app().SaveSettings?.(settings) ?? missing<Settings>("SaveSettings"),
  scanProjects: () => app().ScanProjects?.() ?? missing<Project[]>("ScanProjects"),
  saveProject: (projectName: string, config: EnvConfig) =>
    app().SaveProject?.(projectName, config) ?? missing<Project>("SaveProject"),
  loadProjectConfig: (projectName: string) => app().LoadProjectConfig?.(projectName) ?? missing<EnvConfig>("LoadProjectConfig"),
  scanIPAs: (projectName: string) => app().ScanIPAs?.(projectName) ?? missing<IPAInfo[]>("ScanIPAs"),
  testAuth: (projectName: string) => app().TestAuth?.(projectName) ?? missing<AuthResult>("TestAuth"),
  startUpload: (request: UploadRequest) => app().StartUpload?.(request) ?? missing<UploadResult>("StartUpload"),
  cancelUpload: () => app().CancelUpload?.() ?? missing<void>("CancelUpload"),
  loadHistory: (projectName: string) => app().LoadHistory?.(projectName) ?? missing<HistoryRecord[]>("LoadHistory"),
};
