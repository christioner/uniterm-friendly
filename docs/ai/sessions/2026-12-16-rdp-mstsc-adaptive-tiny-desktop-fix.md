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