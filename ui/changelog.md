# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## Unreleased

### English

#### Table filtering and sorting
- **Multi-condition table filter**: every table across the app now carries Filter and Sort controls at its top right. The filter popover supports multiple conditions combined with AND / OR, per-condition fields, operators (contains, not contains, equals, not equals, starts with, ends with, comparison, regex, empty / not empty) and live filtering with matching row counts.
- **Multi-column sorting**: the sort popover manages ordered sort keys with ascending / descending direction, priority up / down, and add / remove actions; clicking sortable table headers also updates the same sort state, with Shift / Cmd-click adding extra columns.

### 中文

#### 表格筛选与排序
- **多条件表格筛选**：全应用所有表格右上角新增「筛选」与「排序」控件。筛选面板支持添加多个条件并以 AND / OR 组合，每个条件可选择字段与运算符（包含、不包含、等于、不等于、开头是、结尾是、比较、正则、为空、不为空），输入即实时过滤并显示命中数量。
- **多列排序**：排序面板支持按优先级管理多个排序字段、切换升序 / 降序、上下调整顺序以及增删条件；点击可排序表头也会同步更新同一份排序状态，按住 Shift 或 Cmd 点击表头可追加多列排序。

## v0.2.2 (2026-12-27)

### English

#### Index details, per-disk usage and shard distribution
- **Index details dialog**: the index table and context menu gain Index details, showing basic index attributes plus every `GET {index}/_settings?flat_settings=true` setting (refresh interval, creation time, UUID, created version, store type, codec, routing / allocation, etc.) with copy / raw JSON view, and a shard disk location table derived from the nodes' `fs.data[]` paths and mount points.
- **Per-disk usage**: nodes now collect each `_nodes/stats/fs` `fs.data[]` entry; the node detail dialog shows a per-disk capacity table and the cluster overview adds a collapsible Disks card listing every node's disks with path, mount point, type, total, used, available and usage percentage.
- **Shard distribution matrix**: the cluster overview adds a collapsible node × index matrix rendering shards as small coloured squares — green STARTED, yellow initializing / recovering, blue relocating, grey unassigned; solid squares are primaries and tinted squares replicas, with the shard number inside, hover tooltips for state / reason, click-to-open shard details with allocation diagnostics, dynamic column widths, and an unassigned row at the end.

#### In-app online updates and concise UI
- **In-app online updates**: when a newer release is found, EsDuo downloads and installs it in place instead of only opening the release page — signed builds prefer the MyGo native updater; other builds select the platform installer or portable package, download through an optional HTTPS mirror with automatic GitHub fallback, always verify the official SHA-256 checksum (from release metadata or `SHA256SUMS.txt`), show download / install phases with byte progress, and offer an immediate restart after installation.
- **Simplified UI copy**: long settings, form and page explanations fold automatically into label tooltips, redundant page hints were removed and the duplicate query-field refresh button was dropped, keeping pages compact while full explanations remain one hover away.
- **Any Request prefilled API address**: the API address field is prefilled with the active cluster node (for example `http://127.0.0.1:9200/_search`) instead of repeating the address in the page header; presets and history rewrite relative paths against the current node, full URLs are validated against the connection's configured nodes before sending (preventing credentials from leaving for other hosts), and the address follows reconnects.

#### Security and reliability hardening
- **Read-only Any Request blocks mutation POSTs**: read-only connections now also reject mutation-capable `POST` endpoints (`_delete_by_query`, `_update_by_query`, `_bulk`, `_doc`, `_close`, `_refresh`, `_aliases`, `_cluster/settings`, `_reindex`, `_snapshot`, …); only known read-only `POST` search / lookup / analysis endpoints (`_search`, `_count`, `_mget`, `_analyze`, `_explain`, …) remain allowed.
- **Credential and transport hardening**: node URLs with embedded username / password are rejected without echoing the secret; TLS 1.2 is the minimum version; the config directory is tightened to `0700` even when it already existed.
- **Per-connection request history**: Any Request history entries carry their profile ID and load / save per connection so two clusters never share, leak or overwrite each other's history.
- **UI rendering performance guard**: added a large-cluster overview rendering test and benchmark (30 nodes / 60 indices / 481 shards / 60 disks) plus multi-cluster UI tab isolation and concurrent credential-auth isolation tests.

#### Index and result search
- **Index search covers aliases**: the index management filter and sidebar index search match both index names and aliases.
- **Any Request table / JSON views**: console responses can switch between JSON and table views. `_search` responses project `hits.hits` with `_index` / `_id` / `_score` and flattened `_source` columns; arrays of objects become rows and plain objects flatten into field / value rows, with row/column safety caps. Table cells are filterable by keyword with glyph-level highlighting.
- **Find in results without a browser**: the structured query JSON view and Any Request JSON view show keyword occurrence counts with previous / next match navigation that scrolls the current match into view; `Ctrl+F` focuses the result search field in both pages. Table views continue to filter rows and highlight matches.

#### License and compliance
- **License switched to AGPL-3.0**: EsDuo is now licensed under the GNU Affero General Public License v3.0 (AGPL-3.0-or-later), matching KafkaDuo. The root `LICENSE` now carries the full AGPL v3.0 text and all Go source files include the AGPL-3.0-or-later copyright/SPDX header.
- **Third-party notices and license gate**: added `THIRD_PARTY_NOTICES.md` documenting the license attribution of every direct, indirect and transitive Go module with full license texts, plus `scripts/check-licenses.sh` to verify the module graph against the notices. README badges and license sections, website copy, generated docs pages, the in-app About page and user guides now reflect AGPL-3.0.

