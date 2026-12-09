# 会话日志：项目读取与功能修正准备

> 会话标识：`2026-12-08-1115-feature-fix-intake`
> 时间：2026-12-08 11:15（Asia/Shanghai）
> 状态：已完成项目读取，等待具体修正需求

## 关键节点

1. 读取根目录结构、README、项目分析、Roadmap、贡献规范与构建配置。
2. 确认技术栈为 Wails v3 + Go 1.26.2 + Vue 3/TypeScript/Pinia/Element Plus + xterm.js。
3. 确认当前分支为 `merge-upstream-v1.9.4`，HEAD 为 `95e4b0de`。
4. 检查工作区：29 个已跟踪文件修改、3 个未跟踪文件；后续修正不得覆盖无关在途改动。
5. 梳理在途改动主题：密码池/终端建议、云同步冲突、代理环境、快捷键、更新来源及多语言文案。
6. 建立开发基线：`docs/ai/development-baseline.md`。
7. 检查工具链：Node/npm 可用；当前 PATH 未找到 `go` 和 `wails3`，实修与验证前需补齐。

## 当前结论

- 项目代码量大、模块边界清晰，根目录 `App` 是前后端绑定入口，`backend/` 为主要业务层，`frontend/src/` 为 Vue/Pinia 状态与交互层。
- 功能修正应先定位完整调用链，再以最小改动实施，并优先补充可复现测试。
- 暂不修改功能代码，等待用户给出具体修正内容。

## 待办

- [ ] 获取具体功能修正项
- [ ] 复现并定位根因
- [ ] 形成最小修改计划
- [ ] 实施、测试、验证并记录结果

## 对话收口

- 已向用户汇报项目状态、在途改动风险、工具链缺口及需要提供的修正信息。
- 本次未修改任何功能代码，等待用户发送具体功能修正项与复现信息。

## 云同步问题分析（2026-12-08）

### 用户反馈
- 新设备配置云同步后点击同步，会覆盖云端数据，导致其他设备资料丢失。
- 希望在 Gitee 私有仓库上增加按版本恢复能力。

### 已检查链路
- `backend/sync/sync_service.go`：`Sync`、`ConfigureRepo`、三方合并、冲突解决、密码变更。
- `backend/sync/git.go`：克隆、fetch、merge base、历史提交读取、快进推送。
- `frontend/src/components/AddRepoDialog.vue`、`SyncConflictDialog.vue`、`SettingsTab.vue`、`syncStore.ts`。
- Gitee 使用标准 Git 仓库，现有 clone/fetch/commit/push 机制具备版本恢复基础。

### 根因结论
- 首次绑定已有仓库没有独立的“新设备恢复”流程，可能直接进入本地/远端合并或推送。
- `isConfigDirEmpty` 用 JSON 内容判断，空数组包装对象仍可能被当作有效本地数据。
- 冲突发生在绑定完成前时，配置可能已经被保存，后续同步继续在不完整状态下运行。
- 冲突对话框默认选中本地，直接确认等于本地覆盖云端。
- 推送前缺少远程 head 的最终校验，并发更新时可能进入不安全的 Pull 后重推。

### 方案结论
- 首次绑定默认“从云端恢复”，本地先备份；覆盖云端必须显式危险确认。
- 引入本地 `sync-state.json` 记录上次远程 head，以同步基线而非文件内容判断设备状态。
- 普通同步必须 fetch 后三方比较、严格快进推送；非快进失败并要求重新同步。
- Gitee 版本恢复使用 Git commit 历史：列出、预览、恢复；恢复生成新提交，不 force-push、不重写历史。
- 旧密码纪元的历史版本需要旧主密码；不长期保存旧密钥。
- 设计文档：`docs/dev/ADR-001-cloud-sync-safety-and-version-restore.md`

### 状态
- [x] 问题链路分析
- [x] 架构方案与分阶段计划
- [ ] 用户确认方案
- [x] 按 P0 实施防覆盖修复
- [x] 按 P1 实施版本恢复

## P0 防覆盖实施记录（2026-12-08）

### 后端
- 新增 `backend/sync/sync_state.go`，记录设备本地同步基线与最近远程 head。
- 新增 `backend/sync/sync_backup.go`，在拉取、合并、冲突解决和首次覆盖前备份同步文件，保留最近 20 份。
- `ConfigureRepo` 改为首次绑定状态机：已有仓库且本地有数据时只返回 `attach` 冲突，不保存有效配置、不修改本地、不推送远端。
- `Sync` 在缺少同步基线时禁止自动推送；本地与远端一致时安全重建基线。
- 冲突/首次绑定对话框不再默认选择本地或远程；本地覆盖云端需要二次确认。
- 服务启动时自动识别 `main` / `master`，兼容 Gitee。
- 配置阶段的“Push 失败后 Pull 再 Push”兜底已移除，保持严格快进。
- 后端新增回归测试：首次绑定安全、远程恢复、本地显式覆盖、缺基线升级、默认分支识别。

