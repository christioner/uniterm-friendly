# 2026-12-10 RustDesk 新建连接表单字段不可见修复

## 问题现象（用户截图）

- 新建连接 → 远程桌面 → RustDesk 页签只显示 名称/用户名/密码/备注/标签颜色，没有任何 RustDesk 专属字段。
- 用户被迫把 RustDesk ID 填进“用户名”，保存并连接后无法启动 RustDesk。

## 根因（前端渲染链路三处遗漏，后端与启动链路本身正常）

1. showAdvancedToggle 计算属性白名单漏了 rustdesk → “高级设置”折叠区整段不渲染。
2. advGroupProtocol 计算属性类型列表漏了 rustdesk → 即使展开高级区，协议分组（含 RustDesk 字段）仍被过滤。
3. 基础区通用主机字段对 rustdesk 显式隐藏，而 RustDesk ID 字段只存在于高级区 → UI 上没有任何可输入 ID 的位置。
附带：用户名/密码字段对 RustDesk 无意义（1.5.3 CLI 不接受密码），却仍然显示并误导用户。

此前只做了构建级验证与后端逻辑验证，没有打开 GUI 走一遍新建连接流程，导致前端渲染断链未被发现。教训：UI 功能必须做“字段可见 + 表单提交”级验证，不能只测纯函数。

## 修复内容（frontend/src/components/ConnectionForm.vue）

1. showAdvancedToggle 增加 rustdesk。
2. advGroupProtocol 类型列表增加 rustdesk。
3. 基础区新增“RustDesk ID”必填字段（绑定 form.host，位于通用主机字段之后），并附提示：密码在 RustDesk 窗口中输入。
4. 高级区删除重复的 ID 字段；启动方式/导入本机设置/中继服务器等字段保留在高级区（现已可达）。
5. 用户名、密码字段对 rustdesk 隐藏。
6. 校验：rustdesk 不再走通用“主机必填”报错；新增专用错误“请填写 RustDesk ID”（conn.rustdeskRemoteIdRequired）。
7. i18n 新增 conn.rustdeskRemoteIdRequired、conn.rustdeskPasswordHint 两个词条到全部 11 个 locale。

## 验证

- npm run build：通过。
- vue-tsc：ConnectionForm.vue 错误数修复前后均为 20（全部为上游既有的 :size 字符串类型问题），无新增。
- 待办：GUI 手工回归新建 RustDesk 连接全流程。

## 用户须知

- 旧连接（如 box1）里填在“用户名”的 ID 不会自动搬移；更新后请在“RustDesk ID”字段重新填写 ID 并保存。
- 默认不勾选“使用本机设置”且中继字段为空时，rustdesk.exe 直接使用其自身全局配置（即已配好的 112.74.171.18 中继），通常无需任何额外填写即可连接。