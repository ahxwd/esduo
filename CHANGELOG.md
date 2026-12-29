# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## v0.2.3 (2026-12-29)

### English

#### New Features
- **Multi-condition table filtering**: every table across the app now carries Filter and Sort controls at its top right. The filter popover supports adding multiple conditions combined with AND / OR, selecting a field and operator per condition (contains, not contains, equals, not equals, starts with, ends with, greater / greater-equal / less / less-equal, regex, empty / not empty), live filtering as you type, an active-condition count and a filtered row summary.
- **Multi-column sorting**: the sort popover manages ordered sort keys with ascending / descending direction, priority up / down and add / remove actions. Clicking sortable table headers updates the same sort state, and Shift / Cmd-click adds extra sort columns.
- **Filter and sort coverage across all tables**: cluster overview cards (nodes, disks, shard distribution, unready shards, all shards, index preview), index management, node detail disks, index detail shards, analyzer tokens, document browser and structured query results, document detail fields and Any Request response tables all support the same filter and sort workflow.
- **Copyable details and dialogs**: detail dialogs, key-value detail rows, read-only JSON / log views and table cells can now be selected, copied with Cmd/Ctrl+C and right-click Copy / Select All, covering node, shard and index details, settings, changelog and result tables.
- **Cluster-grouped top tabs**: the top tab strip groups open tabs by cluster connection; each group shows the connection status dot, environment badge, name and tab count, and clicking any tab automatically switches the active profile and sidebar group.
- **Top settings action**: a settings button now sits beside the new-connection and sidebar-collapse actions in the merged top chrome row, while the status-bar settings anchor remains available.

#### Improvements
- **KafkaDuo-style status bar**: adopted KafkaDuo's bottom status bar layout — disambiguated connection title with environment and read-only badges, connection state, wide-window active-tab and index context, auto-lock status, process RSS / CPU sampling with throttled refresh, one-click memory release with result toast / notification, and the fixed all-tabs / notifications / settings / lock anchors.
- **Process monitor**: added cross-platform process CPU and resident-memory sampling (Linux, macOS, Windows and fallback) with a 2-second interval and throttled signal updates so the status bar stays current without extra redraws.
- **Field-aware numeric filtering and sorting**: numeric comparisons and sorting use raw values behind formatted cells (byte sizes, document counts, percentages and uptime) while text filters also match raw state codes and aliases, keeping database-style queries accurate on human-readable columns.
- **Bilingual UI and documentation**: new controls, popovers, operators, tab groups and status bar labels are translated in Chinese and English; the in-app changelog, README badges / features, user guides and website release pages are updated for v0.2.3.
- **Native macOS window controls**: macOS now uses the system red / yellow / green traffic lights instead of the app-drawn window buttons; dialogs and the lock screen keep the native controls usable.
- **Unified release packaging**: every target now ships a standalone binary, a portable package and an installer, with the platform and architecture named in every asset.
- **Test coverage**: added unit and UI tests for multi-condition AND / OR filtering, numeric comparisons, regex and empty checks, multi-column sorting, header-click synchronization, detail / table copy selection, cluster-grouped tab switching and the status bar resource / memory release controls.

#### Fixes
- No bug fixes in this release.

### 中文

#### 新功能
- **多条件表格筛选**：全应用所有表格右上角新增「筛选」与「排序」控件。筛选面板支持添加多个条件并以 AND / OR 组合，每个条件可选择字段与运算符（包含、不包含、等于、不等于、开头是、结尾是、大于 / 大于等于 / 小于 / 小于等于、正则匹配、为空 / 不为空），输入即时过滤，并显示生效条件数与命中行数。
- **多列排序**：排序面板支持按优先级管理多个排序字段，可切换升序 / 降序、上移 / 下移调整顺序以及增删条件；点击可排序表头会同步更新同一份排序状态，按住 Shift 或 Cmd 点击表头可追加多列排序。
- **全部表格统一支持**：集群概览各卡片（节点、磁盘、分片分布、未就绪分片、全部分片、索引概览）、索引管理、节点详情磁盘、索引详情分片、分词结果、文档浏览与结构化查询结果、文档详情字段以及任意请求响应表格均使用同一套筛选与排序交互。
- **详情与对话框开放复制**：详情对话框、键值详情行、只读 JSON / 日志视图与表格单元格均支持拖选、Cmd/Ctrl+C 复制以及右键「复制 / 全选」，覆盖节点、分片与索引详情、设置、更新日志及结果表格。
- **顶部标签按集群分组**：顶部标签栏按连接集群分组展示已打开标签，每个分组显示连接状态点、环境徽标、连接名与标签数；点击任意标签自动切换到所属连接及对应侧边栏分组。
- **顶部设置入口**：在合并顶栏的新建连接与收起 / 展开侧边栏按钮旁新增设置按钮，同时保留底部状态栏的设置入口。

#### 提升
- **参考 KafkaDuo 的底部状态栏**：对齐 KafkaDuo 底部状态栏设计——左侧显示去重连接标题、环境与只读徽标及连接状态，宽屏显示当前标签与索引上下文、自动锁定状态，新增进程 RSS / CPU 采样与节流刷新、一键释放内存及结果通知，右侧保留全部标签 / 通知中心 / 设置 / 锁定锚点。
- **进程监控**：新增跨平台进程 CPU 与常驻内存采样（Linux / macOS / Windows 及回退实现），2 秒采样并按阈值节流刷新，避免空闲时频繁重绘。
- **字段感知的数值筛选与排序**：数值比较与排序使用格式化单元格背后的原始值（字节大小、文档数、百分比与运行时长），文本筛选同时匹配原始状态码与别名，使数据库风格的查询在可读展示列上同样准确。
- **中英文界面与文档同步**：新增控件、面板、运算符、标签组与状态栏文案均已补齐中英文；同步更新应用内更新日志、README 徽章与功能列表、使用手册以及官网版本页与更新日志。
- **macOS 原生窗口控制按钮**：macOS 改用系统原生红黄绿交通灯按钮，移除应用内自绘的三个按钮；对话框与锁屏下仍可直接使用原生控制按钮。
- **统一发布构建产物**：每个平台构建现在同时产出独立二进制、便携包与安装包，所有产物名称均带平台与架构标识。
- **测试覆盖**：新增单元测试与界面测试，覆盖多条件 AND / OR 筛选、数值比较、正则与空值判断、多列排序、表头点击同步、详情 / 表格拖选复制、标签按集群分组切换，以及状态栏资源与内存释放控件。

#### 修复
- 本次发布无缺陷修复。
