# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## v0.2.3 (2026-12-30)

### English

#### New Features
- **Multi-condition table filtering**: every table across the app now carries Filter and Sort controls at its top right. The filter popover supports adding multiple conditions combined with AND / OR, selecting a field and operator per condition (contains, not contains, equals, not equals, starts with, ends with, greater / greater-equal / less / less-equal, regex, empty / not empty), live filtering as you type, an active-condition count and a filtered row summary.
- **Multi-column sorting**: the sort popover manages ordered sort keys with ascending / descending direction, priority up / down and add / remove actions. Clicking sortable table headers updates the same sort state, and Shift / Cmd-click adds extra sort columns.
- **Filter and sort coverage across all tables**: cluster overview cards (nodes, disks, shard distribution, unready shards, all shards, index preview), index management, node detail disks, index detail shards, analyzer tokens, document browser and structured query results, document detail fields and Any Request response tables all support the same filter and sort workflow.
- **Copyable details and dialogs**: detail dialogs, key-value detail rows, read-only JSON / log views and table cells can now be selected, copied with Cmd/Ctrl+C and right-click Copy / Select All, covering node, shard and index details, settings, changelog and result tables.
- **Cluster-grouped top tabs**: the top tab strip groups open tabs by cluster connection; each group shows the connection status dot, environment badge, name and tab count, and clicking any tab automatically switches the active profile and sidebar group.
- **Top settings action**: a settings button now sits beside the new-connection and sidebar-collapse actions in the merged top chrome row, while the status-bar settings anchor remains available.
- **Three-level sidebar folders**: folders can be nested up to three levels (paths use `/`); right-click a folder to create a subfolder, rename it, delete it with its subfolders and connections promoted one level, or move it to another folder, and the inline creator accepts paths such as `生产环境/支付团队`.
- **Sidebar multi-select drag and drop**: Ctrl/Cmd-click toggles rows and Shift-click selects a visible range of connections and folders; dragging a selected row moves the whole selection into a folder or onto blank sidebar space to move it back to the top level.
- **Paginated overview and detail tables**: cluster overview tables (nodes, disks, shard distribution, unready shards, all shards, index preview and aliases), node-detail disks and index-detail shards now paginate with first / previous / next / last controls and a page / range summary, so thousands or tens of thousands of rows no longer produce an extremely long page; the existing default page size setting now controls these tables too.

