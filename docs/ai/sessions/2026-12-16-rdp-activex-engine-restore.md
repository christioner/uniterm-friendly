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

## 解锁后验证结论（13:33-13:39）

- 探针两次均成功建立 ActiveX 会话（引擎、NLA 自动登录、子窗口创建全部工作），但 2 秒内被断开：应用日志显示用户本人 13:31-13:32 正从 uniTerm 连续发起 251 的 mstsc 连接。同一账号的 RDP 会话在两个客户端之间来回接管，探针被用户会话挤掉——属会话争用，不是移植缺陷。
- 据此判定移植链路可用，最终确认交由用户 GUI 实测（避免继续干扰其正在使用的远端会话）。临时探针与恢复工具已删除，go.mod 中 go-ole 转为直接依赖。
- 附带观察：用户 13:31 的内嵌 IronRDP 会话 5.5 秒后 WebSocket 1006 断开（内嵌模式本身不稳），与其“不用内嵌模式”的选择一致。

## 交付

- wails3 build：通过（commit 6f6c759a 后代码）
- 可执行文件：`D:\MYWorkSpace\MyProjects\uniterm-v2.1\bin\uniTerm.exe`（80,046,592 字节）
- 可执行文件 SHA-256：`B2378EE0855FFD9FAEFDA25D28571117C98131D63A0970B3248F4230105B1BD1`
- 测试压缩包：`D:\MYWorkSpace\MyProjects\uniterm-v2.1\bin\uniTerm-v2.1.0-fork-win-amd64.zip`
- 压缩包 SHA-256：`7AE436480191233EB357FF80716FBBA2889ECB18DAB7F3624A3E1623EE1AD959`

## 用户测试步骤

1. 先关闭当前所有连接 251 的 mstsc 窗口（避免会话争用）。
2. 更新到新 EXE → 编辑 RDP 连接 → 连接方式选“RDP 控件 ActiveX”→ 保存并连接。
3. 连接后拖动 uniTerm 窗口/改变面板布局：远端分辨率应实时跟随（画面不拉伸、无裁切）。
4. 状态栏“全屏”按钮进入控件原生全屏，连接条可退出。

## 追加调整（用户反馈）：初始分辨率改为 1600×900

- 用户要求自适应初始不要接近全屏（2560 起步在 150% 缩放下远端 UI 过小），设为 1440/1600 级别。
- ActiveX 模式：-2 种子从主屏分辨率改为 1600×900（-1 全屏仍按主屏）；控件随后按标签区实时重协商，种子只影响首帧。
- mstsc 模式：-2 种子同步改为 1600×900（原为主屏工作区减边距）；smart sizing 缩放到窗口。
- rdp.adaptiveMstsc 文案 11 语种同步为“初始 1600×900，画面随窗口缩放”。
- 验证：go build/vet、go test ./backend/platform（含 1600×900 种子断言）、npm run build 全部通过。
- 新包：uniTerm.exe 80,045,568 字节，SHA-256 E34B3DA4A9EC21A00359D59A9B2C81798279ED026B0322C57EDC6165C7438AD2；压缩包 SHA-256 9B6C226279D13A03422D489F7D7E32A5418F4B50A547F43027C18416B24D2306。

## 追加：自适应设为默认 + 固定分辨率在 ActiveX 下正确可用

- 用户建议把自适应做成默认。落实：
  - Windows 上新建/重置 RDP 连接的默认连接方式改为 “RDP 控件 ActiveX”（原为 mstsc）；分辨率默认本就是自适应，无需改。
  - 已保存连接的 rdpMode 显式值不受影响（旧连接保持原模式）。
- 固定分辨率在 ActiveX 模式的行为修正：控件按所选尺寸原生大小居中放置于标签区，不再被“填充区域”的跟随逻辑拉伸（拉伸会触发重协商、使固定失效）。
- 全屏选项（-1）在 ActiveX 下连接成功后自动进入控件原生全屏（仅新连接触发一次，重连/切回标签不强制）。
- 新包：uniTerm.exe 80,045,568 字节，SHA-256 6E8D6CB2B6F4CECCCB14D2FA9C74CEA209C104AE2AD4DCBD6E5A33D6DED69F12；压缩包 SHA-256 35358C68F31D73FF9C0102950B0AEDBE0B95EAEE6531604AA63DAD2A84ED4A5D。
- 验证：npm run build、go build 通过；待用户 GUI 实测默认体验。

## 追加：ActiveX 模式统一为“分辨率仅作初始值，连接后一律跟随窗口”

- 用户澄清需求：不必区分自适应/固定两种行为；分辨率下拉只决定打开时的初始桌面大小，连接后所有取值都实时跟随窗口。
- 组件移除固定尺寸的居中放置分支，控件始终铺满标签区（mstscax 原生实时重协商，天然满足）。
- 表单在 ActiveX 模式下将该项标签改为“初始分辨率（连接后跟随窗口）”并附说明提示；自适应选项文案改为“自适应（默认，初始 1600×900）”。
- 新增 conn.rdpInitialResolution、conn.rdpActiveXResHint 两键并更新 rdp.adaptiveActiveX，11 语种全部完成。
- 全屏（-1）仍自动进入控件原生全屏；退出全屏后恢复跟随。
- 新包：uniTerm.exe 80,048,640 字节，SHA-256 2B5108593E76F1F009A279A2A672CDC39F8EB0229A9449E34C35B9B7ABF04F26；压缩包 SHA-256 735E8E8DFD50CA192E2CF9235ABC7D14821972EA7A9788E0376D1227E262F1C7。

## 追加：分辨率下拉改为“自适应变体”列表

