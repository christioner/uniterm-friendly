# 2026-12-10 RustDesk 外部客户端接入

- 确认本机安装 RustDesk 1.5.3，路径为 `C:\Program Files\RustDesk\rustdesk.exe`。
- 读取本机 `RustDesk2.toml`，确认自定义注册服务器、中继服务器和 Key。
- 在 uniTerm v2.1 中新增 `rustdesk` 连接类型和 Windows 外部启动器。
- 支持导入本机 RustDesk 中继配置，也支持每条连接单独填写服务器。
- 完成后端解析测试、前端生产构建和完整 Wails Windows 构建。
- 当前版本不内嵌 RustDesk 画面，也不写入 RustDesk 加密 peer 密码；密码自动填充留待后续确认可靠 CLI/配置入口后实现。