#### Improvements
- **KafkaDuo-style status bar**: adopted KafkaDuo's bottom status bar layout — disambiguated connection title with environment and read-only badges, connection state, wide-window active-tab and index context, auto-lock status, process RSS / CPU sampling with throttled refresh, one-click memory release with result toast / notification, and the fixed all-tabs / notifications / settings / lock anchors.
- **Process monitor**: added cross-platform process CPU and resident-memory sampling (Linux, macOS, Windows and fallback) with a 2-second interval and throttled signal updates so the status bar stays current without extra redraws.
- **Field-aware numeric filtering and sorting**: numeric comparisons and sorting use raw values behind formatted cells (byte sizes, document counts, percentages and uptime) while text filters also match raw state codes and aliases, keeping database-style queries accurate on human-readable columns.
- **Bilingual UI and documentation**: new controls, popovers, operators, tab groups and status bar labels are translated in Chinese and English; the in-app changelog, README badges / features, user guides and website release pages are updated for v0.2.3.
- **Native macOS window controls**: macOS now uses the system red / yellow / green traffic lights instead of the app-drawn window buttons; dialogs and the lock screen keep the native controls usable.
- **Unified release packaging**: every target now ships a standalone binary, a portable package and an installer, with the platform and architecture named in every asset.
- **New EsDuo icon**: replaced the esheader-plugin icon with a clean white rounded tile carrying a blue-teal gradient "Es" monogram.
- **Appearance and themes**: added Catppuccin Latte, Solarized Light, Nord, Dracula, Tokyo Night, Catppuccin Mocha and Gruvbox Dark; theme previews show semantic swatches, a check badge and a split follow-system preview; One Light Flat accent meets WCAG AA contrast and all themes pass an automated contrast audit.
- **Custom background image**: Settings → General → Appearance can select a local PNG / JPEG (max 32 MiB, 8192×8192), preview, clear or restore the default; the image is stored atomically with `0600` permissions and translucent panels render above it.
- **Validated display inputs**: font size, UI zoom and window opacity are text inputs (percent) with range validation, error messages, individual reset buttons and a bottom Reset to Defaults action.
- **Debug log archives**: `debug.log` rotates into a gzip archive when it reaches 4 MiB or a new day starts; archives older than the configurable 1–90 day retention (default 7), beyond 200 files or 64 MiB are pruned automatically; Settings → Logs shows archive stats and a Compress & Clean Now action.
- **Command palette**: Cmd/Ctrl+K opens a keyboard-navigable palette covering actions, open tabs, connections and the active profile's indices.
- **Sidebar tools**: letter-anchor strips appear for long index lists and center the first matching row; a wide custom scrollbar with a right-edge quick-menu strip supports left-button drag and right-click menu without intercepting either interaction; folder moves use a submenu and the footer exposes a visible quick-menu button.
- **Website and guide refresh**: simplified the official site palette and copy, added four more documentation screenshots (ten total), and split the user guide into quick start plus short chapter pages with chapter navigation and Previous / Next links.
- **Table readability**: overview node and shard tables use fitted column widths, compact usage values and full-value tooltips so headers and cells stay readable without being clipped by the workspace edge; safe / warning / danger disk-usage colors are clearly distinguished.
- **Quieter chrome and copyable pages**: borders use low-alpha hairline styling, base fonts and hit areas are larger, and every page, dialog and popover text can be selected and copied with Cmd/Ctrl+C.
- **Typed delete confirmation**: deleting an index on a writable connection now opens a secondary confirmation dialog that names the target and requires typing the confirmation word (`确认` / `CONFIRM`) before the Delete button becomes active; the target name can be copied, stale input is cleared on reopen, read-only connections disable the delete entry, and the state and protocol layers retain the read-only guard.
- **Test coverage**: added unit and UI tests for multi-condition AND / OR filtering, numeric comparisons, regex and empty checks, multi-column sorting, header-click synchronization, detail / table copy selection, cluster-grouped tab switching, status bar resource / memory release controls, dialog widths, full-width index management, copyable pages, sidebar anchors and shortcut menu, CJK screenshot fonts, themes contrast, background images, display validation, typed delete confirmation and debug log archives.
- **Unified themed menus**: the app now draws every context menu and overflow menu in the window with the active theme, including sidebar connection / folder / blank-area menus, the connection row ⋯ menu, row context menus, console presets and tab menus, so their look matches across all palettes instead of mixing system and in-app menus.
- **Centered sidebar index letter jumps**: long sidebar index lists (20+ entries) show a clickable letter strip; clicking a letter scrolls that letter's first matching index to the center of the sidebar viewport instead of parking it at the bottom edge.
- **No idle background data pulls**: every cluster operation now closes its HTTP client's idle connections as soon as it finishes, so no keep-alive socket or background probe lingers while the app is idle; no cluster or update refresh runs without an explicit user operation.
- **Borderless unified layout**: removed the horizontal dividers under the top tab bar, above the status bar and above the sidebar's new-folder footer, plus the panel/card/table/header borders across detail pages; only a faint vertical gradient hairline remains between the sidebar and the workspace.
- **Three refined themes**: the theme picker now offers only follow-system, light and dark, each refreshed with softer surfaces, quieter hairlines, higher-contrast accents and a clean borderless presentation.
- **Index table fills workspace and scrolls to the end**: the index management table now fills the remaining detail-pane height instead of stopping at a fixed row cap and scrolls internally, keeping its bottom and last rows reachable on short and tall windows; right-pane scroll containers also enforce proper minimum heights for long content.
- **Overview without nested scrolling**: overview card tables (nodes, disks, shard distribution, unready shards, all shards, index preview) now size to their full row count, so the overview page is the only scroll surface and the wheel no longer gets trapped in inner tables; node-disk and index-detail dialog tables follow the same rule.
- **OxideTerm themes and one-click switcher**: Light now uses OxideTerm's Code Light palette and Dark uses Magnetite; every pane shares one unified canvas (`#f8f9fb` in Light, `#17191a` in Dark), and the bottom status bar carries a sun/moon button that flips light and dark mode and persists the choice.
- **One-click folder connect / disconnect**: sidebar folder menus can batch-connect disconnected connections including nested subfolders (bounded concurrency 3, live progress and cancel) or disconnect every connection in the folder at once while keeping saved profiles and folders; sidebar index names and letter-strip jump anchors share a right-indented column, with the health dot aligned under the 「索引管理」 label.
- **Separate primary and replica storage**: index storage is now shown as non-replica (primary) store size and replica store size across the cluster info card, overview index preview, index management table and index detail dialog; summaries report total, primary and replica storage separately, and sidebar tooltips include the same breakdown.
- **Cleaner packages**: source icon assets (`resources/icon.png`, `resources/icon.svg`) are excluded from app bundles and portable archives since the application icon is embedded in the binary and platform manifest/bundle; required OS integration icons remain where the platform installer expects them.

