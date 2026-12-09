# uniTerm 功能修正开发基线

> 快照时间：2026-12-08 11:15（Asia/Shanghai）
> 用途：后续功能修正前先核对团队分工、技能、技术栈、项目边界与验证方式。

## 1. 当前项目状态

| 项 | 当前值 |
|---|---|
| 项目 | uniTerm，一体化多协议终端桌面应用 |
| 仓库路径 | `D:\MYWorkSpace\MyProjects\uniterm` |
| 当前分支 | `merge-upstream-v1.9.4` |
| HEAD | `95e4b0de feat: add encrypted password pool and extend cloud sync` |
| 工作区 | 29 个已跟踪文件修改，另有 3 个未跟踪文件；修正前需避免覆盖 |
| 最新基准标签 | `v1.9.4` |
| 许可证 | Apache-2.0 |

### 在途改动主题

- 加密账号密码池与终端即时代码建议。
- 云同步冲突处理与同步服务增强。
- 代理环境变量、会话与终端写入相关调整。
- 键盘快捷键、更新来源设置及国际化文案调整。
- 新增代理环境测试、同步合并测试和产品评审文档。

## 2. 技术栈

| 层级 | 技术 |
|---|---|
| 桌面框架 | Wails v3 beta.16 |
| 后端 | Go 1.26.2 |
| 前端 | Vue 3 + TypeScript + Pinia + Element Plus |
| 构建 | Vite 8、Wails Taskfile |
| 终端 | xterm.js 6 |
| 测试 | Go `testing`；Vitest 4；Vue TypeScript 类型检查 |
| 数据 | JSON 文件持久化；SQLite/rqlite 等数据库客户端能力（按业务模块） |
| 安全 | 主密码/系统钥匙串；AES-256-GCM；`enc:v1:` 加密字段 |
| AI | Anthropic Messages API 与 OpenAI Chat Completions API |
| 国际化 | 9 种 locale，JSON 文案文件 |

### 本地工具现状

- Node.js `v24.19.0`、npm `11.17.0` 可用。
- 已安装 Go 1.27.4 与 Wails CLI v3.0.0-beta.16。
- 开始实修前应先恢复 Go/Wails 工具链，至少保证后端测试、前端测试和类型检查可执行。

## 3. 架构边界

```text
main.go / app*.go        Wails 入口、服务注册与前端绑定
backend/session/         终端、SSH、代理、本地会话、协议会话
backend/store/           设置、连接、账号密码池、命令、技能等持久化
backend/credentials/     主密码、系统钥匙串与字段加解密
backend/sync/            加密云同步、冲突与合并
backend/database/        多数据库客户端
backend/container/       Docker/Podman/nerdctl/WSLC 能力
backend/k8s/             Kubernetes 能力
backend/update/          更新检查与下载
frontend/src/components/ Vue 页面与功能组件
frontend/src/composables/终端交互、补全、快捷键、连接启动
frontend/src/stores/     Pinia 状态与后端 API 调用
frontend/src/services/   Agent、LLM、终端写入、ZMODEM 等业务服务
frontend/src/types/      跨层 TypeScript 类型
frontend/wailsjs/        后端绑定生成物，不应手工维护签名
```

### 关键调用链

- 前端通过 `frontend/wailsjs` 调用根目录 `App` 导出方法。
- 根目录 `App` 在 `main.go` 中统一注册；新增后端能力后需重新生成绑定。
- 终端输出与输入分别经事件流和会话写入链路处理；密码注入类能力应优先留在后端。
- 设置、连接、密码池、同步数据由 `backend/store` 负责，敏感字段必须保持加密。

## 4. AI Agent 开发团队

| 角色 | 主要职责 | 交付物 |
|---|---|---|
| 任务协调 Agent | 复现、范围冻结、拆分任务、跟踪风险与最终验收 | 修正计划、变更说明、验收记录 |
| Go 后端 Agent | `App` 绑定、`backend/session|store|sync` 逻辑与单元测试 | 后端补丁、测试 |
| Vue 前端 Agent | 组件、Pinia、composable、交互与 i18n | 前端补丁、类型检查 |
| 安全与数据评审 Agent | 加密、明文生命周期、文件权限、同步冲突与日志泄漏审查 | 风险清单、审查结论 |
| 验证 Agent | 构建、单测、类型检查、关键手工回归 | 验证命令与结果 |

> 小范围修正由一个主 Agent 顺序承担多个角色；跨层或高风险修正再并行拆分。所有改动必须围绕已确认的复现路径，禁止顺手重构无关代码。

## 5. 适用 Skills

| Skill | 使用场景 | 使用阶段 |
|---|---|---|
| `karpathy-guidelines` | 防止过度设计，保持手术式修复，先定义可验证成功标准 | 全程 |
| `powershell-windows` | Windows 下的路径、命令、编码与进程操作 | 全程 |
| `frontend-dev-guidelines` | Vue/TypeScript 组件、状态、性能与测试 | 涉及前端时 |
| `computer-use` | 需要真实启动应用、复现 UI/终端交互或验证可见结果 | 复现与验收 |
| `planning-with-files` | 跨后端、前端、同步或安全的多步骤任务 | 复杂修正开始前 |
| `architecture` | 需要改变模块边界、数据流或长期方案时 | 设计阶段 |

不相关任务不强行使用文档、表格、演示、PDF 等格式类 Skills。

## 6. 修正工作流

1. 明确问题：现象、复现步骤、预期行为、影响平台与版本。
2. 定位调用链：前端入口 → store/service → Wails 绑定 → backend → 持久化/会话。
3. 冻结范围：列出预计修改文件；先确认不覆盖当前 29 个在途文件中的无关改动。
4. 最小实现：优先复用现有 store、加密、会话写入与错误处理范式。
5. 测试：先补能稳定复现的测试，再做修复；前端补 Vitest，后端补 Go 测试。
6. 验证：执行目标测试、相关全量测试、类型检查与构建；必要时启动应用做手工回归。
7. 文档：用户可见行为变化更新 CHANGELOG/对应指南；技术决策更新 `docs/ai` 或 `docs/dev`。
8. 收口：记录本次会话日志、风险、未验证项和后续建议。

## 7. 常用验证命令

```powershell
# 前端
Set-Location frontend
npm test
npm run typecheck
npm run build

# 后端（需先恢复 Go/Wails PATH）
Set-Location ..
go test ./...
wails3 generate bindings
wails3 build
```

## 8. 安全与兼容性红线

- 不把明文密码、主密码或解密后的凭据写入日志、异常信息、前端持久化状态。
- 不绕过 `backend/credentials` 的解锁状态；解密失败必须失败关闭。
- 不修改 Wails 生成绑定的签名代码；以重新生成结果为准。
- 不跨平台假设：Windows、macOS、Linux 平台实现分别检查。
- 不进行全仓库格式化或无关依赖升级。
- 不直接覆盖当前未提交改动；若同一文件必须修改，先审查其现有 diff。
- 用户可见文案需同步相关 locale；行为变化需评估文档和 CHANGELOG。

## 9. 本次修正入口

等待用户提供具体功能修正项后，在对应会话日志中补充：
- 问题描述与复现路径
- 根因
- 修改文件
- 测试/验证结果
- 剩余风险
