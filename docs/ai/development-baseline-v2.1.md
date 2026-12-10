# uniTerm v2.1 开发基线（AI Agent 参照）

> 快照时间：2026-12-10（Asia/Shanghai）
> 用途：v2.1 新基线上的功能开发前，先核对团队分工、技能、技术栈、项目边界与验证方式。
> 上游基线：v2.1.0（commit 552b2c49），fork 仓库 https://github.com/christioner/uniterm-friendly.git。

## 1. 当前项目状态

| 项 | 当前值 |
|---|---|
| 项目 | uniTerm，一体化多协议终端桌面应用（Apache-2.0） |
| 工作区 | D:\MYWorkSpace\MyProjects\uniterm-v2.1（Git worktree） |
| 主分支 | codex/upstream-v2.1（GitHub 默认分支，跟踪 origin） |
| v1 备份 worktree | D:\MYWorkSpace\MyProjects\uniterm，分支 codex/fork-v1.9.4-backup（已推送） |
| 上游基线标签 | v2.1.0 |
| 绑定目录 | frontend/bindings/（Wails v3 生成的 .js 绑定，禁止手改） |

### 已重放的 fork 功能（按提交顺序）

1. 顶栏快速打开搜索（Ctrl+E、拼音搜索）
2. 加密密码池与终端密码注入（passwords.json，接入 v2.1 SyncableStore）
3. mstsc 自动登录（凭据管理器 TERMSRV/<host>、NLA、显示选项、rdpMode）
4. Git 云同步安全加固与版本恢复（attach 冲突保护、sync-state.json 基线、sync-backup/、历史恢复、禁止 force-push）
5. RustDesk 外部客户端（rustdesk 连接类型、本机 TOML 中继配置导入）
6. RustDesk 内嵌 rclient Web 模式（external|web 双模式）
7. i18n 文案修正（版本恢复/同步方向措辞）

## 2. 技术栈

| 层级 | 技术与版本 |
|---|---|
| 桌面框架 | Wails v3.0.0-beta.16 |
| 后端 | Go 1.27.4（windows/amd64） |
| 前端 | Vue 3.4 + TypeScript 5.3 + Pinia 2.1 + Element Plus 2.5 |
| 构建 | Vite 8、Wails Taskfile；Node.js v24.19.0 / npm 11 |
| 终端 | xterm.js 6（ys-ll 定制 tar 包）+ 官方 addons |
| RDP | @ys-ll/ironrdp-wasm 0.5.8（内嵌）/ mstsc（外部窗口） |
| 测试 | Go testing；Vitest 4.1.8；vue-tsc 类型检查（存在上游既有 lib target 报错，非本 fork 引入） |
| 数据 | JSON 文件持久化 + SyncableStore；SQLite 等数据库客户端按模块提供 |
| 安全 | 主密码/系统钥匙串；AES-256-GCM；enc:v1: 加密字段 |
| 国际化 | 11 个 locale（en、zh-CN、zh-TW、ja、ko、de、es、fr、ru、pt、vi），JSON 文案，缺 key 回退英文 |

## 3. 架构边界

```text
main.go / app.go          Wails 入口、App 服务方法与前端绑定（App 方法在根包）
backend/platform/         平台原生能力：RustDesk/mstsc 启动器、串口、控制台窗口等
backend/session/          终端、SSH、代理、本地/协议会话与 ConnectionConfig
backend/store/            设置、连接、密码池、命令等持久化（SyncableStore）
backend/credentials/      主密码、系统钥匙串与字段加解密
backend/sync/             加密云同步、冲突保护、备份与 Git 版本恢复
backend/database|container|k8s|netscan|...  各垂直业务模块
frontend/src/components/  Vue 页面与功能组件（ConnectionForm.vue 等）
frontend/src/composables/ 终端交互、补全、快捷键、连接启动（connectionLauncher.ts）
frontend/src/i18n/locales/ 11 个 locale JSON
frontend/bindings/        Wails v3 生成绑定，只通过重新生成更新
```

### 关键调用链（以 RustDesk 为例）

