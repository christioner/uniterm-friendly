# 2026-12-10 RustDesk 本机配置导入实机功能验证

## 背景

- 用户指出此前 RustDesk 功能只做了代码与构建，未用本机真实 RustDesk 资料做功能验证。
- 目标：验证“导入本机 RustDesk 设置 → 保存连接 → 生成 rustdesk.exe 启动参数/真实启动”完整链路。

## 本机真实环境（验证对象）

- RustDesk：1.5.3，C:\Program Files\RustDesk\rustdesk.exe（386416 字节），--version 输出 1.5.3，--get-id 输出本机 ID 309364968。
- 配置文件：%APPDATA%\RustDesk\config\RustDesk2.toml。
  - custom-rendezvous-server = 112.74.171.18:22116
  - relay-server = 112.74.171.18:22117
  - key = GBdHxFbtJtBGUNCPbDXmST7vgZ6oNet8Up94yvSK5vs=（长度 44）
  - 无 api-server（预期为空，启动参数中必须跳过该 option）

## 代码改动（可测试性重构，无行为变化）

- backend/platform/rustdesk_windows.go：从 LaunchRustDesk 抽出纯函数 buildRustDeskArgs(opts)，启动逻辑与 ShellExecuteW 调用保持不变。

## 新增测试（全部针对真实本机状态）

| 测试文件 | 验证内容 | 结果 |
|---|---|---|
| rustdesk_integration_windows_test.go | 读取真实 RustDesk2.toml，逐字段与原始文件交叉比对 | PASS |
| rustdesk_args_windows_test.go | 自定义中继参数、本机配置模式、空字段跳过、exe 存在性 | PASS |
| rustdesk_e2e_windows_test.go | 端到端：真实 ReadLocalRustDeskConfig 导入 → 模拟连接保存 → buildRustDeskArgs 产出完整命令行 | PASS |
| rustdesk_launch_windows_test.go | 环境变量门控（UNITERM_RUSTDESK_LAUNCH_TEST=1）的真实 ShellExecuteW 启动，返回 42（>32 成功）；默认 SKIP 不弹窗 | PASS（手动启用） |

端到端产出的真实命令行：

```text
rustdesk.exe --option custom-rendezvous-server=112.74.171.18:22116 --option relay-server=112.74.171.18:22117 --option key=GBdHxFbtJtBGUNCPbDXmST7vgZ6oNet8Up94yvSK5vs= --connect <id>
```

### 实机验证结论

1. 导入链路：前端 ConnectionForm → 绑定 ReadLocalRustDeskConfig → App → platform 解析真实 TOML，四个中继字段全部正确。
2. 启动链路：导入值经 ConnectionConfig 还原为 RustDeskOptions，buildRustDeskArgs 产出的参数与 RustDesk 1.5.3 CLI 契约一致；空 api-server 被正确跳过；UseLocalConfig 模式不带任何 --option。
3. 真实进程：rustdesk.exe --get-id 经直接调用与 ShellExecuteW 两种方式均成功，证明生产启动机制可用。未实际执行 --connect，避免对真实远端发起连接。

## i18n 补齐

- 核查发现 9 个 locale（zh-TW、ja、ko、de、es、fr、ru、pt、vi）缺少全部 17 个 RustDesk 词条（此前仅 en/zh-CN 有；缺 key 时回退英文，不会显示裸 key）。
- 已为 9 个 locale 补齐 17 个 RustDesk 词条，JSON 校验通过，npm run build 通过。
- 注意：首次用 PowerShell ASCII 编码写文件导致非 ASCII 字符变问号，已回滚并用 UTF-8 无 BOM 重写。
- 遗留：9 个 locale 仍各缺 61 个更早的 fork 词条（rdpMode、同步、密码池等），回退英文显示，后续分批补齐。

## 验证命令与结果

- go test ./backend/platform -v：全部 PASS（真实启动测试默认 SKIP）。
- 启用 UNITERM_RUSTDESK_LAUNCH_TEST=1 后跑 TestShellExecuteRustDeskRealLaunch：PASS（ShellExecuteW 返回 42）。
- go build ./...、go vet ./backend/platform：通过。
- npm run build（frontend）：通过。

## 剩余风险与手工回归建议

- 建议手工 GUI 回归：新建 RustDesk 连接 → 点“导入本机 RustDesk 设置”，确认四个字段回填 112.74.171.18 与 key → 分别测试 external 启动与 web 模式。
- RustDesk 1.5.3 无 --password，外部模式不做密码自动填充。
- 真实 --connect 未在自动化中执行，需用户手工确认对受控远端的连接效果。
