export type ProjectStatus =
  | "unconfigured"
  | "config_error"
  | "untested"
  | "auth_passed"
  | "auth_failed"
  | "app_inaccessible";

export type PermissionStatus = "safe" | "wide" | "missing" | "unknown";

export interface Settings {
  workspaceRoot?: string;
  ascBinaryPath?: string;
  lastSelectedProject?: string;
  theme: string;
}

export interface PermissionItem {
  path: string;
  mode: string;
  wanted: string;
  issue?: string;
}

export interface PermissionResult {
  status: PermissionStatus;
  items: PermissionItem[];
  error?: string;
}

export interface Project {
  name: string;
  path: string;
  status: ProjectStatus;
  appIdMasked?: string;
  keyIdMasked?: string;
  permissionSummary: PermissionResult;
  configError?: string;
}

export interface IPAInfo {
  path: string;
  relativePath: string;
  fileName: string;
  bundleId: string;
  version: string;
  buildNumber: string;
  sizeBytes: number;
  modifiedAt: string;
  parseError?: string;
  isSymlink: boolean;
}

export interface BootstrapData {
  firstRun: boolean;
  settings: Settings;
  projects: Project[];
}

export interface AuthResult {
  status: ProjectStatus;
  appName?: string;
  appIdMasked?: string;
  bundleId?: string;
  log?: string;
  error?: string;
}

export interface EnvConfig {
  ascConfigPath?: string;
  ascKeyID: string;
  ascIssuerID: string;
  ascPrivateKey: string;
  ascAppID: string;
  ascBypassKeychain?: string;
  ascDefaultOutput?: string;
  unknownLines?: string[];
  hasPrivateKey?: boolean;
  privateKeyImportError?: string;
}

export interface UploadRequest {
  projectName: string;
  ipaPath: string;
  version?: string;
  buildNumber?: string;
}

export interface UploadResult {
  status: "success" | "failed" | "canceled";
  logPath: string;
  log: string;
  history: HistoryRecord;
}

export interface HistoryRecord {
  projectName: string;
  appIdMasked: string;
  ipaFileName: string;
  ipaVersion: string;
  ipaBuild: string;
  status: "success" | "failed" | "canceled";
  logPath: string;
  ascExitCode: number;
  errorSummary: string;
}
