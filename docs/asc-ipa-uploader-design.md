# ASC IPA Uploader 设计文档

> 日期：2026-05-09  
> 项目路径：`/Users/Lin/project/app_store_connect/asc-ipa-uploader`  
> 技术栈：Wails + Go + React/TypeScript  
> 产品定位：团队内部 macOS 桌面上传工具

## 1. 目标

构建一个独立 macOS 桌面客户端，用可视化方式管理多个 App Store Connect 项目的 IPA 上传。客户端不直接调用 App Store Connect API，而是调用外部 `asc_macos_arm64` 二进制，复用现有 CLI 上传能力。

第一版目标是安全、明确、可排查：

- 选择工作区根目录
- 扫描项目目录
- 兼容已有 `env`
- 支持 UI 新增/编辑项目配置
- 递归展示项目下所有 `.ipa`
- 解析并展示 IPA Bundle ID、版本号、Build Number
- 上传前测试认证并读取 App 名称/Bundle ID
- 强校验 IPA Bundle ID 与 App Bundle ID 一致
- 手动选择 IPA 后二次确认上传
- 实时显示脱敏日志
- 支持中断当前上传
- 保存脱敏上传历史和脱敏日志文件

非目标：

- 不等待 Apple build processing
- 不提交审核
- 不上传备注到 Apple
- 不做用户登录/权限系统
- 不做代理配置 UI
- 不做项目删除、隐藏、拖拽 IPA、自动清理历史
- 不直接依赖 `App-Store-Connect-CLI/internal/*`

## 2. 用户与使用场景

用户是团队内部成员，主要在 macOS 上通过本机/外置盘目录管理多个项目的 IPA 包。

典型工作区：

```text
/Volumes/bloveAmber/Users/Shared/ipa/
├── asc_macos_arm64
├── clawmate/
│   ├── env
│   ├── .asc/config.json
│   ├── .asc-uploader/
│   ├── logs/
│   └── 任意多级目录/*.ipa
└── woomi/
    ├── env
    ├── .asc/config.json
    ├── .asc-uploader/
    ├── logs/
    └── 任意多级目录/*.ipa
```

用户把 IPA 放入项目目录后，在客户端点击刷新 IPA，手动选择目标 IPA，确认后上传。

## 3. 视觉风格

采用 Codex App inspired dark workbench：

- 深色工作台
- 左侧项目 sidebar
- 右侧项目详情与任务区
- 日志区域突出，使用等宽字体
- 信息密度高，减少装饰
- 状态标签克制：未配置、配置错误、未测试、认证通过、上传中、失败、取消
- 按钮文案直接：测试认证、刷新 IPA、确认上传、取消上传、复制日志
- 不做营销式 hero、不做大面积渐变、不做花哨卡片

## 4. 架构

### 4.1 前端

React/TypeScript 负责：

- 首次设置页
- 项目列表与搜索
- 项目详情
- 配置表单
- IPA 表格与搜索
- 上传确认弹窗
- 上传状态与实时日志
- 历史记录与日志查看
- 设置/关于页面

### 4.2 后端

Go/Wails 负责：

- 读写全局设置
- 扫描工作区和项目目录
- 解析与保存项目 `env`
- 创建/修复 `.asc/config.json`
- 检查和修复文件权限
- 递归扫描 `.ipa`
- 解析 IPA 内 `Payload/*.app/Info.plist`
- 调用外部 `asc` 二进制
- 管理上传子进程和取消
- stdout/stderr 脱敏
- 写脱敏日志和历史
- 调用 Finder 展示文件

### 4.3 外部依赖边界

客户端只调用外部 `asc` 二进制，不链接或 import CLI 主仓库的 internal 包。

默认 asc 路径：

```text
<workspaceRoot>/asc_macos_arm64
```

用户可在设置页修改。

## 5. 配置与存储

### 5.1 全局设置

路径：

```text
~/.asc-ipa-uploader/settings.json
```

内容不包含私钥：

```json
{
  "workspaceRoot": "/Volumes/bloveAmber/Users/Shared/ipa",
  "ascBinaryPath": "/Volumes/bloveAmber/Users/Shared/ipa/asc_macos_arm64",
  "lastSelectedProject": "clawmate",
  "theme": "codex-dark"
}
```

启动流程：

1. 读取全局设置
2. 如果没有设置或 `workspaceRoot` 不存在/不可读，进入首次设置页
3. 用户选择工作区根目录后保存设置
4. 自动尝试把 `ascBinaryPath` 设置为 `<workspaceRoot>/asc_macos_arm64`
5. 进入主界面并扫描项目

