# 2026-12-16 RDP mstsc 自适应分辨率过小修复

## 问题现象（用户报告）

- RDP 连接选择“自适应”分辨率后，打开的（mstsc 外部）窗口内部桌面分辨率非常小。

## 根因（app.go LaunchMstsc + buildMstscRdp）

1. 自适应哨兵值 -2 被直接钳制为固定 1280×800 写入 .rdp（desktopwidth/desktopheight + winposstr 小窗口）。
2. 同时开启了 smart sizing:i:1 —— 这是 mstsc 的旧式位图缩放模式：桌面分辨率被钉死，窗口变化只缩放画面，不会重新协商分辨率。
3. 在 2560×1440 屏幕上，1280×800 的会话窗口与固定桌面即表现为“内部分辨率非常小”。

内嵌 IronRDP 路径不受影响（自适应 = 视口 CSS 尺寸 × DPR，且有 ResizeObserver 重连逻辑）。

## 修复

- backend/platform：新增 WorkArea()（Windows 用 SystemParametersInfoW/SPI_GETWORKAREA 取主屏工作区；非 Windows 返回 0,0）。
- app.go LaunchMstsc：自适应(-2) 时桌面尺寸 = 工作区 − 120/140 边距（窗口含标题栏后仍在工作区内），不再传 SmartSizing；mstsc（Win8.1+）原生会在窗口缩放时自动重新协商分辨率，这才是真正的“跟随窗口”。工作区不可用时回退 1280×800。
- 固定分辨率/全屏行为不变；buildMstscRdp 仍支持显式 SmartSizing（仅为兼容，不再被自适应路径使用）。
- i18n：新增 rdp.adaptiveMstsc 词条（11 语种），mstsc 模式下拉选项文案改为“自适应（桌面分辨率跟随窗口大小自动调整）”，不再出现只适用于内嵌模式的“短暂重连”描述。

## 验证（真实机器）

- TestWorkAreaReportsRealMonitor：工作区 2560×1392。
- TestMstscAdaptivePipelineProfile：完整链路 WorkArea → app.go 同款尺寸计算 → buildMstscRdp，生成桌面 2440×1252（修复前 1280×800），且配置中无 smart sizing 行。
- 既有 mstsc 测试（凭据管理器、固定分辨率、全屏）全部保持通过；go build/vet、npm run build 通过。

## 用户须知

- 需 GUI 手工回归：RDP 连接（mstsc 模式）选“自适应”保存并连接，确认窗口接近全屏且拖动窗口边缘时远端分辨率自动跟随（画面清晰、非拉伸）。
- 内嵌模式的自适应行为未改动。

## 第二轮修复（用户实测反馈：拖窗口远端分辨率仍不跟随）

- 首轮修复只解决了初始尺寸与 smart sizing，但 mstsc 的“窗口缩放→会话分辨率重协商”并非无条件默认开启，需要 .rdp 显式写入 `dynamic resolution:i:1`（微软 RDP 属性文档确认；RDP 8.1+ 支持，无需重连的实时动态分辨率）。
- 实现：MstscOptions 新增 DynamicResolution；buildMstscRdp 在窗口模式写入该属性；app.go 仅在自适应(-2)时置真。固定分辨率与全屏连接不受影响，保持用户所选尺寸。
- 测试：自适应链路断言包含 dynamic resolution:i:1；固定尺寸链路断言不得包含；全部通过（真实工作区 2560×1392 → 桌面 2440×1252）。
- 限制说明：动态分辨率要求目标为 Windows 8.1/Server 2012R2 及以上且启用 RDPEDISP；旧系统或 xrdp 等第三方服务端可能不支持，此时表现为不跟随（mstsc 原生行为，非 uniTerm 缺陷）。

## 第三轮：对 172.19.10.251 实机测试与最终方案

### 实测过程（用户授权直连该 Server 2022）

1. 按当前代码生成 .rdp（2440×1252 + dynamic resolution:i:1）连接成功（凭据管理器 TERMSRV 自动登录）。
2. 窗口缩小到 1400×900 并等待 10 秒：截图证明远端桌面仍为 2440×1252，内容被裁切，分辨率没有重协商。
3. 对照测试：不带 desktopwidth 的默认会话锁定 800×600，窗口被钉死在桌面尺寸；带 smart sizing 的会话缩小窗口后整幅桌面缩放填充窗口。
4. 结合微软/SmartBear 文档结论：**mstsc.exe 不支持拖拽窗口时的分辨率实时重协商**（真正的动态分辨率是 Windows App/AVD 客户端特性）；mstsc 原生唯一的“跟随窗口”就是“自动调整桌面大小”复选框（smart sizing，位图缩放）。

### 最终方案

- 自适应(-2) 的 mstsc profile = 工作区大小初始桌面（2560×1392 → 2440×1252）+ smart sizing:i:1 + dynamic resolution:i:1（后者留给支持它的客户端/未来 mstsc）。
- 效果：窗口打开即近全屏清晰显示；拖大拖小画面始终填满窗口（缩放跟随），不再出现裁切或“分辨率不跟随”的困惑。
- i18n rdp.adaptiveMstsc 文案改为准确描述：“自适应（初始接近全屏，画面随窗口缩放）”等，11 语种已更新。
- 测试断言同步：固定分辨率 profile 两个开关都不带；自适应 profile 两个开关都带；实机链路测试通过。
- 若用户需要“分辨率真正跟随窗口重协商”，应使用内嵌 IronRDP 模式（uniTerm 自适应=视口尺寸重连），已向用户说明差异。

### 清理

- 测试用 mstsc 进程与临时截图/脚本已全部删除；测试连接凭据未做任何改动（复用既有 TERMSRV 条目）。
