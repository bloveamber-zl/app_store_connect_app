import React from "react";
import { afterEach, describe, expect, it } from "vitest";
import { act } from "react";
import { createRoot, Root } from "react-dom/client";
import App, { canUpload, filterIPAs } from "./App";
import type { BootstrapData, IPAInfo, Project } from "./types";

let savedProject: { name: string; config: unknown } | undefined;
let loadedProjectName = "";
let scanResponses: Record<string, IPAInfo[]> = {};
let uploadRequest: unknown;
let savedSettings: unknown;
let historyResponse = [
  {
    projectName: "clawmate",
    appIdMasked: "******1657",
    ipaFileName: "clawmate.ipa",
    ipaVersion: "1.2.3",
    ipaBuild: "42",
    status: "success",
    logPath: "/workspace/clawmate/logs/upload.log",
    ascExitCode: 0,
    errorSummary: "",
  },
];
let uploadResponse: unknown = {
  status: "success",
  logPath: "/workspace/clawmate/logs/upload.log",
  log: "upload ok\n",
  history: {
    projectName: "clawmate",
    appIdMasked: "******1657",
    ipaFileName: "clawmate.ipa",
    ipaVersion: "1.2.3",
    ipaBuild: "42",
    status: "success",
    logPath: "/workspace/clawmate/logs/upload.log",
    ascExitCode: 0,
    errorSummary: "",
  },
};
let authResponse: unknown = {
  status: "auth_passed",
  appName: "Clawmate",
  appIdMasked: "******1657",
  bundleId: "com.example.clawmate",
  log: "auth ok\n",
};

Object.defineProperty(window, "go", {
  configurable: true,
  value: {
    main: {
      App: {
        ScanIPAs: (name: string) => Promise.resolve(scanResponses[name] ?? []),
        LoadProjectConfig: (name: string) => {
          loadedProjectName = name;
          return Promise.resolve({
            ascAppID: "6759231657",
            ascKeyID: "KEY12345",
            ascIssuerID: "issuer-1",
            ascPrivateKey: "",
            hasPrivateKey: true,
            ascBypassKeychain: "1",
            ascDefaultOutput: "json",
          });
        },
        TestAuth: () => Promise.resolve(authResponse),
        StartUpload: (request: unknown) => {
          uploadRequest = request;
          return Promise.resolve(uploadResponse);
        },
        CancelUpload: () => Promise.resolve(),
        LoadHistory: () => Promise.resolve(historyResponse),
        SaveSettings: (settings: unknown) => {
          savedSettings = settings;
          return Promise.resolve(settings);
        },
        Bootstrap: () =>
          Promise.resolve({
            firstRun: false,
            settings: savedSettings as any,
            projects: [project],
          }),
        ScanProjects: () =>
          Promise.resolve([
            {
              name: "emptyapp",
              path: "/workspace/emptyapp",
              status: "untested",
              appIdMasked: "******3333",
              keyIdMasked: "******2222",
              permissionSummary: { status: "safe", items: [] },
            },
          ]),
        SaveProject: (name: string, config: unknown) => {
          savedProject = { name, config };
          return Promise.resolve({
            name,
            path: `/workspace/${name}`,
            status: "untested",
            appIdMasked: "******3333",
            keyIdMasked: "******2222",
            permissionSummary: { status: "safe", items: [] },
          });
        },
      },
    },
  },
});

const project: Project = {
  name: "clawmate",
  path: "/workspace/clawmate",
  status: "auth_passed",
  appIdMasked: "******1657",
  keyIdMasked: "******2345",
  permissionSummary: { status: "safe", items: [] },
};

const ipas: IPAInfo[] = [
  {
    path: "/workspace/clawmate/build/release/clawmate.ipa",
    relativePath: "build/release/clawmate.ipa",
    fileName: "clawmate.ipa",
    bundleId: "com.example.clawmate",
    version: "1.2.3",
    buildNumber: "42",
    sizeBytes: 180000000,
    modifiedAt: "2026-05-09T10:20:00Z",
    isSymlink: false,
  },
  {
    path: "/workspace/clawmate/archive/old.ipa",
    relativePath: "archive/old.ipa",
    fileName: "old.ipa",
    bundleId: "com.example.clawmate",
    version: "1.0.0",
    buildNumber: "12",
    sizeBytes: 120000000,
    modifiedAt: "2026-05-08T10:20:00Z",
    isSymlink: false,
  },
];

