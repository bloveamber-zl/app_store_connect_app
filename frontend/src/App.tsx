import { useEffect, useMemo, useState } from "react";
import "./App.css";
import { api } from "./api";
import type { AuthResult, BootstrapData, EnvConfig, HistoryRecord, IPAInfo, Project, Settings, UploadResult } from "./types";

type Tab = "upload" | "config" | "history" | "logs" | "settings";

type AppProps = {
  initialData?: BootstrapData;
  initialIPAs?: IPAInfo[];
  initialAppBundleId?: string;
};

const emptySettings: Settings = { theme: "codex-dark" };

function App({ initialData, initialIPAs = [], initialAppBundleId = "" }: AppProps) {
  const [boot, setBoot] = useState<BootstrapData | undefined>(initialData);
  const [settingsDraft, setSettingsDraft] = useState<Settings>(initialData?.settings ?? emptySettings);
  const [selectedProjectName, setSelectedProjectName] = useState(initialData?.projects[0]?.name ?? "");
  const [projectQuery, setProjectQuery] = useState("");
  const [ipaQuery, setIpaQuery] = useState("");
  const [ipasByProject, setIPAsByProject] = useState<Record<string, IPAInfo[]>>(
    initialData?.projects[0]?.name ? { [initialData.projects[0].name]: initialIPAs } : {},
  );
  const [selectedIPAPath, setSelectedIPAPath] = useState("");
  const [tab, setTab] = useState<Tab>("upload");
  const initialAuth =
    initialAppBundleId && initialData?.projects[0]
      ? {
          [initialData.projects[0].name]: {
            status: "auth_passed" as const,
            appName: "Demo App",
            appIdMasked: initialData.projects[0].appIdMasked,
            bundleId: initialAppBundleId,
          },
        }
      : {};
  const [authByProject, setAuthByProject] = useState<Record<string, AuthResult>>(initialAuth);
  const [log, setLog] = useState("等待操作...\n");
  const [confirming, setConfirming] = useState(false);
  const [uploadResult, setUploadResult] = useState<UploadResult | undefined>();
  const [error, setError] = useState("");
  const [configDraft, setConfigDraft] = useState<EnvConfig>(emptyConfigDraft());
  const [configMessage, setConfigMessage] = useState("");
  const [settingsMessage, setSettingsMessage] = useState("");
  const [historyByProject, setHistoryByProject] = useState<Record<string, HistoryRecord[]>>({});

  useEffect(() => {
    if (initialData) return;
    api
      .bootstrap()
      .then((data) => {
        setBoot(data);
        setSettingsDraft(data.settings);
        setSelectedProjectName(data.projects[0]?.name ?? "");
      })
      .catch((err) => setError(String(err)));
  }, [initialData]);

  const projects = boot?.projects ?? [];
  const selectedProject = projects.find((item) => item.name === selectedProjectName) ?? projects[0];
  const auth = selectedProject ? authByProject[selectedProject.name] : undefined;
  const ipas = selectedProject ? ipasByProject[selectedProject.name] ?? [] : [];
  const selectedIPA = ipas.find((item) => item.path === selectedIPAPath);
  const visibleProjects = projects.filter((item) => item.name.toLowerCase().includes(projectQuery.toLowerCase()));
  const visibleIPAs = useMemo(() => filterIPAs(ipas, ipaQuery), [ipas, ipaQuery]);
  const appBundleId = auth?.bundleId ?? "";
  const mismatch = selectedIPA && appBundleId && selectedIPA.bundleId && selectedIPA.bundleId !== appBundleId;
  const uploadEnabled = canUpload(selectedProject, selectedIPA, appBundleId);

  useEffect(() => {
    if (!selectedProject || tab !== "config") return;
    if (selectedProject.status === "unconfigured") {
      setConfigDraft(emptyConfigDraft());
      setConfigMessage("");
      return;
    }
    api
      .loadProjectConfig(selectedProject.name)
      .then((cfg) => {
        setConfigDraft({
          ...cfg,
          ascPrivateKey: "",
          ascBypassKeychain: cfg.ascBypassKeychain || "1",
          ascDefaultOutput: cfg.ascDefaultOutput || "json",
        });
      })
      .catch((err) => setConfigMessage(String(err)));
  }, [selectedProject?.name, selectedProject?.status, tab]);

  useEffect(() => {
    if (!selectedProject || tab !== "history") return;
    api
      .loadHistory(selectedProject.name)
      .then((items) => setHistoryByProject((prev) => ({ ...prev, [selectedProject.name]: items })))
      .catch((err) => setLog((prev) => `${prev}${String(err)}\n`));
  }, [selectedProject?.name, tab]);

  if (!boot) {
    return <div className="app-loading">加载中...</div>;
  }

  if (boot.firstRun) {
    return (
      <main className="first-run">
        <section className="setup-panel">
          <p className="eyebrow">ASC IPA Uploader</p>
          <h1>设置工作区根目录</h1>
          <label>
            工作区根目录
            <input
              aria-label="工作区根目录"
              value={settingsDraft.workspaceRoot ?? ""}
              onChange={(event) => setSettingsDraft({ ...settingsDraft, workspaceRoot: event.target.value })}
              placeholder="/Volumes/bloveAmber/Users/Shared/ipa"
            />
          </label>
          <button className="primary" onClick={() => saveSettings(settingsDraft)}>
            保存并进入
          </button>
          {error && <p className="error-line">{error}</p>}
        </section>
      </main>
    );
  }

  return (
    <main className="workbench">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark">ASC</span>
          <span>IPA Uploader</span>
        </div>
        <input
          className="search"
          aria-label="搜索项目"
          value={projectQuery}
          onChange={(event) => setProjectQuery(event.target.value)}
          placeholder="搜索项目"
        />
        <div className="project-list">
          {visibleProjects.map((item) => (
            <button
              key={item.name}
              className={`project-item ${item.name === selectedProject?.name ? "active" : ""}`}
              onClick={() => {
                selectProject(item.name, setSelectedProjectName, setSelectedIPAPath, setIpaQuery);
                refreshIPAsForProject(item.name);
              }}
            >
              <span>{item.name}</span>
              <StatusChip status={item.status} />
            </button>
          ))}
        </div>
      </aside>

      <section className="main-area">
        <header className="project-header">
          <div>
            <p className="eyebrow" data-testid="project-header-path">
              {selectedProject?.path ?? "未选择项目"}
            </p>
            <h1 data-testid="project-header-title">{selectedProject?.name ?? "选择项目"}</h1>
            <div className="meta-row">
              <span>App：{auth?.appName ?? "未认证"}</span>
              <span data-testid="project-app-id">App ID：{auth?.appIdMasked ?? selectedProject?.appIdMasked ?? "-"}</span>
              <span data-testid="project-bundle-id">Bundle ID：{appBundleId || "-"}</span>
            </div>
          </div>
          <div className="header-actions">
            <button onClick={testAuth} disabled={!selectedProject}>
              测试认证
            </button>
            <button onClick={refreshIPAs} disabled={!selectedProject}>
              刷新IPA
            </button>
            <button onClick={() => setTab("settings")}>设置</button>
          </div>
        </header>

        <nav className="tabs" aria-label="项目功能">
          {[
            ["upload", "上传"],
            ["config", "配置"],
            ["history", "历史"],
            ["logs", "日志"],
            ["settings", "设置"],
          ].map(([key, label]) => (
            <button key={key} className={tab === key ? "active" : ""} onClick={() => setTab(key as Tab)}>
              {label}
            </button>
          ))}
        </nav>

        {tab === "upload" && (
          <section className="content-grid">
            <div className="table-panel">
              <div className="panel-toolbar">
                <h2>IPA 文件</h2>
                <input
                  className="search"
                  aria-label="搜索 IPA"
                  value={ipaQuery}
                  onChange={(event) => setIpaQuery(event.target.value)}
                  placeholder="按文件名或路径搜索"
                />
              </div>
              <table className="ipa-table">
                <thead>
                  <tr>
                    <th>文件名</th>
                    <th>相对路径</th>
                    <th>Bundle ID</th>
                    <th>版本号</th>
                    <th>Build</th>
                    <th>大小</th>
                    <th>修改时间</th>
                  </tr>
                </thead>
                <tbody>
                  {visibleIPAs.map((item) => (
                    <tr
                      key={item.path}
                      className={item.path === selectedIPAPath ? "selected" : ""}
                      onClick={() => setSelectedIPAPath(item.path)}
                    >
                      <td>
                        <button className="link-button" onClick={() => setSelectedIPAPath(item.path)}>
                          {item.fileName}
                        </button>
                      </td>
                      <td>{item.relativePath}</td>
                      <td>{item.bundleId || "无法解析"}</td>
                      <td>{item.version || "无法解析"}</td>
                      <td>{item.buildNumber || "无法解析"}</td>
                      <td>{formatBytes(item.sizeBytes)}</td>
                      <td>{formatDate(item.modifiedAt)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <aside className="upload-panel">
              <h2>上传状态</h2>
              <StatusChip status={selectedProject?.status ?? "unconfigured"} />
              {mismatch && <p className="error-line">IPA Bundle ID 与当前 App 不一致，禁止上传。</p>}
              <dl className="summary-list">
                <div>
                  <dt>选中 IPA</dt>
                  <dd data-testid="selected-ipa">{selectedIPA?.relativePath ?? "未选择"}</dd>
                </div>
                <div>
                  <dt>版本号</dt>
                  <dd>{selectedIPA?.version || "-"}</dd>
                </div>
                <div>
                  <dt>Build</dt>
                  <dd>{selectedIPA?.buildNumber || "-"}</dd>
                </div>
              </dl>
              <button className="primary" disabled={!uploadEnabled} onClick={() => setConfirming(true)}>
                确认上传
              </button>
              <button onClick={cancelUpload}>取消上传</button>
              {uploadResult && (
                <div className="upload-result">
                  <strong>{uploadStatusLabel(uploadResult.status)}</strong>
                  <span>{uploadResult.logPath}</span>
                  {uploadResult.history?.errorSummary && <span className="error-line">{uploadResult.history.errorSummary}</span>}
                </div>
              )}
              <pre className="log-view">{log}</pre>
            </aside>
          </section>
        )}

        {tab === "config" && selectedProject && (
          <ConfigPanel
            project={selectedProject}
            draft={configDraft}
            message={configMessage}
            onChange={setConfigDraft}
            onSave={saveProjectConfig}
          />
        )}
        {tab === "history" && <HistoryPanel records={selectedProject ? historyByProject[selectedProject.name] ?? [] : []} />}
        {tab === "logs" && <LogsPanel log={log} result={uploadResult} />}
        {tab === "settings" && (
          <SettingsPanel draft={settingsDraft} message={settingsMessage} onChange={setSettingsDraft} onSave={() => saveSettings(settingsDraft)} />
        )}
      </section>

      {confirming && selectedProject && selectedIPA && (
        <ConfirmUploadModal
          project={selectedProject}
          ipa={selectedIPA}
          appName={auth?.appName ?? "未认证"}
          appBundleId={appBundleId}
          onCancel={() => setConfirming(false)}
          onConfirm={startUpload}
        />
      )}
    </main>
  );

  function saveSettings(next: Settings) {
    setSettingsMessage("");
    api
      .saveSettings(next)
      .then(() => api.bootstrap())
      .then((data) => {
        setBoot(data);
        setSettingsDraft(data.settings);
        setSelectedProjectName(data.projects[0]?.name ?? "");
        setSettingsMessage("设置已保存");
      })
      .catch((err) => {
        setError(String(err));
        setSettingsMessage(String(err));
      });
  }

  function refreshIPAs() {
    if (!selectedProject) return;
    refreshIPAsForProject(selectedProject.name);
  }

  function refreshIPAsForProject(projectName: string) {
    setLog((prev) => `${prev}扫描 ${projectName} IPA...\n`);
    api
      .scanIPAs(projectName)
      .then((items) => {
        setIPAsByProject((prev) => ({ ...prev, [projectName]: items }));
        setLog((prev) => `${prev}已找到 ${items.length} 个 IPA\n`);
      })
      .catch((err) => setLog((prev) => `${prev}${String(err)}\n`));
  }

  function testAuth() {
    if (!selectedProject) return;
    api
      .testAuth(selectedProject.name)
      .then((result) => {
        setAuthByProject((prev) => ({ ...prev, [selectedProject.name]: result }));
        setBoot((prev) =>
          prev
            ? {
                ...prev,
                projects: prev.projects.map((item) =>
                  item.name === selectedProject.name
                    ? {
                        ...item,
                        status: result.status,
                        appIdMasked: result.appIdMasked || item.appIdMasked,
                      }
                    : item,
                ),
              }
            : prev,
        );
        setLog((prev) => `${prev}${result.log ?? ""}\n`);
        if (result.error) {
          setLog((prev) => `${prev}${result.error}\n`);
        }
      })
      .catch((err) => setLog((prev) => `${prev}${String(err)}\n`));
  }

  function startUpload() {
    if (!selectedProject || !selectedIPA) return;
    setConfirming(false);
    setUploadResult(undefined);
    api
      .startUpload({ projectName: selectedProject.name, ipaPath: selectedIPA.path })
      .then((result) => {
        setUploadResult(result);
        setLog((prev) => `${prev}${result.log ?? ""}\n${result.history?.errorSummary ?? ""}\n`);
      })
      .catch((err) => {
        setLog((prev) => `${prev}${String(err)}\n`);
      });
  }

  function cancelUpload() {
    api.cancelUpload().catch((err) => setLog((prev) => `${prev}${String(err)}\n`));
  }

  function saveProjectConfig() {
    if (!selectedProject) return;
    setConfigMessage("");
    api
      .saveProject(selectedProject.name, {
        ...configDraft,
        ascBypassKeychain: configDraft.ascBypassKeychain || "1",
        ascDefaultOutput: configDraft.ascDefaultOutput || "json",
      })
      .then((updatedProject) =>
        api
          .scanProjects()
          .then((nextProjects) => {
            const projects = replaceOrAppendProject(nextProjects, updatedProject);
            setBoot((prev) => (prev ? { ...prev, projects } : prev));
            setSelectedProjectName(updatedProject.name);
            setConfigMessage("配置已保存");
          })
          .catch(() => {
            setBoot((prev) => (prev ? { ...prev, projects: replaceOrAppendProject(prev.projects, updatedProject) } : prev));
            setSelectedProjectName(updatedProject.name);
            setConfigMessage("配置已保存");
          }),
      )
      .catch((err) => setConfigMessage(String(err)));
  }
}

function selectProject(
  projectName: string,
  setSelectedProjectName: (name: string) => void,
  setSelectedIPAPath: (path: string) => void,
  setIpaQuery: (query: string) => void,
) {
  setSelectedProjectName(projectName);
  setSelectedIPAPath("");
  setIpaQuery("");
}

function emptyConfigDraft(): EnvConfig {
  return {
    ascAppID: "",
    ascKeyID: "",
    ascIssuerID: "",
    ascPrivateKey: "",
    ascBypassKeychain: "1",
    ascDefaultOutput: "json",
  };
}

export function filterIPAs(items: IPAInfo[], query: string): IPAInfo[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return items;
  return items.filter((item) => `${item.fileName} ${item.relativePath}`.toLowerCase().includes(needle));
}

export function canUpload(project: Project | undefined, selectedIPA: IPAInfo | undefined, appBundleId: string): boolean {
  if (!project || !selectedIPA) return false;
  if (project.status !== "auth_passed") return false;
  if (!selectedIPA.version || !selectedIPA.buildNumber) return false;
  if (appBundleId && selectedIPA.bundleId && selectedIPA.bundleId !== appBundleId) return false;
  return true;
}

function replaceOrAppendProject(projects: Project[], updated: Project): Project[] {
  const found = projects.some((item) => item.name === updated.name);
  if (!found) return [...projects, updated];
  return projects.map((item) => (item.name === updated.name ? updated : item));
}

function uploadStatusLabel(status: UploadResult["status"]): string {
  if (status === "success") return "上传成功";
  if (status === "canceled") return "上传已取消";
  return "上传失败";
}

function HistoryPanel({ records }: { records: HistoryRecord[] }) {
  return (
    <section className="history-panel">
      <div className="panel-heading">
        <div>
          <h2>上传历史</h2>
          <p>本地脱敏记录</p>
        </div>
      </div>
      <table className="ipa-table">
        <thead>
          <tr>
            <th>IPA</th>
            <th>版本号</th>
            <th>Build</th>
            <th>状态</th>
            <th>错误摘要</th>
            <th>日志路径</th>
          </tr>
        </thead>
        <tbody>
          {records.map((record, index) => (
            <tr key={`${record.logPath}-${index}`}>
              <td>{record.ipaFileName}</td>
              <td>{record.ipaVersion}</td>
              <td>{record.ipaBuild}</td>
              <td>{historyStatusLabel(record.status)}</td>
              <td>{record.errorSummary || "-"}</td>
              <td>{record.logPath}</td>
            </tr>
          ))}
          {records.length === 0 && (
            <tr>
              <td colSpan={6}>暂无历史记录</td>
            </tr>
          )}
        </tbody>
      </table>
    </section>
  );
}

function LogsPanel({ log, result }: { log: string; result?: UploadResult }) {
  return (
    <section className="logs-panel">
      <div className="panel-heading">
        <div>
          <h2>日志</h2>
          <p>当前会话脱敏日志</p>
        </div>
      </div>
      {result && (
        <div className="upload-result">
          <strong>{uploadStatusLabel(result.status)}</strong>
          <span>{result.logPath}</span>
          {result.history?.errorSummary && <span className="error-line">{result.history.errorSummary}</span>}
        </div>
      )}
      <pre className="log-view wide">{log}</pre>
    </section>
  );
}

function SettingsPanel({
  draft,
  message,
  onChange,
  onSave,
}: {
  draft: Settings;
  message: string;
  onChange: (settings: Settings) => void;
  onSave: () => void;
}) {
  return (
    <section className="settings-panel">
      <div className="panel-heading">
        <div>
          <h2>设置</h2>
          <p>全局配置会保存到当前用户目录</p>
        </div>
      </div>
      <div className="config-grid">
        <label>
          工作区根目录
          <input
            aria-label="设置工作区根目录"
            value={draft.workspaceRoot ?? ""}
            onChange={(event) => onChange({ ...draft, workspaceRoot: event.target.value })}
            placeholder="/Volumes/bloveAmber/Users/Shared/ipa"
          />
        </label>
        <label>
          asc 二进制路径
          <input
            aria-label="asc 二进制路径"
            value={draft.ascBinaryPath ?? ""}
            onChange={(event) => onChange({ ...draft, ascBinaryPath: event.target.value })}
            placeholder="/Volumes/bloveAmber/Users/Shared/ipa/asc_macos_arm64"
          />
        </label>
      </div>
      <div className="config-actions">
        <button className="primary" onClick={onSave}>
          保存设置
        </button>
        {message && <span className={message === "设置已保存" ? "success-line" : "error-line"}>{message}</span>}
      </div>
    </section>
  );
}

function historyStatusLabel(status: HistoryRecord["status"]): string {
  if (status === "success") return "成功";
  if (status === "canceled") return "已取消";
  return "失败";
}

function ConfigPanel({
  project,
  draft,
  message,
  onChange,
  onSave,
}: {
  project: Project;
  draft: EnvConfig;
  message: string;
  onChange: (next: EnvConfig) => void;
  onSave: () => void;
}) {
  const valid = draft.ascAppID.trim() && draft.ascKeyID.trim() && draft.ascIssuerID.trim() && (draft.ascPrivateKey.trim() || draft.hasPrivateKey);
  return (
    <section className="config-panel">
      <div className="panel-heading">
        <div>
          <h2>项目配置</h2>
          <p>{project.status === "unconfigured" ? "填写后会初始化项目配置文件" : "更新当前项目配置"}</p>
        </div>
        <StatusChip status={project.status} />
      </div>
      <div className="config-grid">
        <label>
          App ID
          <input
            aria-label="App ID"
            value={draft.ascAppID}
            onChange={(event) => onChange({ ...draft, ascAppID: event.target.value })}
            placeholder="6759231657"
          />
        </label>
        <label>
          Key ID
          <input
            aria-label="Key ID"
            value={draft.ascKeyID}
            onChange={(event) => onChange({ ...draft, ascKeyID: event.target.value })}
            placeholder="ABC123DEF4"
          />
        </label>
        <label>
          Issuer ID
          <input
            aria-label="Issuer ID"
            value={draft.ascIssuerID}
            onChange={(event) => onChange({ ...draft, ascIssuerID: event.target.value })}
            placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
          />
        </label>
        <label>
          Private Key
          <textarea
            aria-label="Private Key"
            value={draft.ascPrivateKey}
            onChange={(event) => onChange({ ...draft, ascPrivateKey: event.target.value })}
            onDragOver={(event) => event.preventDefault()}
            onDrop={(event) => {
              event.preventDefault();
              const file = event.dataTransfer.files[0];
              if (!file) return;
              if (!file.name.toLowerCase().endsWith(".p8")) {
                onChange({ ...draft, privateKeyImportError: "只支持拖入 .p8 文件" } as EnvConfig);
                return;
              }
              readTextFile(file)
                .then((content) => onChange({ ...draft, ascPrivateKey: content, hasPrivateKey: true, privateKeyImportError: "" } as EnvConfig))
                .catch(() => onChange({ ...draft, privateKeyImportError: "读取 .p8 文件失败" } as EnvConfig));
            }}
            placeholder={"-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----"}
            rows={8}
          />
        </label>
        {(draft as EnvConfig & { privateKeyImportError?: string }).privateKeyImportError && (
          <p className="error-line">{(draft as EnvConfig & { privateKeyImportError?: string }).privateKeyImportError}</p>
        )}
        {draft.hasPrivateKey && !draft.ascPrivateKey && <p className="success-line">私钥已配置，留空保存会继续保留原私钥。</p>}
      </div>
      <div className="config-actions">
        <button className="primary" disabled={!valid} onClick={onSave}>
          保存配置
        </button>
        {message && <span className={message === "配置已保存" ? "success-line" : "error-line"}>{message}</span>}
      </div>
    </section>
  );
}

function readTextFile(file: File): Promise<string> {
  if (typeof file.text === "function") {
    return file.text();
  }
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result ?? ""));
    reader.onerror = () => reject(reader.error);
    reader.readAsText(file);
  });
}

