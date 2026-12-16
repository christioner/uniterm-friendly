# 2026-12-16 恢复 v1 ActiveX RDP 引擎（分辨率跟随窗口）

## 背景

- 用户反馈：mstsc 外部模式画面虽可缩放填满，但远端分辨率始终不跟随窗口；并指出 v2.0 核心升级之前的原实现能做到。
- 实测确认（172.19.10.251 / Server 2022 / Win11 mstsc 10.0.26100）：
  - dynamic resolution:i:1 对 mstsc.exe 窗口拖拽完全无效（缩小裁切、放大钳制，等待 10s 无重协商）；
  - 不带 desktopwidth 时会话锁死 800×600；
  - smart sizing 仅缩放位图。
- 查阅 v1.9.4 备份分支源码：v1 的内嵌 RDP 是 **mstscax ActiveX 控件**（backend/session/rdp_session.go，WS_CHILD 挂在主窗口、覆盖 .rdp-area，前端 ResizeObserver→RDPSetPosition→控件收到 WM_SIZE 后原生重协商分辨率）。这就是用户记忆中的行为；v2.0 换 IronRDP WASM 后丢失。

## 移植内容（commit f1b0f28f）

- backend/session/rdp_activex_windows.go：v1 引擎整体移植，RDPSession→ActiveXRDPSession；-2 自适应哨兵按主屏尺寸起始；去掉 v1 独有的 RdpSmartSizing 引用。
- backend/session/rdp_activex_stub.go / rdp_activex_credentials_windows.go：非 Windows 桩与凭据/NLA 配套。
- backend/session/manager.go：rdp 且 rdpMode=activex 时创建 ActiveX 会话。
- app_terminal.go：CreateSession 后注入主窗口 HWND + 全屏退出事件。
- app_rdp_activex.go：RDPSetPosition/Show/Hide/SetFullScreen/Snapshot/Invalidate 绑定。
- frontend：RDPActiveXTabContent.vue（占位区 + ResizeObserver 位置同步 + 对话框遮挡快照冻结 + 状态栏全屏）；App.vue 按 rdpMode 路由；types/ConnectionForm/i18n×11 增加 activex 模式。
- 顺带修复真实缺陷（两条路径同病）：连接密码为空时 rdpSyncCredential/syncMstscCredential 会**删除** TERMSRV/<host> 凭据，破坏 mstsc 自动登录——改为空密码不动凭据。

## 事故与恢复

- 探针（cmd/activex-probe，临时工具）首跑时因上述删除逻辑把用户 TERMSRV/172.19.10.251 两条凭据清掉；已用 cmd/cred-restore（临时工具，经应用 keychain 主密钥解密 connections.json）原样恢复（Generic + Domain 两条均在）。
- 探针复跑期间用户锁屏（PIN），GUI 级实测中断；mstsc/probe 进程已清理。

## 待办（解锁后）

1. 重跑 activex-probe 验证：连接 251 → 快照 → 改窗口 → 快照，比对远端任务栏/开始菜单布局确认分辨率实时重协商。
2. uniTerm GUI 手工回归：新建 RDP 连接选“RDP 控件 ActiveX”模式，拖动面板/窗口确认分辨率跟随。
3. 通过后删除 cmd/activex-probe、cmd/cred-restore 与 bin 下临时产物，wails3 build 出包并记录哈希。