let currentRoot: Root | undefined;
let currentContainer: HTMLDivElement | undefined;

afterEach(() => {
  if (currentRoot) {
    act(() => currentRoot?.unmount());
  }
  currentRoot = undefined;
  currentContainer = undefined;
  savedProject = undefined;
  loadedProjectName = "";
  scanResponses = {};
  uploadRequest = undefined;
  savedSettings = undefined;
  historyResponse = [
    {
      projectName: "clawmate",
      appIdMasked: "******1657",
      ipaFileName: "clawmate.ipa",
      ipaVersion: "1.2.3",
      ipaBuild: "42",
      status: "success",
      logPath: "/workspace/clawmate/logs/upload.log",
      ascExitCode: 0,
      errorSummary: "",
    },
  ];
  uploadResponse = {
    status: "success",
    logPath: "/workspace/clawmate/logs/upload.log",
    log: "upload ok\n",
    history: {
      projectName: "clawmate",
      appIdMasked: "******1657",
      ipaFileName: "clawmate.ipa",
      ipaVersion: "1.2.3",
      ipaBuild: "42",
      status: "success",
      logPath: "/workspace/clawmate/logs/upload.log",
      ascExitCode: 0,
      errorSummary: "",
    },
  };
  authResponse = {
    status: "auth_passed",
    appName: "Clawmate",
    appIdMasked: "******1657",
    bundleId: "com.example.clawmate",
    log: "auth ok\n",
  };
});

