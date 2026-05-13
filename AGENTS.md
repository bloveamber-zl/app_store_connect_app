# AGENTS.md

这个仓库面向长时运行的 coding agent 工作流。目标不是尽快产出代码，而是让每轮会话结束后，下一轮仍能只靠仓库文件无猜测地继续。

## 项目上下文

- 项目名称：`asc-ipa-uploader`
- 项目根目录：`/Users/Lin/project/app_store_connect/asc-ipa-uploader`
- 技术栈：Wails + Go + React/TypeScript
- 生成日期：`2026-05-09`

## 项目偏好

- 默认中文回复，言简意赅。
- 优先使用轻量验证，避免默认执行完整构建、签名、发布或高成本命令。
- 按需使用 Plan Mode 或 Subagent；只有任务可并行且边界清晰时才拆分。
- 若编码、修复、重构或评审，按需使用 `superpowers` 和项目适用的编码准则。
- 若提交 Git，提交信息用中文，并包含问题/需求描述、修复/实现思路或复现路径。常用前缀：`feat:`、`fix:`、`optimize:`、`docs:`、`chore:`。

## 开工流程

写代码前先做这些事：

1. 用 `pwd` 确认当前目录是 `/Users/Lin/project/app_store_connect/asc-ipa-uploader`。
2. 读取 `docs/coding-progress.md`，了解最新已验证状态和下一步。
3. 读取 `docs/feature_list.json`，选择优先级最高的未完成功能。
4. 用 `git status --short` 确认工作树，避免覆盖用户已有改动。
5. 用 `git log --oneline -5` 看最近提交。
6. 运行 `./init.sh` 做基础验证；纯文档小改可说明原因后跳过启动验证。
7. 开始新功能前，先在 `docs/feature_list.json` 登记任务，且同一时间只允许一个 `in_progress`。

如果基础验证一开始就失败，先修基础状态，或把失败记录为 blocker，不要在坏的起点上继续叠新功能。

## 工作规则

- 一次只做一个功能或一个明确修复。
- 不要因为“代码已经写了”就把功能标记为完成。
- 除非为了消除当前 blocker 的窄范围修复，否则不要扩大到其他功能。
- 实现过程中不要悄悄改弱验证规则。
- 优先依赖仓库里的持久化文件，而不是聊天记录。
- 不要还原或清理你没有制造的未提交改动。
- 会批量改写生成文件、格式化全仓或清理工作树的命令必须先说明风险，再按需执行。

## 验证入口

- 详细规则：`docs/verification.md`
- 标准入口：`./init.sh`
- 本地/模拟器验收入口：`scripts/acceptance_simulator.sh`
- 用户未说明如何测试时，按 `docs/verification.md` 自动判定验证项。
- 需求实现完成后，必须调用 `docs/verification.md` 对应验证模块执行测试或验收。
- 高风险需求完成后，按 `docs/verification.md` 进入独立复核门禁。
- 验证失败时不要标记 `passing`；按失败现象做最小修复后复测，直到通过或记录 blocker。

## 必需文件

- `docs/feature_list.json`：功能状态的唯一事实来源
- `docs/coding-progress.md`：会话进度和当前已验证状态
- `init.sh`：统一的启动与验证入口
- `docs/verification.md`：验证策略、验收判定、独立复核和失败复测规则
- `scripts/acceptance_simulator.sh`：本地/模拟器启动验收和手动辅助验收入口
- `docs/acceptance_simulator.md`：本地/模拟器验收使用说明
- `docs/session-handoff.md`：较长会话可选的交接摘要
- `docs/index.md`：工作流说明和文件职责

## 完成定义

一个功能只有在以下条件都满足时才算完成：

- 目标行为已经实现
- 要求的验证真的跑过
- 证据记录在 `docs/feature_list.json` 或 `docs/coding-progress.md`
- 仓库仍然能按标准启动路径重新开始工作

## 收尾

结束会话前：

1. 更新 `docs/coding-progress.md`
2. 更新 `docs/feature_list.json`
3. 记录仍未解决的风险或 blocker
4. 如本轮会话较长，更新 `docs/session-handoff.md`
5. 按需提交；提交信息必须是中文，且说明问题/需求和实现思路
6. 保证下一轮会话可以直接运行 `./init.sh`
