# Changelog

## 未发布

### 新增 / 改进

- **集群概览**：新增集群信息卡（集群名称、UUID、版本与 Lucene、主节点、索引打开 / 关闭数、分片统计、文档与已删除、存储、抓取时间）；节点表新增堆内存、内存、CPU、负载、磁盘与运行时长（合并 `_nodes/stats/jvm,os,fs`）；未就绪分片表展示原因与持续时长；新增全部分片表（关键字过滤、只看未就绪）与分片详情 / 节点详情对话框；分片详情接入 `POST _cluster/allocation/explain` 在线诊断（`can_allocate`、未分配信息、逐节点 deciders 解释、原始响应 JSON 展开）。
- **索引管理**：移除查询与排序交互，提示改用“结构化查询”或“任意请求”。
- **结构化查询**：索引改为下拉选择（`_all（全部索引）` 与集群中未关闭索引），切换索引自动重新加载字段。
- **文档详情**：支持关键字搜索高亮（匹配计数、上一个 / 下一个、当前高亮）、表格视图逐字段查看与单字段复制、JSON 原始视图切换。
- **任意请求**：响应结果支持导出为 `.json` / `.txt`；预置命令新增 `_cat/allocation`、`_cat/thread_pool`、线程池统计、待处理任务、分片恢复进度、分配诊断、`_cluster/reroute?retry_failed=true` 等低风险诊断命令。

## 0.1.0 — 2026-12-17

首个版本：将 elasticsearch-head（`webbrowser/es`）Chrome 扩展改写为 Go + MyGo Native UI 原生桌面客户端。

### 新增

- **连接管理**：多连接、分步测试连接（配置校验 / 节点握手 / 集群健康）、Basic 与 API Key 认证、跳过 TLS 校验、多地址故障转移、请求超时、编辑 / 复制 / 删除保护与防误关闭弹窗。
- **集群概览**：集群健康统计卡片、节点表、别名列表、索引预览、未就绪分片列表；顶栏与状态栏实时显示健康、节点数、版本与索引数。
- **索引管理**：可过滤索引表，新建索引，行右键菜单支持浏览文档、管理别名、测试分词（`_analyze`）、Refresh、Flush、Optimize（Force Merge）、打开 / 关闭索引、删除索引（二次确认）。
- **文档浏览**：`query_string` 查询、每页条数、排序字段与升降序、虚拟化命中表格、分页、选中文档 `_source` 详情、复制与 JSON / CSV 导出。
- **结构化查询**：bool 条件构建器（`must` / `must_not` / `should`、字段类型感知操作符、range / exists / missing / match_all）、DSL 预览、表格 / JSON / `_source` 视图、复制与导出。
- **任意请求**：任意 HTTP 方法 / 路径 / JSON 请求体、实时 JSON 校验、格式化、预置请求菜单、请求历史（去重并持久化）、格式化响应与复制。
- **外观与国际化**：浅色 / 深色 / 跟随系统主题；中文 / English 全量切换。
- **运维能力**：调试模式与 `debug.log`、在线更新（稳定版 / 预发布版 / 自定义更新源 / 访问 Token / 原生签名自更新）、原子写存储与 `0600` 凭据隔离。
- **存储文件**：`connections.json`、`credentials.json`、`preferences.json`、`request_history.json`，支持 `ESDUO_HOME` 覆盖配置目录。
- **测试**：`es`、`storage`、`i18n`、`update`、`ui` 各包单元测试与 MyGo Tester 无窗口 UI 测试。