- 用户最终意图：下拉中每一档都是自适应选项（自适应 1280×720、自适应 1920×1080……），区别仅在初始桌面大小；不存在“固定不跟随”档。
- ConnectionForm：ActiveX 模式下预设项标签统一为 rdp.adaptiveWithSize（“自适应 {size}”），自定义项为 rdp.adaptiveCustom；默认项 rdp.adaptiveActiveX（初始 1600×900）。embedded/mstsc 模式标签不变。
- RDPActiveXTabContent 状态栏同步显示“自适应 W×H”。
- 新增 i18n 键 rdp.adaptiveWithSize / rdp.adaptiveCustom ×11。
- 新包：uniTerm.exe 80,049,664 字节，SHA-256 8EE4643BABC004623BDCD6EB9065FE6EF8E0EF3D225098085D53055FD53B377F；压缩包 SHA-256 0D24841498C38FB8E7A17767A32F6572D98DAD13559B87A9993402567FDE57ED。

## 最终决定：按用户要求移除 ActiveX 模式（保留其余全部改动）

- 用户结论“算了，取消activex！其他维持不变”。已完整回退：
  - 删除 backend/session/rdp_activex_windows.go、rdp_activex_stub.go、rdp_activex_credentials_windows.go、app_rdp_activex.go、RDPActiveXTabContent.vue。
  - manager.go / app_terminal.go / App.vue / connectionLauncher.ts / types/session.ts / ConnectionForm.vue 中 activex 接线与默认值全部还原（Windows 默认仍为 mstsc）。
  - 11 语种删除 6 个 ActiveX 词条；go-ole 经 go mod tidy 回到 indirect；绑定重新生成（RDP* 原生窗口方法已消失）。
- 保留的成果：mstsc 自适应=1600×900 初始 + smart sizing 缩放跟随 + dynamic resolution；rdp.adaptiveMstsc 文案；空密码不再误删 TERMSRV 凭据；RustDesk 全部功能。
- 验证：go build/vet/test（platform、session）、npm run build、wails3 build 全部通过。
- 新包：uniTerm.exe 79,969,280 字节，SHA-256 0E6A2BA66505C74585EDE6E662FC9E0F2883498ECD73B3D231A6D10343BCEB2A；压缩包 SHA-256 093A8F2013FDC0B5BFCDC312855AF6E8DF95167243850C3FF7544CD8F5B8C79A。
- 会话历史说明：ActiveX 移植的探索过程保留在本文档中备查；若将来 Windows App（MSRDC）方案可行，可参考 rdp-files 文档的 dynamic resolution 属性。

## 追加：新增“自适应 1920×1080”档（哨兵 -3）

- 分辨率下拉在“自适应”下新增“自适应 1920×1080”：行为与自适应完全相同（跟随窗口），仅初始桌面从 1600×900 变为 1920×1080。
- 持久化：rdpFixedWidth/Height = -3/-3（新哨兵）；rdpResolutions 类型/映射、ConnectionForm 选项与回显、app.go mstsc 种子分支（-3→1920×1080）、内嵌 RDPTabContent 将 -3 归一为 adaptive（内嵌本就以视口为种子）。
- i18n rdp.adaptive1920 ×11；mstsc 链路测试同时断言 1600×900 与 1920×1080 两种种子。
- 验证：go build/vet/test、npm run build、vue-tsc（无新增错误）、wails3 build 通过。
- 新包：uniTerm.exe 79,970,816 字节，SHA-256 84FE779D41BA12F83FD82E8625E1F13AA853BD5D91C691919DF3F6A6189EA630；压缩包 SHA-256 61D900D45247009B872EC3EFEEE24E8AD47BF32657DE847A9B2DD47E903C5434。

## 2026-12-17：macOS 支持搁置（用户决定）

- 用户想在 Mac 上使用但无苹果开发者证书。调查结论：项目自带 build.yml（GitHub 免费 macOS runner 构建 darwin universal + ad-hoc 签名，无需证书），GOOS=darwin 编译已验证通过；mstsc/RustDesk 外部启动为 Windows 专属，其余功能跨平台可用。
- 分发限制：无公证则下载包带 quarantine 标记，右键打开或 xattr -dr 可解；正式分发才需开发者账号签名+公证。
- 用户决定先搁置。需要时两条路径：网页 Actions 手动 preview，或推 v* tag 触发正式构建（fork 仓库 Actions 若未启用需先在网页启用）。

## 2026-12-23：本地 Shell 增加“以管理员身份启动”开关

- 用户需求：Windows PowerShell 连接可提权启动。调查发现后端机制早已完整（ShellPath 加 admin:// 前缀 → UAC 提权 broker 中转 PTY，local_admin_windows.go + 测试），缺的是表单入口。
- 实现：
  - shellLabel.ts 新增 isAdminShell/stripAdminPrefix/withAdminPrefix 纯函数（含 Vitest 用例，15 通过）。
  - ConnectionForm 本地 Shell 选择旁新增“以管理员身份启动”开关（仅 Windows+local 显示）：开启即在保存的 shellPath 上合成 admin:// 前缀（幂等），编辑旧连接时自动解析前缀回显开关；开关用 @change 事件驱动而非 watch，避免 hydrate 编程赋值把前缀重复加回。
  - i18n conn.shellRunAsAdmin ×11。
- 验证：vitest、npm run build、wails3 build 通过。
- 新包：uniTerm.exe 79,971,840 字节，SHA-256 889AFC02276C0CD6378CF2E65B12D6D577DAAD28225BEC065596140E90DD3067；压缩包 SHA-256 5B5F6BDB3C6FF4F1D047BC1BD6C7AC2EC038350527DCF2661F15129A12059675。