### 5.2 项目配置

每个项目一个目录。项目显示名第一版等于目录名。

项目配置文件：

```text
<project>/env
<project>/.asc/config.json
```

UI 管理字段：

```text
ASC_CONFIG_PATH
ASC_KEY_ID
ASC_ISSUER_ID
ASC_PRIVATE_KEY
ASC_APP_ID
ASC_BYPASS_KEYCHAIN
ASC_DEFAULT_OUTPUT
```

未知字段不在 UI 展示，保存时尽量原样保留，例如：

```text
HTTP_PROXY
HTTPS_PROXY
ASC_UPLOAD_TIMEOUT
ASC_DEBUG
```

`ASC_CONFIG_PATH` 固定写到：

```text
<project>/.asc/config.json
```

`.asc/config.json` 自动创建或修复为：

```json
{}
```

### 5.3 项目缓存

路径：

```text
<project>/.asc-uploader/project-cache.json
```

保存非敏感 App 信息：

```json
{
  "appName": "Clawmate",
  "appIdMasked": "******1234",
  "bundleId": "com.xxx.clawmate",
  "lastAuthCheckedAt": "2026-05-09T10:30:00+08:00",
  "lastAuthStatus": "passed"
}
```

启动时可以展示缓存，但上传前仍要求本次会话测试认证成功。

### 5.4 上传历史

路径：

```text
<project>/.asc-uploader/history.json
```

永久保留，不自动清理。

保存字段：

- 项目名
- App ID 后四位或脱敏 App ID
- App 名称
- App Bundle ID
- IPA 文件名
- IPA 绝对路径
- IPA 相对路径
- IPA Bundle ID
- IPA 版本号
- IPA Build Number
- IPA 大小
- IPA 修改时间
- 上传开始时间
- 上传结束时间
- 上传状态：success / failed / canceled
- asc 退出码
- 脱敏错误摘要
- 脱敏日志路径
- asc 版本

不保存：

- `ASC_PRIVATE_KEY`
- 完整 env
- JWT
- Authorization header
- 未脱敏日志

### 5.5 日志文件

路径：

```text
<project>/logs/YYYY-MM-DD_HH-mm-ss_upload.log
```

只写脱敏日志。失败时 UI 显示日志路径，可打开、复制。

脱敏内容包括：

- `ASC_PRIVATE_KEY`
- `-----BEGIN PRIVATE KEY-----...-----END PRIVATE KEY-----`
- `Authorization`
- `Bearer ...`
- JWT 样式 token
- 脱敏上传命令中的私钥

## 6. 项目扫描

工作区一级目录视为项目。文件如 `asc_macos_arm64` 被忽略。

项目状态：

- `未配置`：目录存在但没有 `env`
- `配置错误`：`env` 存在但解析失败
- `未测试`：配置完整但本次会话未测试认证
- `认证通过`：本次会话认证通过且 App 信息读取成功
- `认证失败`：认证命令失败
- `App 不可访问`：认证可用但 `ASC_APP_ID` 无法读取

左侧项目列表支持按目录名搜索。

提供：

- 刷新项目列表
- 新增项目
- 在 Finder 中显示项目

不提供：

- 删除项目
- 隐藏项目
- 批量导入项目

## 7. 新增与编辑项目

新增项目时用户直接输入目录名。

校验规则：

