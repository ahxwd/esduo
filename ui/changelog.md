# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## v0.2.0 (2026-12-21)

### English

#### Sidebar and connection folders
- **KafkaDuo-style sidebar**: a top connection search box with live stats (`2 connections · 1 online` / `Matching 1 / 2 connections`), single-line connection rows (chevron, status dot, name, connecting spinner and `⋯` lifecycle menu), collapsible Cluster / Indices / Query & Requests sections, expand / collapse all, and a right-click connection menu with connect / reconnect / disconnect, edit, duplicate, copy name / address, move to folder and delete. Double-clicking a disconnected connection connects it directly.
- **Connection folders**: create, rename and delete sidebar folders; drag connections onto a folder to group them by environment, team or project and drag them back to the top level; right-click the empty sidebar area to create a connection or folder; searching keeps folders with matches expanded.

#### App lock and biometrics
- **App lock**: set, change and clear a password in Settings; lock from the status bar or after an idle auto-lock interval, which disconnects every cluster session and clears all workspace tabs; unlock with the password or platform biometrics (Touch ID on macOS, Windows Hello on Windows). Only a salted PBKDF2-HMAC-SHA256 hash (100,000 iterations) is stored in `credentials.json` (0600); biometric prompts only run on explicit user action.
- **Lock screen**: a dedicated full-window lock screen with the app icon, a pulsing ring, password field and biometric unlock button (shown only on supported devices).

#### Settings center
- **Categorized settings with search**: left category navigation (General, Browsing & Query, Logs, About) with a search box that filters categories by Chinese or English keywords and jumps to the first match, plus Reset Defaults / Cancel / Apply / Save Settings actions in the footer.
- **Settings export / import**: export preferences as an `esduo-settings` JSON file (secrets and per-install state excluded) and import them back with immediate apply.
- **Feedback bundle and in-app changelog**: zip `debug.log` and open a prefilled GitHub issue page from the Logs page; read the bundled changelog in an About dialog.
- **Browsing and layout defaults**: configurable default page size for document browsing and structured queries; sidebar collapse state is persisted.

#### Appearance and window chrome
- **Theme picker**: grouped miniature-window preview cards for System, Light and Dark themes replacing the dropdown; 5 flat palettes shared with KafkaDuo — One Dark Pro Flat, One Dark Pro Night Flat, One Light Flat, GitHub Light and GitHub Light Flat; added font family selection (System default / Sans / Serif / Monospace) and window opacity.
- **App icon variants**: Default, Dark, Light, Mono and a custom image (PNG / JPEG, cropped to a square icon) applied to the window and the macOS Dock.
- **Custom window chrome**: borderless macOS-style title bar with a draggable strip, traffic-light window controls, settings button and sidebar collapse / expand toggle; dialogs share a consistent chrome and pin the status bar to the bottom of the window.
- **System integration**: macOS menu bar gains Settings… (`CmdOrCtrl+,`); opening settings is ignored while the app is locked.
- Upgraded MyGo to v1.0.0-beta.14 and completed English translations for all new interface strings.

#### Packaging, release and website
- **Installer-only release assets**: release builds now publish only installer packages — separate macOS arm64 and amd64 DMGs, a Windows setup executable and Linux deb / rpm packages. App bundles, raw binaries, icons, plist files, install scripts, PKGBUILD files and archives are no longer uploaded.
- **New project website**: a static bilingual site (English by default, Chinese under `/zh/`) with a light / dark theme, screenshot gallery lightbox, SEO metadata, sitemap and structured data.

#### Fixed
- Lock screen pulse ring is centered around the app icon.

### 中文

#### 侧边栏与连接文件夹
- **KafkaDuo 风格侧边栏**：顶部连接搜索框与实时统计（`2 个连接 · 1 个在线` / `匹配 1 / 2 个连接`），单行连接项（箭头、状态点、名称、连接中 spinner 与 `⋯` 生命周期菜单），可折叠的集群 / 索引 / 查询与请求分组，全部展开 / 收起，右键菜单提供连接 / 重连 / 断开、编辑、复制、复制名称 / 地址、移动到文件夹与删除；双击断开的连接可直接连接。
- **连接文件夹**：新建、重命名、删除侧边栏文件夹；把连接拖到文件夹即可按环境 / 团队 / 项目分组，也可拖回顶层；右键空白区域可新建连接或文件夹；搜索时保留有匹配项的文件夹并自动展开。

#### 应用锁与生物识别
- **应用锁**：在设置中心设置、修改、清除密码；可从状态栏或按无操作自动锁定时间一键锁定，锁定后立即断开全部集群连接并清空工作区标签；支持密码解锁，以及平台生物识别（macOS Touch ID、Windows Windows Hello）解锁。密码仅以加盐 PBKDF2-HMAC-SHA256（100,000 次迭代）哈希保存在 `credentials.json`（0600 权限）；生物识别仅在用户主动点击时触发。
- **锁屏界面**：全窗口锁屏，展示应用图标、脉冲光环、密码输入框与生物识别解锁按钮（仅支持的设备显示）。

#### 设置中心
- **分类设置与搜索**：左侧分类导航（通用 / 浏览与查询 / 日志 / 关于）与搜索框——按中英文关键字过滤分类并自动跳到首个匹配分类；底栏提供恢复默认 / 取消 / 应用 / 保存设置。
- **设置导出 / 导入**：导出为 `esduo-settings` JSON（不含密钥与本机状态），导入后立即应用。
- **反馈与内嵌更新日志**：日志页可把 `debug.log` 压缩为 zip 并打开预填 GitHub Issue 页面；关于页可在应用内查看更新日志。
- **浏览与布局默认值**：可配置文档浏览与结构化查询的默认每页条数；侧边栏收起状态持久化。

#### 外观与窗口
- **主题预览**：系统 / 浅色 / 深色主题分组展示迷你窗口预览卡片，点击即可选择，取代旧下拉框；提供 5 套与 KafkaDuo 同款的扁平风格配色——One Dark Pro Flat、One Dark Pro Night Flat、One Light Flat、GitHub Light、GitHub Light Flat；新增字体族（系统默认 / 无衬线 / 衬线 / 等宽）与窗口透明度设置。
- **应用图标**：默认、深色、浅色、单色与自定义图片（PNG / JPEG，自动裁为方形），应用到窗口与 macOS Dock。
- **自定义窗口外观**：macOS 风格无边框标题栏（可拖拽、红黄绿窗口按钮、设置按钮、侧栏收起 / 展开），对话框统一外观并将状态栏固定在窗口底部。
- **系统集成**：macOS 菜单栏新增“设置…”（`CmdOrCtrl+,`）；锁定状态下忽略打开设置。
- MyGo 升级到 v1.0.0-beta.14，并补齐全部新增界面文案的英文翻译。

#### 打包、发布与官网
- **仅发布安装包**：发布产物只保留各平台安装包——macOS 分别提供 arm64 与 amd64 的 DMG，Windows 提供安装程序 exe，Linux 提供 deb / rpm。App 包、裸二进制、图标、plist、安装脚本、PKGBUILD 与压缩包不再上传。
- **全新项目官网**：静态双语站点（默认英文，`/zh/` 为中文），支持浅色 / 深色主题、截图灯箱、SEO 元数据、站点地图与结构化数据。

#### 修复
- 锁屏界面图标外圈的脉冲光环未居中的问题。