describe("App shell", () => {
  it("shows first-run workspace setup when no workspace exists", () => {
    const container = renderApp(<App initialData={{ firstRun: true, settings: { theme: "codex-dark" }, projects: [] }} />);

    expect(text(container)).toContain("设置工作区根目录");
    expect(container.querySelector('input[aria-label="工作区根目录"]')).toBeTruthy();
  });

  it("filters IPA table by file name and relative path", () => {
    expect(filterIPAs(ipas, "release")).toHaveLength(1);
    expect(filterIPAs(ipas, "old.ipa")[0].fileName).toBe("old.ipa");
  });

  it("disables upload when auth has not passed", () => {
    const untested: Project = { ...project, status: "untested" };

    expect(canUpload(untested, ipas[0], "com.example.clawmate")).toBe(false);
  });

  it("shows bundle mismatch and blocks upload", () => {
    const container = renderWorkbench("com.example.other");
    clickText(container, "clawmate.ipa");

    expect(text(container)).toContain("IPA Bundle ID 与当前 App 不一致");
    const button = buttonByText(container, "确认上传");
    expect(button.disabled).toBe(true);
  });

  it("confirm modal shows app id, ipa bundle id, version and build", () => {
    const container = renderWorkbench("com.example.clawmate");
    clickText(container, "clawmate.ipa");
    act(() => buttonByText(container, "确认上传").click());

    const dialog = container.querySelector('[role="dialog"][aria-label="上传确认"]');
    expect(dialog).toBeTruthy();
    const dialogText = dialog?.textContent ?? "";
    expect(dialogText).toContain("******1657");
    expect(dialogText).toContain("com.example.clawmate");
    expect(dialogText).toContain("1.2.3");
    expect(dialogText).toContain("42");
  });

  it("switches the detail pane when selecting another project", async () => {
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [
        project,
        {
          name: "woomi",
          path: "/workspace/woomi",
          status: "untested",
          appIdMasked: "******9999",
          keyIdMasked: "******8888",
          permissionSummary: { status: "safe", items: [] },
        },
      ],
    };
    const container = renderApp(<App initialData={data} initialIPAs={ipas} initialAppBundleId="com.example.clawmate" />);

    clickText(container, "woomi");
    await act(async () => {
      await Promise.resolve();
    });

    expect((container.querySelector('[data-testid="project-header-title"]') as HTMLElement).textContent).toBe("woomi");
    expect((container.querySelector('[data-testid="project-header-path"]') as HTMLElement).textContent).toBe("/workspace/woomi");
    expect((container.querySelector('[data-testid="project-app-id"]') as HTMLElement).textContent).toContain("******9999");
    expect((container.querySelector('[data-testid="project-bundle-id"]') as HTMLElement).textContent).toContain("-");
    expect((container.querySelector('[data-testid="selected-ipa"]') as HTMLElement).textContent).toBe("未选择");
  });

  it("initializes an unconfigured project from the config tab", async () => {
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [
        {
          name: "emptyapp",
          path: "/workspace/emptyapp",
          status: "unconfigured",
          permissionSummary: { status: "missing", items: [] },
        },
      ],
    };
    const container = renderApp(<App initialData={data} />);

    clickText(container, "配置");
    changeInput(container, "App ID", "6759233333");
    changeInput(container, "Key ID", "KEY2222");
    changeInput(container, "Issuer ID", "issuer-1");
    changeInput(container, "Private Key", "-----BEGIN PRIVATE KEY-----\nsecret\n-----END PRIVATE KEY-----");
    await act(async () => {
      buttonByText(container, "保存配置").click();
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(savedProject?.name).toBe("emptyapp");
    expect(JSON.stringify(savedProject?.config)).toContain("6759233333");
    expect(text(container)).toContain("配置已保存");
    expect(text(container)).toContain("未测试");
  });

  it("imports private key content when a .p8 file is dropped", async () => {
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [
        {
          name: "emptyapp",
          path: "/workspace/emptyapp",
          status: "unconfigured",
          permissionSummary: { status: "missing", items: [] },
        },
      ],
    };
    const container = renderApp(<App initialData={data} />);
    const key = "-----BEGIN PRIVATE KEY-----\nfrom-file\n-----END PRIVATE KEY-----";

    clickText(container, "配置");
    changeInput(container, "App ID", "6759233333");
    changeInput(container, "Key ID", "KEY2222");
    changeInput(container, "Issuer ID", "issuer-1");
    await dropFile(container, "Private Key", new File([key], "AuthKey_KEY2222.p8", { type: "text/plain" }));

    expect((container.querySelector('[aria-label="Private Key"]') as HTMLTextAreaElement).value).toBe(key);
    await act(async () => {
      buttonByText(container, "保存配置").click();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(JSON.stringify(savedProject?.config)).toContain("from-file");
  });

  it("rejects dropped private key files that are not .p8", async () => {
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [
        {
          name: "emptyapp",
          path: "/workspace/emptyapp",
          status: "unconfigured",
          permissionSummary: { status: "missing", items: [] },
        },
      ],
    };
    const container = renderApp(<App initialData={data} />);

    clickText(container, "配置");
    await dropFile(container, "Private Key", new File(["bad"], "key.txt", { type: "text/plain" }));

    expect(text(container)).toContain("只支持拖入 .p8 文件");
  });

  it("loads existing config for editing without exposing private key", async () => {
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [{ ...project, status: "untested" }],
    };
    const container = renderApp(<App initialData={data} />);

    clickText(container, "配置");
    await act(async () => {
      await Promise.resolve();
    });

    expect(loadedProjectName).toBe("clawmate");
    expect((container.querySelector('[aria-label="App ID"]') as HTMLInputElement).value).toBe("6759231657");
    expect((container.querySelector('[aria-label="Key ID"]') as HTMLInputElement).value).toBe("KEY12345");
    expect((container.querySelector('[aria-label="Private Key"]') as HTMLTextAreaElement).value).toBe("");
    expect(text(container)).toContain("私钥已配置");

    changeInput(container, "App ID", "6759239999");
    await act(async () => {
      buttonByText(container, "保存配置").click();
      await Promise.resolve();
    });

    expect(JSON.stringify(savedProject?.config)).toContain("6759239999");
    expect(JSON.stringify(savedProject?.config)).toContain('"ascPrivateKey":""');
  });

  it("updates project details and status after auth succeeds", async () => {
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [{ ...project, status: "untested" }],
    };
    const container = renderApp(<App initialData={data} initialIPAs={ipas} />);

    clickText(container, "clawmate.ipa");
    await act(async () => {
      buttonByText(container, "测试认证").click();
      await Promise.resolve();
    });

    expect(text(container)).toContain("Clawmate");
    expect((container.querySelector('[data-testid="project-bundle-id"]') as HTMLElement).textContent).toContain("com.example.clawmate");
    expect(text(container)).toContain("认证通过");
    expect(buttonByText(container, "确认上传").disabled).toBe(false);
  });

  it("shows auth failure and keeps upload disabled", async () => {
    authResponse = {
      status: "auth_failed",
      appIdMasked: "******1657",
      log: "auth failed\n",
      error: "invalid issuer",
    };
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [{ ...project, status: "untested" }],
    };
    const container = renderApp(<App initialData={data} initialIPAs={ipas} />);

    await act(async () => {
      buttonByText(container, "测试认证").click();
      await Promise.resolve();
    });

    expect(text(container)).toContain("认证失败");
    expect(text(container)).toContain("invalid issuer");
    expect(buttonByText(container, "确认上传").disabled).toBe(true);
  });

  it("keeps IPA lists scoped to the selected project", async () => {
    const woomiIPA: IPAInfo = {
      path: "/workspace/woomi/build/woomi.ipa",
      relativePath: "build/woomi.ipa",
      fileName: "woomi.ipa",
      bundleId: "com.example.woomi",
      version: "2.0.0",
      buildNumber: "88",
      sizeBytes: 90000000,
      modifiedAt: "2026-05-10T10:20:00Z",
      isSymlink: false,
    };
    scanResponses = { clawmate: ipas, woomi: [woomiIPA] };
    const data: BootstrapData = {
      firstRun: false,
      settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
      projects: [
        project,
        {
          name: "woomi",
          path: "/workspace/woomi",
          status: "untested",
          permissionSummary: { status: "safe", items: [] },
        },
      ],
    };
    const container = renderApp(<App initialData={data} initialIPAs={ipas} />);

    expect(text(container)).toContain("clawmate.ipa");
    clickText(container, "woomi");
    await act(async () => {
      await Promise.resolve();
    });

    expect(text(container)).toContain("woomi.ipa");
    expect(text(container)).not.toContain("clawmate.ipa");

    clickText(container, "clawmate");
    await act(async () => {
      await Promise.resolve();
    });

    expect(text(container)).toContain("clawmate.ipa");
    expect(text(container)).not.toContain("woomi.ipa");
  });

  it("uploads the selected IPA and shows the upload result", async () => {
    const container = renderWorkbench("com.example.clawmate");
    clickText(container, "clawmate.ipa");
    act(() => buttonByText(container, "确认上传").click());
    await act(async () => {
      buttonByText(container, "确认上传").click();
      await Promise.resolve();
    });

    expect(JSON.stringify(uploadRequest)).toContain("clawmate.ipa");
    expect(text(container)).toContain("上传成功");
    expect(text(container)).toContain("/workspace/clawmate/logs/upload.log");
    expect(text(container)).toContain("upload ok");
  });

  it("shows failed upload summary", async () => {
    uploadResponse = {
      status: "failed",
      logPath: "/workspace/clawmate/logs/upload_failed.log",
      log: "upload failed\n",
      history: {
        projectName: "clawmate",
        appIdMasked: "******1657",
        ipaFileName: "clawmate.ipa",
        ipaVersion: "1.2.3",
        ipaBuild: "42",
        status: "failed",
        logPath: "/workspace/clawmate/logs/upload_failed.log",
        ascExitCode: 1,
        errorSummary: "invalid ipa",
      },
    };
    const container = renderWorkbench("com.example.clawmate");
    clickText(container, "clawmate.ipa");
    act(() => buttonByText(container, "确认上传").click());
    await act(async () => {
      buttonByText(container, "确认上传").click();
      await Promise.resolve();
    });

    expect(text(container)).toContain("上传失败");
    expect(text(container)).toContain("invalid ipa");
  });

  it("loads and displays local upload history", async () => {
    historyResponse = [
      {
        projectName: "clawmate",
        appIdMasked: "******1657",
        ipaFileName: "clawmate.ipa",
        ipaVersion: "1.2.3",
        ipaBuild: "42",
        status: "failed",
        logPath: "/workspace/clawmate/logs/upload_failed.log",
        ascExitCode: 1,
        errorSummary: "invalid ipa",
      },
    ];
    const container = renderWorkbench("com.example.clawmate");

    clickText(container, "历史");
    await act(async () => {
      await Promise.resolve();
    });

    expect(text(container)).toContain("clawmate.ipa");
    expect(text(container)).toContain("1.2.3");
    expect(text(container)).toContain("42");
    expect(text(container)).toContain("失败");
    expect(text(container)).toContain("invalid ipa");
    expect(text(container)).toContain("/workspace/clawmate/logs/upload_failed.log");
  });

  it("shows upload result details on the logs tab", async () => {
    const container = renderWorkbench("com.example.clawmate");
    clickText(container, "clawmate.ipa");
    act(() => buttonByText(container, "确认上传").click());
    await act(async () => {
      buttonByText(container, "确认上传").click();
      await Promise.resolve();
    });

    clickText(container, "日志");

    expect(text(container)).toContain("上传成功");
    expect(text(container)).toContain("/workspace/clawmate/logs/upload.log");
    expect(text(container)).toContain("upload ok");
  });

  it("saves workspace and asc binary path from settings tab", async () => {
    const container = renderWorkbench("com.example.clawmate");

    clickText(container, "设置");
    expect((container.querySelector('[aria-label="设置工作区根目录"]') as HTMLInputElement).placeholder).toBe(
      "/Volumes/bloveAmber/Users/Shared/ipa",
    );
    expect((container.querySelector('[aria-label="asc 二进制路径"]') as HTMLInputElement).placeholder).toBe(
      "/Volumes/bloveAmber/Users/Shared/ipa/asc_macos_arm64",
    );
    changeInput(container, "设置工作区根目录", "/Volumes/bloveAmber/Users/Shared/ipa");
    changeInput(container, "asc 二进制路径", "/Volumes/bloveAmber/Users/Shared/ipa/asc_macos_arm64");
    await act(async () => {
      buttonByText(container, "保存设置").click();
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(JSON.stringify(savedSettings)).toContain("/Volumes/bloveAmber/Users/Shared/ipa");
    expect(text(container)).toContain("设置已保存");
  });
});