- 前端 ConnectionForm.vue 点“导入本机 RustDesk 设置” → 绑定 ReadLocalRustDeskConfig()
- App.ReadLocalRustDeskConfig()（app.go）→ platform.ReadLocalRustDeskConfig() 解析 %APPDATA%\RustDesk\config\RustDesk2.toml
- 保存连接后启动：App.LaunchRustDesk(ConnectionConfig) → platform.buildRustDeskArgs() → ShellExecuteW 调 rustdesk.exe
- 平台差异：*_windows.go 实现真实能力，rustdesk_other.go 给出非 Windows 报错占位

## 4. AI Agent 开发团队

| 角色 | 主要职责 | 交付物 |
|---|---|---|
| 任务协调 Agent | 范围冻结、任务拆分、风险跟踪与最终验收 | 计划、变更说明、验收记录 |
| Go 后端 Agent | App 绑定、backend/* 逻辑与 Go 单元测试 | 后端补丁、测试 |
| Vue 前端 Agent | 组件、Pinia、composable、交互与 i18n | 前端补丁、类型检查 |
| 安全与数据评审 Agent | 加密、明文生命周期、同步冲突、日志泄漏审查 | 风险清单、审查结论 |
| 验证 Agent | 构建、单测、类型检查、实机/手工回归 | 验证命令与结果 |

> 小范围改动由一个主 Agent 顺序承担多角色；跨层或高风险改动再并行拆分。禁止顺手重构无关代码。

## 5. 适用 Skills

| Skill | 使用场景 |
|---|---|
| karpathy-guidelines | 全程：手术式修改、先定义可验证成功标准、避免过度设计 |
| powershell-windows | 全程：Windows 路径、进程、JSON 与 UTF-8 无 BOM 编码处理 |
| frontend-dev-guidelines | Vue/TS 组件、状态、性能与测试 |
| architecture | 模块边界或数据流变更的设计决策 |
| planning-with-files | 跨后端/前端/同步/安全的多步骤任务 |
| computer-use | 需要真实启动应用做 UI 级回归时 |

## 6. 工作流与验证命令

1. 明确现象、复现步骤、预期行为、影响平台。
2. 沿“前端入口 → 绑定 → App 方法 → backend → 持久化/系统调用”定位。
3. 冻结修改文件清单，先看现有 git status/diff，避免覆盖在途改动。
4. 最小实现，复用现有 store、加密与错误处理范式；平台能力必须提供非 Windows 占位。
5. 先写能复现问题的测试（Go 测试放同包 *_test.go，Windows 专属用 //go:build windows）。
6. 验证：

```powershell
# 后端
go test ./backend/platform -v
go test ./...
go build ./...
go vet ./...

# 前端
Set-Location frontend
npm run build        # 必过；typecheck 仅评估是否引入新错误
Set-Location ..

# 重新生成绑定（改动 App 导出方法后）
wails3 generate bindings

# 完整发布构建
wails3 build
```

7. 用户可见文案同步 11 个 locale；新增 key 至少保证 en 与 zh-CN，其余语种回退英文但应尽快补齐。
8. 收口：会话日志写入 docs/ai/sessions/yyyy-mm-dd-主题.md，记录根因、文件、验证结果、剩余风险。

## 7. 安全与兼容性红线

- 不明文记录密码、主密码、解密凭据；RustDesk Key 等敏感字段不进日志。
- 不绕过 backend/credentials 解锁状态；解密失败必须失败关闭。
- 不手改 frontend/bindings/ 生成物；改 App 签名后重新生成并一起提交。
- 平台分支必须双端编译（windows 实现 + other 占位），go build ./... 必须通过。
- 不做全仓格式化或无关依赖升级；JSON/代码文件统一 UTF-8 无 BOM、换行跟随仓库约定。
- 云同步禁止 force-push；attach 冲突保护与备份目录机制不得回退。

## 8. 已知约束

- vue-tsc 全量类型检查有上游既有的 Array.at lib target 报错，判定标准是“不引入新错误”。
- TestCompaction_TriggersAtThreshold 在 Windows 本地裸 Git 仓库会挂起，验证时用 -skip 排除。
- RustDesk 1.5.3 CLI 支持 --connect/--option/--get-id/--version，无 --password；不做密码自动填充。
- rclient Web 模式需用户自托管网关（部署指南见 docs/plans/2026-12-10-rclient-deployment-guide.md），uniTerm 不捆绑该服务；WebCodecs 要求 HTTPS（localhost 例外）。
- 9 个非中英 locale 仍缺 61 个历史 fork 词条（回退英文显示），后续按功能模块分批补齐。
