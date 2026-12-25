# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## v0.2.1 (2026-12-25)

### English

#### Connection address display
- **Configured address everywhere**: the cluster info card, node table, shard tables, node detail and shard detail dialogs now show the connection's configured address instead of the pod-internal host / IP / transport address reported by `_nodes` and `_cat/shards`. Hover tooltips no longer reveal cluster-internal addresses either; the reported internal host / IP / transport address only appears in the detail dialogs under explicit "cluster-internal" labels for diagnostics, so K8s / NAT deployments never show unreachable internal addresses in the main views.

#### Environment tags, warning border and read-only mode (KafkaDuo parity)
- **Environment badges**: connection rows in the sidebar show the environment tag (Dev / Test / Staging / Prod) plus a single status dot that folds in the warning colour once connected; a coloured guard strip is drawn at the very top of the workspace (prod red, staging orange, test green by default, overridable per connection).
- **Read-only mode**: connections can be locked read-only in the connection editor; the sidebar and top bar show a "Read-only" pill, and the state layer blocks index creation / deletion, open / close, refresh, flush, Force Merge, alias changes and PUT / DELETE / PATCH in Any Request before any network call.
- **Connection editor**: a new "Environment & safety" card with the environment tag, warning border colour and read-only switch; profiles persist `env`, `env_color` and `read_only` and older configs stay valid.

#### Result search with keyword highlighting
- **Search inside results**: both the structured query page and the Any Request console have an in-results search box. The structured query table hides rows that do not match the keyword (matched across index, id and _source) and reports "n / total hits"; the console counts occurrences of the keyword in the response body.
- **Keyword highlighting**: matches are highlighted with a marker background at glyph level (RichText spans) in result tables, the _source view, JSON output and console response bodies. Safety caps (512 KiB text / 4 000 matches per block) keep pathological payloads from stalling the UI.

#### Query and console behaviour
- **Structured query no longer fires on entry**: opening the page loads nothing but the field mappings; the search runs only when the user clicks 搜索.
- **Console shows the target address**: the configured cluster address is always visible in the header before any request is sent.

#### Bulk import and boundary hardening
- **BulkUpsertProfiles**: a new one-pass import primitive persists the connection list once instead of rewriting the file per profile (measured 140 000+ records/s vs ~17/s for the per-call path), ready for future batch-import features.
- **Boundary test suite**: multi-cluster isolation (same index name across clusters cannot bleed state between tabs, runtimes, consoles, connection states) and scale tests (1 000 folders, 100 000 folder names, 1 000 sequential upserts, a 200 000-connection file loading in ~0.3 s, 50 000-record bulk import) all pass; no panic, no cross-cluster leaks, no cap on folders or connections.

#### Interface, layout and settings refresh
- **Merged window chrome and status anchors**: the title bar and tab strip now share one 38px row with platform-aware window-control slots, and the duplicate connection context bar is gone. Tabs gain close-current / close-left / close-right context actions; the 28px status bar hosts fixed [All tabs] [Notifications] [Settings] [Lock] anchors, with a searchable all-tabs switcher and an in-memory notification center for update, connection-failure and config-load events.
- **Design tokens and font scaling**: five semantic font sizes, a 4-point spacing grid, 28px control rows and 22px tree rows replace ad-hoc values, guarded by a test that rejects raw font sizes and off-grid gaps. A new font-size preference scales interface text from 80% to 140%.
- **Overview and index pages**: clickable health diagnostic counters filter the shard table and jump to anomalies; the index preview and index management share RED / YELLOW / closed filter chips; tables hug their row count with narrow-window caps and internal scrolling; cards collapse with a compact 22px chevron; index management gains an index-name filter.
- **Sidebar and connection editor**: folder creation is now inline at the bottom of the sidebar; index search becomes a toggleable row; tree rows use a compact 22px height; a single status dot folds in the environment colour when connected. The connection editor widens to 860px with grouped sections, a folder selector and inline field validation.
- **Settings as a workspace page**: settings now open as an independent workspace page (the sidebar and status anchors stay interactive) instead of a modal dialog.
- **Safer new-connection defaults**: new connections start as production (red guard strip) and read-only; users opt in to writes explicitly.

#### Packaging and user guide
- **Portable packages**: `scripts/build-all.sh` now builds a portable no-install package alongside each installer (macOS `.app` zip, Windows portable zip, Linux `.tar.gz`) and accepts explicit `GOOS/GOARCH` targets. GitHub Actions runs the same script per target, uploads both installers and portable packages, and publishes a combined `SHA256SUMS.txt`.
- **Bilingual user guide**: added `docs/guide.md` and `docs/guide.en.md`, and generated standalone site pages at `/docs` and `/zh/docs` with 11 chapters and screenshots in both languages, linked from homepage navigation, footer and download sections.


