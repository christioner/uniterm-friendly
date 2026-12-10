# RustDesk 外部远程桌面接入记录

## 范围

第一阶段采用外部客户端委托方案，不重新实现 RustDesk 的 ID 注册、P2P 打洞、中继协商和 Flutter 渲染协议。

## 已实现

- 新增连接类型 `rustdesk`，归类到远程桌面。
- 连接表单支持：
  - RustDesk 远端 ID；
  - 使用本机已安装 RustDesk 的现有配置；
  - 一键导入本机 `%APPDATA%\RustDesk\config\RustDesk2.toml` 中的注册服务器、中继服务器、API 服务器和 Key；
  - 手动填写自定义注册服务器、中继服务器、API 服务器和 Key。
- Windows 后端新增：
  - `ReadLocalRustDeskConfig`；
  - `LaunchRustDesk`；
  - RustDesk2.toml 中继字段解析测试。
- 启动时调用本机 `C:\Program Files\RustDesk\rustdesk.exe --connect <ID>`；自定义服务器通过 `--option key=value` 传入。
- 非 Windows 平台返回明确错误；连接类型在非 Windows 上隐藏。

## 当前限制

- RustDesk 1.5.3 的 CLI 未发现独立 `--password` 参数，因此第一阶段不承诺无人值守自动填密码；若目标需要密码，RustDesk 客户端可能仍会提示输入。
- 不直接修改 RustDesk 的全局 `peers.toml` 或加密身份文件，避免破坏 RustDesk 自身状态。
- 暂未实现 uniTerm 内嵌 RustDesk 画面；该能力需要引入 RustDesk 协议/Flutter 原生栈，工作量显著大于外部委托方案。

## 验证

- `go test ./backend/platform -run 'TestParseRustDesk|TestBuildMstsc|TestMstscCredential' -count=1`：通过
- `npm run build`：通过
- `wails3 build`：通过
- 新 EXE SHA-256：`9A703A60AAD92A333BB4F5041A5E75932620AF0834661B3C5850B8DEFBD6690D`
