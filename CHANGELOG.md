# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## v0.2.1 (2026-12-21)

### English

#### Connection address display
- **Configured address everywhere**: the cluster info card, node table, shard tables, node detail and shard detail dialogs now show the connection's configured address instead of the pod-internal host / IP / transport address reported by `_nodes` and `_cat/shards`. Hover tooltips no longer reveal cluster-internal addresses either; the reported internal host / IP / transport address only appears in the detail dialogs under explicit "cluster-internal" labels for diagnostics, so K8s / NAT deployments never show unreachable internal addresses in the main views.

#### Environment tags, warning border and read-only mode (KafkaDuo parity)
- **Environment badges**: connection rows in the sidebar show the environment tag (Dev / Test / Staging / Prod) plus a warning colour dot; the top bar repeats the badge, and a coloured guard strip is drawn at the very top of the workspace (prod red, staging orange, test green by default, overridable per connection).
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

### 中文

#### 连接地址展示
- **统一显示配置地址**：集群信息卡、节点表、分片表、节点详情与分片详情改为显示连接配置的地址，不再显示 `_nodes` / `_cat/shards` 返回的 pod 内网主机 / IP / 传输地址；悬浮提示也不再出现集群内网地址，集群上报的内网主机 / IP / 传输地址仅在详情对话框中以明确的"集群内网"标注保留用于诊断，K8s / NAT 场景下主界面不再出现不可达的内网地址。

#### 环境标识、警戒边框与只读模式（对齐 KafkaDuo）
- **环境徽章**：侧边栏连接行显示环境标识（开发 / 测试 / 预发 / 生产）与警戒色圆点；顶栏重复显示徽章，工作区顶部绘制彩色警戒边框（默认生产红色、预发橙色、测试绿色，可按连接覆盖）。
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
