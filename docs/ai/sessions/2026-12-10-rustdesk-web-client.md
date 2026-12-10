# 2026-12-10 RustDesk Web 客户端（rclient）内嵌方案

## 调研结论

- 选型：linkzy/rustdesk-custom-web-client（rclient），MIT 许可，TypeScript + Node gateway。
- rclient gateway 通过 WebSocket 连接 RustDesk HBBS(:21118) 和 HBBR(:21119)。
- 用户中继服务器 112.74.171.18 的 21115-21119 全部端口可达，满足 rclient 要求。
- rclient 表单从 localStorage 读取配置，gateway 部署时通过环境变量预配中继/Key。
- rclient demo（rclient-demo.linkzy.dev）HTTPS 可达。

## 已实现

- RustDesk 连接新增双模式：外部程序 / 内嵌 Web 客户端。
- Web 模式通过 uniTerm 已有 BrowserTabContent + WebProxy 在标签页内加载 rclient URL。
- 每条连接可单独配置 rclient Web 地址。
- 编写 rclient Docker 部署指南（docs/plans/2026-12-10-rclient-deployment-guide.md）。
- 完整 Wails 构建通过。

## 新 EXE

- SHA-256：5D6024858DC3555E37305AA7B61FDDA6C6F30F10673DDF507E24F3858708FBBC