#### License and compliance
- **License switched to AGPL-3.0**: EsDuo is now licensed under the GNU Affero General Public License v3.0 (AGPL-3.0-or-later), matching KafkaDuo. The root `LICENSE` now carries the full AGPL v3.0 text and all Go source files include the AGPL-3.0-or-later copyright/SPDX header.
- **Third-party notices and license gate**: added `THIRD_PARTY_NOTICES.md` documenting the license attribution of every direct, indirect and transitive Go module with full license texts, plus `scripts/check-licenses.sh` to verify the module graph against the notices. README badges and license sections, website copy, generated docs pages, the in-app About page and user guides now reflect AGPL-3.0.

#### Index and result search
- **Index search covers aliases**: the index management filter and sidebar index search match both index names and aliases.
- **Any Request table / JSON views**: console responses can switch between JSON and table views. `_search` responses project `hits.hits` with `_index` / `_id` / `_score` and flattened `_source` columns; arrays of objects become rows and plain objects flatten into field / value rows, with row/column safety caps. Table cells are filterable by keyword with glyph-level highlighting.
- **Find in results without a browser**: the structured query JSON view and Any Request JSON view show keyword occurrence counts with previous / next match navigation that scrolls the current match into view; `Ctrl+F` focuses the result search field in both pages. Table views continue to filter rows and highlight matches.

#### Index details, per-disk usage and shard distribution
- **Index details dialog**: the index table and context menu gain Index details, showing basic index attributes plus every `GET {index}/_settings?flat_settings=true` setting (refresh interval, creation time, UUID, created version, store type, codec, routing / allocation, etc.) with copy / raw JSON view, and a shard disk location table derived from the nodes' `fs.data[]` paths and mount points.
- **Per-disk usage**: nodes now collect each `_nodes/stats/fs` `fs.data[]` entry; the node detail dialog shows a per-disk capacity table and the cluster overview adds a collapsible Disks card listing every node's disks with path, mount point, type, total, used, available and usage percentage.
- **Shard distribution matrix**: the cluster overview adds a collapsible node × index matrix rendering shards as small coloured squares — green STARTED, yellow initializing / recovering, blue relocating, grey unassigned; solid squares are primaries and tinted squares replicas, with the shard number inside, hover tooltips for state / reason, click-to-open shard details with allocation diagnostics, dynamic column widths, and an unassigned row at the end.

### 中文

#### 连接地址展示
- **统一显示配置地址**：集群信息卡、节点表、分片表、节点详情与分片详情改为显示连接配置的地址，不再显示 `_nodes` / `_cat/shards` 返回的 pod 内网主机 / IP / 传输地址；悬浮提示也不再出现集群内网地址，集群上报的内网主机 / IP / 传输地址仅在详情对话框中以明确的"集群内网"标注保留用于诊断，K8s / NAT 场景下主界面不再出现不可达的内网地址。

#### 环境标识、警戒边框与只读模式（对齐 KafkaDuo）
- **环境徽章**：侧边栏连接行显示环境标识（开发 / 测试 / 预发 / 生产），连接后状态点直接使用环境警戒色；工作区顶部绘制彩色警戒边框（默认生产红色、预发橙色、测试绿色，可按连接覆盖）。
- **只读模式**：连接编辑器可将连接锁定为只读；侧边栏与顶栏显示"只读"徽章，状态层在任何网络请求发出前拦截索引创建 / 删除、打开 / 关闭、Refresh、Flush、Force Merge、别名变更以及任意请求中的 PUT / DELETE / PATCH。
- **连接编辑器**：新增"环境与安全"卡片，包含环境标识、警戒边框颜色与只读开关；连接配置持久化 `env`、`env_color`、`read_only` 字段，旧配置完全兼容。

#### 结果搜索与关键字高亮
- **结果内搜索**：结构化查询页与任意请求页均新增结果搜索框。结构化查询表格隐藏不匹配关键字的行（匹配索引、_id 与 _source）并显示"n / 总数 命中"；任意请求统计关键字在响应体中的出现次数。
- **关键字高亮**：命中关键字以荧光背景在字形级别高亮（RichText spans），覆盖结果表格、_source 视图、JSON 输出与任意请求响应体。安全上限（单块文本 512 KiB / 4 000 次命中）防止超大响应拖慢界面。

#### 查询与请求行为
- **结构化查询进入不再自动请求**：打开页面只加载字段映射，点击"搜索"才发起查询。
- **任意请求常驻显示目标地址**：发送前即可看到请求发往的集群配置地址。

#### 批量导入与边界加固
- **BulkUpsertProfiles**：新增单趟批量导入原语，整批连接只落盘一次而非逐条重写文件（实测 14 万条/秒以上，逐条路径约 17 条/秒），供后续批量导入功能使用。
- **边界测试套件**：多集群隔离（跨集群同名索引不会在标签页、运行时、控制台、连接状态之间串数据）与规模测试（1 000 个文件夹、10 万条文件夹名、1 000 次顺序保存、20 万连接文件约 0.3 秒加载、5 万条批量导入）全部通过；无 panic、无跨集群泄漏，文件夹与连接数量均无上限。