### 中文

#### 索引详情、逐盘占用与分片分布
- **索引详情对话框**：索引表与右键菜单新增「索引详情」，展示索引基本信息与 `GET {index}/_settings?flat_settings=true` 全部设置（刷新间隔、创建时间、UUID、创建版本、存储类型、codec、路由 / 分配等），支持复制 / 查看原始设置 JSON，并根据节点 `fs.data[]` 数据目录 / 挂载点显示分片磁盘位置表。
- **逐盘占用**：节点采集 `_nodes/stats/fs` 的每个 `fs.data[]` 条目；节点详情展示逐盘容量明细，集群概览新增可折叠「磁盘（Disks）」卡片，逐块列出节点、磁盘路径、挂载点、类型、总容量、已用、可用与使用率。
- **分片分布矩阵**：集群概览新增可折叠的节点 × 索引矩阵，用彩色小方块表示分片——绿色 STARTED、黄色初始化 / 恢复中、蓝色迁移中、灰色未分配；实心方块为主分片、浅色为副本，方块内显示分片号，悬停显示状态 / 原因，点击方块打开分片详情与分配诊断，列宽自适应分片数，未分配分片单独占最后一行。

#### 应用内在线更新与精简界面
- **应用内在线更新**：发现新版本后可在应用内直接下载并覆盖安装，不再只打开发布页面——签名构建优先使用 MyGo 原生自更新；其余构建自动选择当前平台的安装包或便携包，支持可选 HTTPS 下载镜像并自动回退 GitHub 直连，始终使用官方 SHA-256 校验值（发布元数据或 `SHA256SUMS.txt`）验证，展示下载 / 安装阶段与字节进度，安装完成后可立即重启。
- **精简 UI 文案**：设置项、表单与页面的长说明自动折叠到标签 Tooltip，移除冗余页面提示与重复的查询字段刷新按钮，页面保持紧凑，完整说明仍可悬停查看。
- **任意请求接口地址自动带入集群**：接口地址文本框自动带入当前打开集群的节点地址（如 `http://127.0.0.1:9200/_search`），不再在页面顶栏重复显示；预置请求与历史记录会按当前节点补全相对路径，发送前校验完整 URL 必须指向当前连接配置的节点（避免凭据发送到其它主机），重连后地址自动同步。

#### 安全性与可靠性加固
- **只读任意请求拦截写 POST**：只读连接进一步拦截会修改状态的 `POST` 端点（`_delete_by_query`、`_update_by_query`、`_bulk`、`_doc`、`_close`、`_refresh`、`_aliases`、`_cluster/settings`、`_reindex`、`_snapshot` 等），仅放行已知只读查询 / 检索 / 分析类 `POST`（`_search`、`_count`、`_mget`、`_analyze`、`_explain` 等）。
- **凭据与传输加固**：拒绝在节点地址中内嵌用户名 / 密码且报错不回显凭据；TLS 最低版本设为 1.2；配置目录即使已存在也收紧为 `0700` 权限。
- **请求历史按连接隔离**：任意请求历史记录写入 profile_id 并按连接分别加载 / 保存，多集群之间不会互相显示、泄漏或覆盖历史。
- **UI 绘制性能门禁**：新增大型集群概览渲染测试与基准（30 节点 / 60 索引 / 481 分片 / 60 磁盘），并补充多集群 UI 标签隔离与并发凭据认证隔离测试。

#### 索引与结果搜索
- **索引搜索支持别名**：索引管理过滤框与侧边栏索引搜索同时匹配索引名称与别名。
- **任意请求 JSON / 表格视图**：控制台响应可在 JSON 与表格之间切换。`_search` 响应自动展开 `hits.hits` 的 `_index` / `_id` / `_score` 与扁平化 `_source` 列；对象数组按行展开，普通对象展平为字段 / 值行，并带行列安全上限。表格单元格支持关键字过滤与字形级高亮。
- **无浏览器环境的结果查找**：结构化查询 JSON 视图与任意请求 JSON 视图显示关键字出现次数，支持上一个 / 下一个命中跳转并将当前命中滚入视野；两个页面均可用 `Ctrl+F` 聚焦结果搜索框。表格视图继续支持按关键字过滤行并高亮命中。

#### 开源协议与合规声明
- **开源协议切换为 AGPL-3.0**：EsDuo 现采用与 KafkaDuo 一致的 GNU Affero General Public License v3.0（AGPL-3.0-or-later）。根目录 `LICENSE` 已替换为完整 AGPL v3.0 文本，全部 Go 源码文件补充 AGPL-3.0-or-later 版权与 SPDX 头。
- **第三方依赖声明与许可证检查**：新增 `THIRD_PARTY_NOTICES.md`，记录全部直接 / 间接 / 传递 Go 模块的许可归属并附完整许可证文本；新增 `scripts/check-licenses.sh` 对模块图与声明进行核查。README 徽章与许可证章节、官网文案、生成的文档页面、应用内「关于」页及使用手册均已同步为 AGPL-3.0。