function ConfirmUploadModal({
  project,
  ipa,
  appName,
  appBundleId,
  onCancel,
  onConfirm,
}: {
  project: Project;
  ipa: IPAInfo;
  appName: string;
  appBundleId: string;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  return (
    <div className="modal-backdrop">
      <section className="modal" role="dialog" aria-label="上传确认">
        <h2>上传确认</h2>
        <dl className="summary-list">
          <div>
            <dt>项目</dt>
            <dd>{project.name}</dd>
          </div>
          <div>
            <dt>App</dt>
            <dd>{appName}</dd>
          </div>
          <div>
            <dt>App ID</dt>
            <dd>{project.appIdMasked ?? "-"}</dd>
          </div>
          <div>
            <dt>App Bundle ID</dt>
            <dd>{appBundleId || "-"}</dd>
          </div>
          <div>
            <dt>IPA</dt>
            <dd>{ipa.relativePath}</dd>
          </div>
          <div>
            <dt>IPA Bundle ID</dt>
            <dd>{ipa.bundleId || "-"}</dd>
          </div>
          <div>
            <dt>版本号</dt>
            <dd>{ipa.version || "-"}</dd>
          </div>
          <div>
            <dt>Build</dt>
            <dd>{ipa.buildNumber || "-"}</dd>
          </div>
        </dl>
        <div className="modal-actions">
          <button onClick={onCancel}>取消</button>
          <button className="primary" onClick={onConfirm}>
            确认上传
          </button>
        </div>
      </section>
    </div>
  );
}

function StatusChip({ status }: { status: Project["status"] }) {
  const labels: Record<Project["status"], string> = {
    unconfigured: "未配置",
    config_error: "配置错误",
    untested: "未测试",
    auth_passed: "认证通过",
    auth_failed: "认证失败",
    app_inaccessible: "App不可访问",
  };
  return <span className={`status-chip ${status}`}>{labels[status]}</span>;
}

function Placeholder({ title, text }: { title: string; text: string }) {
  return (
    <section className="placeholder">
      <h2>{title}</h2>
      <p>{text}</p>
    </section>
  );
}

function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return "-";
  if (value < 1024 * 1024) return `${Math.round(value / 1024)} KB`;
  return `${Math.round(value / 1024 / 1024)} MB`;
}

function formatDate(value: string): string {
  if (!value) return "-";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

export default App;
