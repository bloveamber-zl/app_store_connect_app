# asc-ipa-uploader 工作流指南

这些文件用于让 agent 在多轮会话中保持同一个事实来源。开工先读状态，做事只改当前任务，收尾留下验证证据。

## 核心文件

1. `AGENTS.md`
   - 根指令文件，定义开工流程、工作规则、验证约定和收尾要求。
   - 每轮会话开始都要读。

2. `init.sh`
   - 统一启动与验证入口。
   - 默认执行轻量验证，不触发完整构建或发布。

3. `docs/verification.md`
   - 验证策略、自动验收判定、独立复核、模拟器验收和失败复测规则。
   - 需求完成前按这里选择验证命令并记录证据。

4. `docs/coding-progress.md`
   - 会话进度日志。
   - 记录当前已验证状态、运行过的命令、风险和下一步。

5. `docs/feature_list.json`
   - 功能状态的唯一事实来源。
   - 每个功能都要有状态、验证步骤和证据。

6. `docs/session-handoff.md`
   - 长会话或复杂任务的交接摘要。
   - 让下一轮能快速接上上下文。

## 标准命令

完整验证策略见 `docs/verification.md`。

```bash
# 基础验证
./init.sh

# 严格验证
VERIFY_MODE=analyze ./init.sh

# 测试
VERIFY_MODE=test ./init.sh

# 同步依赖后再验证
SYNC_DEPS=1 ./init.sh

# 启动应用或服务
RUN_START_COMMAND=1 ./init.sh

# 本地/模拟器验收
scripts/acceptance_simulator.sh
```

## 功能状态

- `not_started`：还没开始。
- `in_progress`：当前唯一正在做的任务。
- `blocked`：有已记录 blocker，暂时无法继续。
- `passing`：验证通过，证据已记录。

同一时间只能有一个功能处于 `in_progress`。

## 收尾要求

结束会话前至少更新：

- `docs/coding-progress.md`
- `docs/feature_list.json`

如果任务较长、上下文复杂，额外更新：

- `docs/session-handoff.md`

如果提交 Git，提交信息用中文，格式示例：

```text
feat: 实现用户可见功能

需求：说明用户请求或问题。
实现：说明核心改法。
验证：说明实际运行过的命令。
```