function renderWorkbench(appBundleId: string): HTMLDivElement {
  const data: BootstrapData = {
    firstRun: false,
    settings: { workspaceRoot: "/workspace", ascBinaryPath: "/workspace/asc_macos_arm64", theme: "codex-dark" },
    projects: [project],
  };
  return renderApp(<App initialData={data} initialIPAs={ipas} initialAppBundleId={appBundleId} />);
}

function renderApp(node: React.ReactElement): HTMLDivElement {
  const container = document.createElement("div");
  document.body.appendChild(container);
  currentContainer = container;
  currentRoot = createRoot(container);
  act(() => currentRoot?.render(node));
  return container;
}

function text(container: HTMLElement): string {
  return container.textContent ?? "";
}

function clickText(container: HTMLElement, value: string): void {
  const match = Array.from(container.querySelectorAll("button, td, div, span")).find((item) => item.textContent === value);
  if (!match) {
    throw new Error(`No element with text ${value}`);
  }
  act(() => (match as HTMLElement).click());
}

function buttonByText(container: HTMLElement, value: string): HTMLButtonElement {
  const matches = Array.from(container.querySelectorAll("button")).filter((button) => button.textContent === value);
  const match = matches[matches.length - 1];
  if (!match) {
    throw new Error(`No button with text ${value}`);
  }
  return match as HTMLButtonElement;
}

function changeInput(container: HTMLElement, label: string, value: string): void {
  const input = container.querySelector(`[aria-label="${label}"]`) as HTMLInputElement | HTMLTextAreaElement | null;
  if (!input) {
    throw new Error(`No input with label ${label}`);
  }
  const setter = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(input), "value")?.set;
  act(() => {
    setter?.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
}

async function dropFile(container: HTMLElement, label: string, file: File): Promise<void> {
  const input = container.querySelector(`[aria-label="${label}"]`) as HTMLTextAreaElement | null;
  if (!input) {
    throw new Error(`No input with label ${label}`);
  }
  await act(async () => {
    const event = new Event("drop", { bubbles: true }) as Event & { dataTransfer: { files: File[] } };
    Object.defineProperty(event, "dataTransfer", { value: { files: [file] } });
    input.dispatchEvent(event);
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
}