### 前端与文档
- `SyncConflictDialog.vue` 增加首次绑定模式、推荐远程恢复、危险覆盖二次确认。
- `syncStore.ts` 传递并规范化 `kind` 冲突类型。
- 更新中英文云同步文档和安全设计 ADR。

### 验证
- `go test ./backend/sync`：通过。
- `go build ./...`：通过。
- `npm run build`：通过（3926 modules）。
- `wails3 generate bindings`：通过。
- `wails3 build`：通过（完整 Windows 桌面应用构建）。
- `go vet ./backend/sync`：通过。
- `go test ./...`：存在与本次无关的既有平台测试失败（Kerberos Windows 路径、设置并发 rename、update dev 版本断言）。
- `vue-tsc --noEmit`：项目存在既有大量类型错误；过滤本次相关文件后无新增错误。

## P1 版本恢复实施记录（2026-12-08）

### 后端
- 新增 `backend/sync/sync_history.go`：
  - `ListVersions` 分页读取远程分支历史。
  - `RestoreVersion` 校验版本是否在当前分支历史中。
  - 旧盐值版本支持输入旧同步主密码解密。
  - 恢复时在最新远程 head 上创建新提交并严格快进推送。
- `backend/sync/git.go` 新增历史遍历、提交文件读取、祖先校验和历史变更文件统计。
- `app.go` 新增 `SyncListVersions`、`SyncRestoreVersion` 绑定。
- 新增测试覆盖：
  - 历史列表与当前版本标记。
  - 恢复旧版本并生成新 head。
  - 修改主密码后旧版本需要旧密码。
  - 错误旧密码被拒绝。
  - 正确旧密码可恢复。

### 前端
- `syncStore.ts` 增加版本列表、分页和恢复操作。
- 新增 `SyncHistoryDialog.vue`：
  - 展示时间、短 hash、变更文件、当前版本和旧密码标记。
  - 支持分页加载。
  - 恢复前二次确认。
  - 旧密码版本弹出一次性密码输入。
- 设置页云同步卡片新增“版本历史”入口。
- 中英文文案和用户指南已更新。

### 验证
- `go test ./backend/sync`：通过。
- `go vet ./backend/sync`：通过。
- `wails3 generate bindings`：通过，新增 298 个方法对应绑定。
- `wails3 build`：通过，完整 Windows 桌面应用构建成功。
- 前端相关文件类型检查：无新增错误；项目既有全量类型问题仍存在。

## 上游 v2.1.0 对比（2026-12-08）

- 确认上游已发布 v2.0.0、v2.0.1、v2.1.0，最新为 v2.1.0（2026-12-06），不是仅更新到 2.0。
- 本地基线为 v1.9.4；v1.9.4 → v2.1.0 共 1222 个提交、1092 个文件变更。
- 本地当前共 678 个已跟踪文件；上游 v2.1.0 为 1236 个。
- Go 后端：本地 241 / 上游 490；后端测试：本地 81 / 上游 169。
- 前端 src：本地 248 / 上游 453；前端测试：本地 41 / 上游 108。
- 本地 85 个已跟踪或未跟踪改动中，有 53 个与上游变更文件重叠，直接 merge/rebase 风险高。
- 上游新增核心：MCP Server/Client、IronRDP 跨平台 RDP、30+ 数据库、Web 多租户、Android、流量抓包、防火墙、本地服务、会话录制、批量执行、内嵌浏览器、tmux、多后端云同步、11 种语言。
- 本地 fork 仍具差异化价值：密码池、mstsc Credential Manager 自动登录、顶部快速搜索、同步防覆盖与版本恢复。
- 上游云同步已重构为 SnapshotBackend，多后端支持 Git/WebDAV/SFTP/S3/SMB；本地安全同步应适配该新架构，不能直接覆盖旧 sync_service.go。
- 建议从 v2.1.0 新建升级分支，逐项重放高价值 fork 功能，旧 dev/packaging 修补和已被上游覆盖的能力不再保留。
- 报告：`docs/review/2026-12-08_upstream-v2.1-comparison.md`