#### 界面布局与设置中心升级
- **合并窗口顶栏与状态栏锚点**：标题栏与标签栏合并为单行 38px 顶栏，并按平台预留窗口控制按钮安全区，移除重复的连接上下文栏。标签右键可关闭当前 / 左侧全部 / 右侧全部；28px 状态栏固定 [全部标签] [通知中心] [设置] [锁定] 锚点，新增可搜索的全部标签切换浮层与聚合更新、连接失败、配置读取失败的内存通知中心。
- **设计令牌与字体缩放**：统一 5 档语义字号、4 点间距网格、28px 控件行高与 22px 树行，并新增拒绝裸字号和离线间距的门禁测试；新增 80%–140% 的字体大小设置。
- **概览与索引页**：健康诊断计数可点击筛选分片表并定位异常；索引概览与索引管理共享 RED / YELLOW / 关闭筛选芯片；表格按行数自适应高度并支持窄窗口上限与表内滚动；卡片使用 22px 紧凑折叠箭头；索引管理新增按索引名过滤。
- **侧边栏与连接编辑器**：新建文件夹改为侧边栏底部内联输入；索引搜索改为可开关的临时行；树行统一 22px 紧凑高度；连接后的状态点合并环境警戒色。连接编辑器加宽至 860px，按卡片分组，新增分组选择与字段就地校验。
- **设置独立页面**：设置中心从模态弹窗改为独立工作区页面，侧边栏与状态栏锚点保持可交互。
- **更安全的新建连接默认值**：新建连接默认标记为生产环境（红色警戒条）并开启只读模式，写操作需用户主动开启。

#### 便携打包与使用手册
- **便携包**：`scripts/build-all.sh` 现在会在每个安装包之外同时生成免安装便携包（macOS `.app` zip、Windows 便携 zip、Linux `.tar.gz`），并支持显式指定 `GOOS/GOARCH` 目标。GitHub Actions 对每个平台目标运行同一脚本，同时上传安装包与便携包，并发布汇总的 `SHA256SUMS.txt`。
- **双语使用手册**：新增 `docs/guide.md` 与 `docs/guide.en.md`，并在官网生成中英文独立手册页面 `/docs` 与 `/zh/docs`（11 个章节、中英文对照截图），入口已加入首页导航、页脚与下载区。

#### 开源协议与合规声明
- **开源协议切换为 AGPL-3.0**：EsDuo 现采用与 KafkaDuo 一致的 GNU Affero General Public License v3.0（AGPL-3.0-or-later）。根目录 `LICENSE` 已替换为完整 AGPL v3.0 文本，全部 Go 源码文件补充 AGPL-3.0-or-later 版权与 SPDX 头。
- **第三方依赖声明与许可证检查**：新增 `THIRD_PARTY_NOTICES.md`，记录全部直接 / 间接 / 传递 Go 模块的许可归属并附完整许可证文本；新增 `scripts/check-licenses.sh` 对模块图与声明进行核查。README 徽章与许可证章节、官网文案、生成的文档页面、应用内「关于」页及使用手册均已同步为 AGPL-3.0。

#### 索引与结果搜索
- **索引搜索支持别名**：索引管理过滤框与侧边栏索引搜索同时匹配索引名称与别名。
- **任意请求 JSON / 表格视图**：控制台响应可在 JSON 与表格之间切换。`_search` 响应自动展开 `hits.hits` 的 `_index` / `_id` / `_score` 与扁平化 `_source` 列；对象数组按行展开，普通对象展平为字段 / 值行，并带行列安全上限。表格单元格支持关键字过滤与字形级高亮。
- **无浏览器环境的结果查找**：结构化查询 JSON 视图与任意请求 JSON 视图显示关键字出现次数，支持上一个 / 下一个命中跳转并将当前命中滚入视野；两个页面均可用 `Ctrl+F` 聚焦结果搜索框。表格视图继续支持按关键字过滤行并高亮命中。

#### 索引详情、逐盘占用与分片分布
- **索引详情对话框**：索引表与右键菜单新增「索引详情」，展示索引基本信息与 `GET {index}/_settings?flat_settings=true` 全部设置（刷新间隔、创建时间、UUID、创建版本、存储类型、codec、路由 / 分配等），支持复制 / 查看原始设置 JSON，并根据节点 `fs.data[]` 数据目录 / 挂载点显示分片磁盘位置表。
- **逐盘占用**：节点采集 `_nodes/stats/fs` 的每个 `fs.data[]` 条目；节点详情展示逐盘容量明细，集群概览新增可折叠「磁盘（Disks）」卡片，逐块列出节点、磁盘路径、挂载点、类型、总容量、已用、可用与使用率。
- **分片分布矩阵**：集群概览新增可折叠的节点 × 索引矩阵，用彩色小方块表示分片——绿色 STARTED、黄色初始化 / 恢复中、蓝色迁移中、灰色未分配；实心方块为主分片、浅色为副本，方块内显示分片号，悬停显示状态 / 原因，点击方块打开分片详情与分配诊断，列宽自适应分片数，未分配分片单独占最后一行。