- 目录名不能为空
- 不允许 `/`、`\`、`:` 等危险字符
- 不允许 `.` 或 `..`
- 如果目录已存在，提示冲突

支持中英文、数字、空格、下划线、短横线。

配置页支持：

- 输入 App ID
- 输入 Key ID
- 输入 Issuer ID
- 粘贴 PEM 私钥
- 从 `.p8` 文件导入私钥内容

私钥默认不展示。修改私钥时重新粘贴或导入。

保存时：

- 写入/更新 `env`
- 创建/修复 `.asc/config.json`
- 创建 `.asc-uploader/`
- 创建 `logs/`
- 设置权限

如果原 `env` 格式异常，保存前提示：

```text
当前 env 格式异常，保存会重写受管理配置；未知字段可能无法完整保留。
```

## 8. 权限策略

建议权限：

```bash
chmod 700 <project>
chmod 700 <project>/.asc
chmod 600 <project>/env
chmod 600 <project>/.asc/config.json
```

UI 显示权限状态：

- 权限安全
- 权限过宽
- 权限未知

提供“修复权限”按钮。

如果外置盘或共享卷不支持 chmod，修复失败时：

- 显示失败原因
- 显示权限警告
- 不阻止上传

上传硬门槛仍然是认证、App 信息、IPA 校验。

## 9. 认证与 App 信息

项目详情提供“测试认证”按钮。

认证流程：

1. 使用项目 env 构建子进程环境
2. 执行 `asc auth status --validate`
3. 如果该命令支持 `--output json`，优先使用 JSON；否则只依赖退出码和脱敏 stdout/stderr
4. 认证通过后执行 App 信息查询：
   ```bash
   asc apps view --id "$ASC_APP_ID" --output json
   ```
5. 读取 App 名称和 Bundle ID
6. 更新项目缓存

如果认证失败或 App 不可访问，禁止上传。

上传前必须满足：

- 本次会话认证通过
- 已获取 App 名称
- 已获取 App Bundle ID

## 10. IPA 扫描与解析

项目上传页递归扫描项目目录下所有 `.ipa`。

默认忽略目录：

```text
.asc/
.asc-uploader/
logs/
.git/
node_modules/
Pods/
DerivedData/
```

不忽略 `build/`，因为很多 IPA 产物可能在 build 目录。

排序：

- 按修改时间倒序
- 不支持点击列排序

搜索：

- IPA 文件名
- 相对路径

表格列：

```text
选择 | 文件名 | 相对路径 | Bundle ID | 版本号 | Build | 大小 | 修改时间
```

Go 后端直接解析 IPA：

1. 将 `.ipa` 作为 zip 打开
2. 找 `Payload/*.app/Info.plist`
3. 读取：
   - `CFBundleIdentifier`
   - `CFBundleShortVersionString`
   - `CFBundleVersion`

如果 Bundle ID 解析失败，不单独阻止上传，但会显示 `无法解析`。

如果版本号或 Build Number 解析失败：

- 显示 `无法解析`
- 允许用户手动填写版本号和 Build Number
- 未补齐时禁止上传

不计算文件 hash。

选择 IPA 后不记住上次选择，下次进入项目需要重新选择。

## 11. 上传前校验

上传按钮只有在基础校验通过后可用。

强制校验：

- 工作区路径有效
- asc 路径存在、可执行
- `asc --version` 能运行
- 项目配置完整
- `ASC_CONFIG_PATH` 指向项目自己的 `.asc/config.json`
- `ASC_APP_ID` 非空
- `ASC_KEY_ID` 非空
- `ASC_ISSUER_ID` 非空
- `ASC_PRIVATE_KEY` 非空且看起来是 PEM private key
- 本次会话测试认证成功
- 已读取 App 名称和 App Bundle ID
- 已手动选择 IPA
- IPA 文件存在
- IPA 不是 symlink
- IPA 大小、修改时间可读
- IPA Bundle ID 与 App Bundle ID 一致
- 版本号和 Build Number 可用，或用户已手动补齐

Bundle ID 不一致时禁止上传：

```text
IPA Bundle ID 与当前 App 不一致，禁止上传。
IPA: com.xxx.test
App: com.xxx.production
```

上传前不额外检查选择后文件是否变化。

## 12. 上传确认

上传前必须弹出二次确认。

确认内容：

```text
项目：clawmate
App：Clawmate
App ID：******1234
App Bundle ID：com.xxx.clawmate
IPA：build/release/clawmate.ipa
IPA Bundle ID：com.xxx.clawmate
版本号：1.2.3
Build：26
大小：180 MB
修改时间：2026-05-09 10:20
```

如果权限未完全收紧，确认弹窗显示警告：

```text
当前项目权限未完全收紧，请确认该目录只有你能访问。
```

按钮：

- 取消
- 确认上传

## 13. 上传执行

同一时间只允许一个上传任务。

上传命令调用外部 asc：

```bash
asc builds upload --app "$ASC_APP_ID" --ipa "$IPA" --output json
```

如果用户手动补齐版本号和 Build Number：

```bash
asc builds upload --app "$ASC_APP_ID" --ipa "$IPA" --version "$VERSION" --build-number "$BUILD_NUMBER" --output json
```

执行方式：

- 不把私钥放命令行参数
- 通过子进程环境变量传递真实 `ASC_*`
- stdout/stderr 实时读取并脱敏显示
- 日志文件写入脱敏输出

上传状态：

- 待上传
- 上传中
- 成功
- 失败
- 已取消

上传中：

- 显示运行中状态
- 显示开始时间和已耗时
- 实时日志追加
- 按钮变成“取消上传”
- 不显示百分比

取消上传：

- 中断当前 `asc builds upload` 子进程
- 状态记为 canceled
- 写入历史和日志
- 不保证 Apple 侧没有留下未完成 upload 记录

上传完成即结束，不等待 Apple build processing。

## 14. 上传记录

项目详情提供“查看上传记录”按钮。

执行：

```bash
asc builds uploads list --app "$ASC_APP_ID" --output json
```

展示 asc 默认返回数量，不额外设置 `--limit`。

展示字段尽量包括：

- Upload ID
- 版本号
- Build Number
- 平台
- 状态
- 创建/上传时间

上传记录不缓存，不提供复制原始 JSON。

## 15. 历史与日志 UI

历史页展示本地脱敏历史：

- 项目
- App
- IPA
- Bundle ID
- 版本号
- Build
- 状态
- 开始/结束时间
- 耗时
- 错误摘要
- 日志路径

提供：

- 打开日志
- 复制日志
- 复制错误摘要
- 在 Finder 中显示日志

不提供：

- 删除历史
- 删除日志
- 自动清理

## 16. 复制与 Finder 操作

支持：

- 复制脱敏上传命令
- 复制 IPA 信息
- 在 Finder 中显示项目
- 在 Finder 中显示 IPA
- 在 Finder 中显示日志

复制 IPA 信息示例：

```text
项目：clawmate
App：Clawmate
App ID：******1234
IPA：build/release/clawmate.ipa
IPA Bundle ID：com.xxx.clawmate
版本号：1.2.3
Build：26
大小：180 MB
修改时间：2026-05-09 10:20
```

脱敏上传命令必须隐藏私钥、JWT、Authorization。

## 17. 设置与关于

设置页包含：

- 工作区根目录
- asc 二进制路径
- asc 版本
- 客户端版本
- 全局设置路径

不做：

- 代理设置
- 键盘快捷键
- 菜单栏/系统托盘
- 网络状态检测
- asc 最低版本判断

可以复制脱敏环境摘要：

```text
客户端版本：dev
工作区路径：/Volumes/...
asc 路径：/Volumes/.../asc_macos_arm64
asc 版本：...
配置路径：~/.asc-ipa-uploader/settings.json
```

## 18. 错误处理

第一版只展示错误和脱敏日志路径，不做复杂错误解释。

失败 UI：

```text
上传失败
原因摘要：builds upload: ...
日志文件：clawmate/logs/2026-05-09_10-30-22_upload.log
```

提供：

- 复制错误摘要
- 打开日志
- 复制日志

认证失败、App 不可访问、Bundle ID 不一致、配置缺失、IPA 缺失等硬门槛错误必须阻止上传，并给出明确修复方向。

## 19. 验收标准

第一版本地验收：

1. 首次打开没有设置时，显示工作区选择页。
2. 选择有效工作区后，保存 `~/.asc-ipa-uploader/settings.json`。
3. 扫描工作区一级目录为项目。
4. 没有 `env` 的目录显示未配置。
5. 有效 `env` 能解析出 App ID、Key ID、Issuer ID、私钥配置状态。
6. 配置页可新增/编辑项目，并生成 `env` 与 `.asc/config.json`。
7. 权限状态可显示，修复失败只警告不阻止。
8. 测试认证成功后显示 App 名称和 Bundle ID。
9. 测试认证失败或 App 不可访问时禁止上传。
10. IPA 页递归展示项目下所有 `.ipa`，按修改时间倒序。
11. IPA 表格显示 Bundle ID、版本号、Build、大小、修改时间。
12. IPA 搜索按文件名/相对路径过滤。
13. Bundle ID 不一致时禁止上传。
14. 手动选择 IPA 后弹出二次确认。
15. 确认后调用外部 asc 上传，输出 JSON。
16. 上传中实时显示脱敏日志。
17. 上传中可以取消。
18. 成功、失败、取消都会写入脱敏历史。
19. 失败时显示错误摘要和脱敏日志路径。
20. 查看上传记录实时调用 asc 并展示结果。
21. 复制命令、复制 IPA 信息、Finder 显示功能可用。
22. 任意 UI 和日志中不展示真实私钥/JWT/Authorization。

## 20. 后续可选增强

第一版之后再考虑：

- 打包 `.app`
- 自动文件监听
- 项目隐藏/归档
- 常见错误解释
- 普通 builds 列表
- 代理设置
- asc 最低版本检查
- 自动更新 asc
- Keychain 存储私钥
- 上传后等待 Apple processing