#### Fixes
- **Detail dialog widths**: node, shard and index detail dialogs now size to about half the application window (overriding MyGo's 560 DIP default max width) so long values and tables display completely.
- **Index management layout**: the index table now fills the full workspace width instead of leaving half the page blank.
- **Any Request layout**: moved Format JSON into the request-body card, removed the duplicate send button so only one Send Request action remains, and added count / watermark presets (`_cat/count`, `_count`, index `_count`, cluster settings watermarks and `_nodes/stats/fs`).
- **Test stability**: fixed the macOS `/private/var` symlink expectation in the self-install test.
- **Sidebar index alignment**: sidebar index names and letter-strip jumps now share one right-indented column, and the health dot aligns with the 索引管理 label.

### 中文

#### 新功能
- **多条件表格筛选**：全应用所有表格右上角新增「筛选」与「排序」控件。筛选面板支持添加多个条件并以 AND / OR 组合，每个条件可选择字段与运算符（包含、不包含、等于、不等于、开头是、结尾是、大于 / 大于等于 / 小于 / 小于等于、正则匹配、为空 / 不为空），输入即时过滤，并显示生效条件数与命中行数。
- **多列排序**：排序面板支持按优先级管理多个排序字段，可切换升序 / 降序、上移 / 下移调整顺序以及增删条件；点击可排序表头会同步更新同一份排序状态，按住 Shift 或 Cmd 点击表头可追加多列排序。
- **全部表格统一支持**：集群概览各卡片（节点、磁盘、分片分布、未就绪分片、全部分片、索引概览）、索引管理、节点详情磁盘、索引详情分片、分词结果、文档浏览与结构化查询结果、文档详情字段以及任意请求响应表格均使用同一套筛选与排序交互。
- **详情与对话框开放复制**：详情对话框、键值详情行、只读 JSON / 日志视图与表格单元格均支持拖选、Cmd/Ctrl+C 复制以及右键「复制 / 全选」，覆盖节点、分片与索引详情、设置、更新日志及结果表格。
- **顶部标签按集群分组**：顶部标签栏按连接集群分组展示已打开标签，每个分组显示连接状态点、环境徽标、连接名与标签数；点击任意标签自动切换到所属连接及对应侧边栏分组。
- **顶部设置入口**：在合并顶栏的新建连接与收起 / 展开侧边栏按钮旁新增设置按钮，同时保留底部状态栏的设置入口。
- **三级侧边栏文件夹**：文件夹最多支持 3 层嵌套（路径使用 `/` 分隔）；右键文件夹可新建子文件夹、重命名、删除（子文件夹与连接上移一级）或移动到其他文件夹，底部内联新建也支持输入 `生产环境/支付团队` 这类路径。
- **侧边栏多选拖拽**：Ctrl/Cmd 点击切换单行选中，Shift 点击选中可见范围内的连接与文件夹；拖动已选中的行可将整组选中项移入文件夹，或拖到侧边栏空白处移回顶层。
- **集群概览与详情表格分页**：集群概览中的节点、磁盘、分片分布、未就绪分片、全部分片、索引概览与别名列表，以及节点详情磁盘和索引详情分片表格均支持分页，提供首页 / 上一页 / 下一页 / 末页与页码范围摘要；数千上万条数据不再生成超长页面，设置中的「默认每页条数」同时控制这些表格的分页大小。

#### 提升
- **参考 KafkaDuo 的底部状态栏**：对齐 KafkaDuo 底部状态栏设计——左侧显示去重连接标题、环境与只读徽标及连接状态，宽屏显示当前标签与索引上下文、自动锁定状态，新增进程 RSS / CPU 采样与节流刷新、一键释放内存及结果通知，右侧保留全部标签 / 通知中心 / 设置 / 锁定锚点。
- **进程监控**：新增跨平台进程 CPU 与常驻内存采样（Linux / macOS / Windows 及回退实现），2 秒采样并按阈值节流刷新，避免空闲时频繁重绘。
- **字段感知的数值筛选与排序**：数值比较与排序使用格式化单元格背后的原始值（字节大小、文档数、百分比与运行时长），文本筛选同时匹配原始状态码与别名，使数据库风格的查询在可读展示列上同样准确。
- **中英文界面与文档同步**：新增控件、面板、运算符、标签组与状态栏文案均已补齐中英文；同步更新应用内更新日志、README 徽章与功能列表、使用手册以及官网版本页与更新日志。
- **macOS 原生窗口控制按钮**：macOS 改用系统原生红黄绿交通灯按钮，移除应用内自绘的三个按钮；对话框与锁屏下仍可直接使用原生控制按钮。
- **统一发布构建产物**：每个平台构建现在同时产出独立二进制、便携包与安装包，所有产物名称均带平台与架构标识。
- **全新 EsDuo 图标**：替换 esheader 插件图标，改为白色圆角磁贴与蓝青渐变「Es」字母标志。
- **外观与主题**：新增 Catppuccin Latte、Solarized Light、Nord、Dracula、Tokyo Night、Catppuccin Mocha、Gruvbox Dark；主题预览显示语义色板与选中勾选标记，跟随系统使用黑白各半预览；One Light Flat 强调色达到 WCAG AA，所有主题纳入自动对比度审计。
- **自定义背景图**：设置 → 通用 → 外观支持选择本地 PNG / JPEG（最大 32 MiB、8192×8192）、预览、清除或恢复默认；图片以 `0600` 权限原子保存，半透明面板与窗口边框渲染在其上方。
- **显示参数校验**：字体大小、界面缩放与窗口透明度改为带 `%` 的文本输入框，支持范围校验、明确错误提示、单项重置以及底部「恢复默认」。
- **调试日志压缩归档**：`debug.log` 达到 4 MiB 或跨天自动压缩为 gzip 归档；超过保留周期（1–90 天，默认 7 天）、200 个文件或 64 MiB 的旧归档自动清理；设置 → 日志新增归档统计与「立即压缩并清理」。
- **命令面板**：Cmd/Ctrl+K 打开可用键盘导航的命令面板，覆盖操作、已打开标签、连接与当前连接的索引。
- **侧边栏工具**：长索引列表显示字母锚点条并将首个匹配行居中；自定义宽滚动条配合右缘快捷菜单条，左键可拖动滚动条、右键可靠呼出菜单；文件夹移动合并为子菜单，底部提供可见快捷菜单按钮。
- **官网与手册优化**：精简官网配色与文案，新增 4 张文档截图（共 10 张），并将使用手册拆分为快速开始与多个短章节页面，提供章节导航与上一篇 / 下一篇跳转。
- **表格可读性**：概览节点与分片表格采用紧凑列宽、精简用量文本与完整值提示，表头与单元格不再被工作区边缘截断；磁盘使用率安全 / 警告 / 危险配色明确区分。
- **边框降噪与全文可复制**：窗口框架、侧栏、卡片、表格与面板描边改为低透明度细线，提高最小字号与点击命中区域；所有页面、对话框与浮层文字均可拖选并用 Cmd/Ctrl+C 复制。
- **删除操作二次确认**：非只读连接删除索引时会打开二次确认弹窗，展示目标索引并必须输入确认词（中文“确认” / 英文“CONFIRM”）后删除按钮才可用；支持复制资源名、重新打开时清空旧输入，只读连接禁用删除入口，状态层与协议层继续保留只读拦截。
- **测试覆盖**：新增单元与界面测试，覆盖多条件 AND / OR 筛选、数值比较、正则与空值判断、多列排序、表头点击同步、详情 / 表格拖选复制、标签按集群分组切换、状态栏资源与内存释放、详情对话框宽度、索引管理全宽布局、页面文字复制、侧边栏锚点与快捷菜单、中文字体截图、主题对比度、背景图、显示参数校验、删除二次确认及调试日志归档。
- **统一主题绘制菜单**：窗口内所有右键菜单与更多菜单统一使用当前应用主题自绘，覆盖侧边栏连接 / 文件夹 / 空白区域菜单、连接行 ⋯ 菜单、行右键菜单、任意请求预置菜单与标签菜单，在不同主题下风格一致，不再混用系统菜单与应用浮层。
- **侧边栏索引字母跳转居中**：索引数量达到 20 个以上时侧边栏显示可点击字母条；点击字母后将该字母匹配的首个索引居中显示在侧边栏视口，不再停在最底部边缘。
- **空闲不后台拉取数据**：每次集群操作完成后立即关闭 HTTP 客户端的空闲连接，应用空闲时不再保留 keep-alive 连接或后台探测流量；没有用户触发的操作就不会发起集群或更新刷新请求。
- **无边框统一布局**：移除顶部标签栏下方、底部状态栏上方与侧边栏「新建文件夹」底栏上方的分割线，并去除右侧详情页各卡片、表格与标题栏之间的边框线；仅保留侧边栏与右侧工作区之间一条浅色渐变竖线。
- **精简并重做三套主题**：主题选择仅保留跟随系统、浅色与深色，三套主题均重新调整了表面层次、更柔和的细线与更高对比度的强调色，整体更统一简洁。
- **索引管理表格铺满高度并可滚动到底**：索引管理表格改为填满右侧详情面板剩余高度，不再停在固定行数上限，并在表内滚动，短窗口与高窗口下底部和最后一行均可到达；同时补齐右侧详情滚动容器的最小高度约束，长内容可正常滚动到底。
- **集群概览去除嵌套滚动**：节点、磁盘、分片分布、未就绪分片、全部分片与索引概览等卡片表格按完整行数展开高度，页面只保留外层滚动，鼠标滚轮不再被困在表格内部；节点磁盘与索引详情弹窗中的表格同步采用同样规则。
- **OxideTerm 主题与一键切换**：亮色改用 OxideTerm 的 Code Light 配色，深色改用 Magnetite 配色；所有窗格统一使用同一底色（亮色 `#f8f9fb`、深色 `#17191a`），底部状态栏新增太阳 / 月亮按钮可一键切换浅色与深色模式并持久化选择。
- **文件夹一键连接 / 一键断连**：侧边栏文件夹菜单可一键批量连接该文件夹及子文件夹内未连接的连接（受控并发 3，显示进度并支持取消），或一键断开文件夹内所有连接，同时保留连接配置与文件夹；侧边栏索引名称与字母跳转条统一右缩进到同一列，健康圆点与上方「索引管理」文字对齐。
- **区分主分片与副本存储**：索引存储大小在集群信息卡片、集群概览索引预览、索引管理表格与索引详情对话框中拆分为主分片（非副本）存储与副本存储；各汇总处分别展示总存储、主分片存储与副本存储，侧边栏索引提示同步展示完整拆分。
- **精简安装包内容**：由于应用图标已内嵌于二进制及平台清单 / 应用包，`resources/icon.png` 与 `resources/icon.svg` 不再复制到应用包与便携压缩包；平台安装器需要的系统集成图标仍按原方式保留。

#### 修复
- **详情对话框宽度**：节点、分片与索引详情对话框现在约为应用窗口宽度的一半（覆盖 MyGo 默认 560 DIP 最大宽度限制），长字段与表格可完整显示。
- **索引管理页面布局**：索引表格铺满整个右侧工作区宽度，不再剩余一半空白。
- **任意请求页面布局**：将「格式化 JSON」移入请求体卡片，移除重复发送按钮仅保留一个「发送请求」，并补充 count 相关预置（`_cat/count`、`_count`、索引 `_count`）、集群设置水位线查询与 `_nodes/stats/fs`。
- **测试稳定性**：修复自更新测试在 macOS `/private/var` 符号链接路径下的断言。
- **侧边栏索引对齐**：侧边栏索引名称与字母跳转条统一右缩进到同一列，健康圆点与上方「索引管理」文字对齐。
