# EsDuo

![version](https://img.shields.io/badge/version-0.2.3-blue)
![Go](https://img.shields.io/badge/Go-1.27.3-00ADD8)
![platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)
![UI](https://img.shields.io/badge/UI-MyGo%20Native-6E56CF)
![languages](https://img.shields.io/badge/languages-%E4%B8%AD%E6%96%87%20%7C%20English-green)
![license](https://img.shields.io/badge/license-AGPL--3.0-blue)

**EsDuo 是一个基于 Go + MyGo Native UI 的跨平台 Elasticsearch 桌面客户端** —— 原生 GPU 渲染、零 WebView、纯 Go 无 cgo，覆盖 macOS / Windows / Linux。

EsDuo 把 Chrome 扩展版 **elasticsearch-head**（`webbrowser/es`）的集群概览、索引管理、文档浏览、结构化查询与任意 REST 请求功能，重写为参考 KafkaDuo 技术栈与架构风格的原生桌面应用，并补齐了多连接管理、凭据隔离存储、中英双语、多套扁平主题与预览卡片、带生物识别的应用锁、分类设置中心、调试日志与在线更新。

[English](README.md) · [官网](https://esduo.pages.dev/) · [使用手册](https://esduo.pages.dev/zh/docs) · [Releases](https://github.com/ahxwd/esduo/releases)

---

## 功能特性

### 连接管理

- **KafkaDuo 风格侧边栏**：顶部连接搜索框与实时统计（`2 个连接 · 1 个在线` / `匹配 1 / 2 个连接`），单行连接项（箭头、状态点、名称、连接中 spinner 与 `⋯` 生命周期菜单），右键菜单提供展开 / 收起、连接 / 重连 / 断开、编辑、复制、复制名称 / 地址、移动到文件夹与删除；双击断开的连接可直接连接。
- **可折叠树**：连接展开后显示集群（集群概览）、索引（索引管理 + 可开关的索引搜索行与刷新）与查询与请求（结构化查询、任意请求）三个可折叠分组；树行 22px 紧凑高度，支持一键全部展开 / 收起；连接后状态点直接使用环境警戒色。
- **连接文件夹**：在侧边栏底部内联输入新建文件夹（不弹模态框），右键文件夹可重命名 / 删除；把连接拖到文件夹即可按环境 / 团队 / 项目分组，拖回顶层或右键空白区域新建连接 / 文件夹；搜索时保留有匹配项的文件夹并自动展开。
- **多连接并存**：每个连接拥有独立运行时会话（健康状态、节点与索引导航树、任意请求历史草稿），切换与断开互不影响。
- **环境标识与只读模式**：新建连接默认标记为生产环境（红色警戒边框）并开启只读模式，写操作需在连接编辑器中主动关闭只读。可为每个连接标记开发 / 测试 / 预发 / 生产环境并覆盖警戒色；徽章显示在侧边栏，工作区顶部绘制彩色警戒边框（默认生产红色、预发橙色、测试绿色）。只读连接显示「只读」徽章，并在任何网络请求发出前拦截索引创建 / 删除、打开 / 关闭、Refresh、Flush、Force Merge、别名变更以及任意请求中的 PUT / DELETE / PATCH 与会改状态的 POST 端点（`_delete_by_query`、`_update_by_query`、`_bulk`、`_close`、`_refresh`、`_aliases`、`_cluster/settings` 等）；仅放行 `_search`、`_count`、`_mget`、`_analyze`、`_explain` 等已知只读 POST 端点。
- **连接编辑器**：加宽至 860px，按「基础信息 / 节点地址 / 认证与 TLS / 环境与安全 / 测试连接」卡片分组，支持分组选择与名称、地址、认证、超时的字段就地校验。
- **连接状态保护**：连接中或已连接时禁止编辑、复制、删除；断开会关闭该连接的全部标签页并清理运行时快照，但保留保存的配置。
- **接入与认证**：
  - 支持多个节点地址（逗号 / 换行 / 空格分隔），未写协议时默认 `http://`，请求失败自动轮询故障转移到可用节点并记住首选节点；
  - 认证方式：无认证、Basic（用户名 / 密码）、API Key（encoded Base64 或 `id:api_key`，作为 `Authorization: ApiKey` 头发送）；
  - 可跳过 TLS 证书校验（自签名 / 测试环境）；
  - 可配置请求超时（默认 10000 ms，范围 1–120000 ms）。
- **分步测试连接**：配置校验 → 节点握手（`GET /`）→ 集群健康（`_cluster/health`），逐项展示耗时与结果。
- **弹窗防误关闭**：新建 / 编辑连接弹窗点击遮罩或按 Esc 不会关闭，保留已填写内容；只有「取消」「保存」「保存并连接」显式关闭。
- **顶部标签按集群分组与详情复制**：顶部标签栏按连接集群分组并显示状态点与环境徽标，点击任意标签自动切换到所属连接分组；详情对话框、键值行、只读 JSON / 日志与表格单元格支持拖选与 Cmd/Ctrl+C 复制。顶栏新建连接 / 收起侧边栏按钮旁提供设置入口。
- **参考 KafkaDuo 的底部状态栏**：显示去重连接标题、环境与只读徽标、连接状态、宽屏当前标签 / 索引上下文、自动锁定状态、进程 RSS / CPU 采样、一键释放内存及结果通知，右侧固定全部标签 / 通知中心 / 设置 / 锁定锚点。

### 集群概览

- 集群健康卡片：状态（GREEN / YELLOW / RED）、节点数 / 数据节点数、活跃分片、活跃主分片、未分配分片、初始化 / 迁移中分片、活跃分片百分比、延迟未分配分片；异常时显示可点击诊断计数，一键筛选下方分片表，健康集群显示「无异常」。
- 节点表：主节点标记、名称、连接配置地址、版本、角色、堆内存用量与百分比（并展示内存、CPU、负载、磁盘与运行时长，来自 `_nodes/stats`），支持节点详情对话框。`_nodes` / `_cat/shards` 上报的集群内网主机 / IP / 传输地址仅在详情对话框中以「集群内网」明确标注保留用于诊断，K8s / NAT 场景下主界面不再出现不可达的内网地址。
- 磁盘占用：集群概览的「磁盘（Disks）」卡片逐个列出各节点 `_nodes/stats/fs` `fs.data[]` 数据目录 / 挂载点的路径、类型、总容量、已用、可用与使用率；节点详情同样展示逐盘明细。
- 分片分布：集群概览的「分片分布（节点 × 索引）」矩阵用彩色小方块展示每个节点上的分片分布（绿色 STARTED、黄色初始化 / 恢复中、蓝色迁移中、灰色未分配；实心为主分片、浅色为副本，方块数字为分片号，悬停显示状态与原因，点击方块打开分片详情与分配诊断）。
- 别名列表、索引预览表（含健康、状态、主分片、副本、文档数、主分片存储与副本存储、别名）与未就绪分片警告；索引概览与索引管理共享 RED / YELLOW / 关闭健康筛选芯片；各表格按行数自适应高度并在表内滚动，节点 / 分片 / 磁盘 / 分片分布 / 索引概览 / 别名卡片支持 22px 紧凑折叠。
- 全部分片表：关键字过滤、只看未就绪；点击行查看分片详情，接入 `POST _cluster/allocation/explain` 在线诊断（`can_allocate`、未分配原因、逐节点 deciders 解释与原始响应 JSON）。
- 顶栏与状态栏常驻显示：当前连接、状态点、健康 pill、集群名与节点数、版本与发行版、索引数量与刷新状态。
- **表格筛选与排序**：全应用所有表格右上角提供「筛选」与「排序」控件——支持多个条件按 AND / OR 组合并按字段与运算符（包含、等于、比较、正则、为空 / 不为空）实时过滤，也支持多列排序、调整优先级与升 / 降序；点击表头同步排序状态，Shift / Cmd 点击可追加多列。

### 索引管理

- 可过滤的索引表：按索引名或别名搜索、RED / YELLOW / 关闭健康筛选芯片，表格按行数自适应并表内滚动；列含索引名称、健康、状态（打开 / 关闭）、主分片、副本、文档数、已删除文档、主分片存储、副本存储、别名与「索引详情」。
- 索引详情对话框：基本信息（健康、状态、分片数、文档数、总存储、主分片存储、副本存储、别名）与 `GET {index}/_settings?flat_settings=true` 全部设置（刷新间隔 `refresh_interval`、创建时间、UUID、创建版本、存储类型、codec、路由 / 分配等），支持复制 / 查看原始设置 JSON；「分片磁盘位置」结合节点 `fs.data[]` 显示每个分片所在节点与数据目录 / 挂载点。
- 新建索引对话框：校验索引名称、主分片数、副本数。
- 行右键菜单 / 双击操作：
  - 索引详情（查看设置、刷新间隔、磁盘位置与分片分布）
  - 浏览文档（双击行）
  - 管理别名（查看已有别名、移除别名、添加新别名，走 `POST _aliases`）
  - 测试分词（`POST {index}/_analyze`，可指定分词器，展示 position / token / type / offset）
  - 刷新（Refresh）、Flush
  - Optimize（Force Merge 对话框：`max_num_segments`、`only_expunge_deletes`、`flush`）
  - 打开 / 关闭索引（按当前状态显示对应项）
  - 删除索引（非只读连接需输入确认词“确认”二次确认，不可恢复；只读连接禁用）

### 文档浏览

- 基于 `query_string` 的查询输入框（回车或点击“搜索”执行，留空为 `match_all`）。
- 每页条数（1–10000）、排序字段（`_doc`、`_score` 与 mapping 字段）与升 / 降序。
- 命中结果虚拟化表格：`_index`、`_id`、`_score` 与展开 `_source` 的扁平化列（自动跟随当前结果列集合变化）。
- 分页栏：总数（`≥10000` 时带 `≥` 前缀）、当前范围、耗时、首页 / 上一页 / 下一页。
- 选中行后在下方分割面板查看 `_source`：支持关键字搜索高亮（`Ctrl+F` 聚焦、匹配计数、上一个 / 下一个、当前高亮）、表格 / JSON 视图切换与单字段复制。
- 导出当前结果为 **JSON**（完整原始搜索响应）或 **CSV**（`_index,_type,_id,_score` + 全部 `_source` 列），通过系统保存对话框写入文件。

### 结构化查询（Structured Query）

- 索引表达式输入（`_all`、索引名、通配符），加载 mapping 字段列表。
- 条件行编辑：`must` / `must_not` / `should` 逻辑槽，字段下拉（`match_all`、`_all`、mapping 字段），操作符随字段类型变化：`term`、`match`、`match_phrase`、`wildcard`、`prefix`、`fuzzy`、`query_string`、`range`、`exists`、`missing`。
- `range` 支持上下限与比较符（`gt` / `gte` / `lt` / `lte`）；`exists` / `missing` 无需填值。
- 可增删条件行；空条件或 `match_all` 行生成 `{"match_all":{}}`。
- 实时校验条件并生成 bool 查询 DSL，可展开「显示查询 DSL」预览请求体。
- 结果支持 **表格**（可选中查看文档详情）、**JSON** 原始响应、以及「以 `_source` JSON 展示」逐条查看命中文档，支持复制结果 JSON 与导出 JSON / CSV。
- 结果搜索框：表格视图按关键字过滤行（匹配索引、`_id` 与 `_source`，显示「n / 总数 条命中」）并在表格单元格与 `_source` 卡片中以字形级背景高亮；JSON 视图统计命中次数并提供上一个 / 下一个跳转。`Ctrl+F` 可直接聚焦搜索框。进入页面只加载字段映射，点击「搜索」才发起查询。

### 任意请求（Any Request）

- 任意 HTTP 方法（GET / POST / PUT / DELETE / HEAD / PATCH）与接口地址：地址框自动带入当前打开集群的节点地址（如 `http://127.0.0.1:9200/_search`），可直接修改路径；相对路径仍会自动补全前导 `/`，指向其它主机的完整 URL 会被拒绝以避免凭据外发。
- JSON 请求体编辑器：实时校验格式、发送前格式化（`Pretty`）、手动格式化与清空。
- 14 个常用端点预置菜单（集群信息、健康、状态、节点、统计、`_cat/*`、模板、`_search` 等）。
- 请求历史侧栏：按方法与路径去重，最多保留最近 100 条，点击回填到编辑器，随每次发送持久化到 `request_history.json`；历史按连接隔离保存，不同集群之间不会互相显示或覆盖。
- 响应查看：状态码、方法 / 路径、实际节点地址、耗时、字节数，支持一键复制响应、导出 `.json` / `.txt` 与 **JSON / 表格**视图切换：`_search` 响应自动展开 `_index` / `_id` / `_score` + `_source` 命中表，对象数组按行展开，普通对象展平为字段 / 值行。
- 集群地址直接显示在接口地址文本框中而不是页面顶栏；响应搜索框（`Ctrl+F` 聚焦）在 JSON 视图高亮命中并统计次数、支持上一个 / 下一个跳转，在表格视图按关键字过滤行并高亮单元格。

### 外观、设置中心与应用锁

- **主题预览**：除跟随系统与内置浅色 / 深色外，提供 5 套与 KafkaDuo 同款的扁平风格配色——One Dark Pro Flat（`#282c34`）、One Dark Pro Night Flat（`#16191d`）、One Light Flat（`#fafafa`）、GitHub Light（`#f6f8fa` 侧栏）、GitHub Light Flat；设置中心按系统 / 浅色 / 深色分组展示迷你窗口预览卡片，点击即可选择，标题栏与原生窗口外观同步明暗。
- **显示与布局**：字体族（系统默认 / 无衬线 / 衬线 / 等宽）、字体大小（80%–140%，统一 5 档语义字号与 4 点间距令牌）、窗口透明度（75%–100%）、侧边栏收起状态持久化、文档浏览与结构化查询默认每页条数；设置项与表单的长说明自动折叠到标签 Tooltip，页面保持精简。
- **应用图标**：默认、深色、浅色、单色与自定义图片（PNG / JPEG，自动裁为方形图标），应用到窗口与 macOS Dock。
- **设置独立页面**：设置中心以独立工作区页面呈现（侧栏与状态栏锚点保持可交互，切换标签自动退出），左侧分类导航（通用 / 浏览与查询 / 日志 / 关于）与搜索框——按中英文关键字过滤分类并自动跳到首个匹配分类；底栏提供恢复默认 / 取消 / 应用 / 保存设置。
- **导出 / 导入设置**：`esduo-settings` JSON 仅保存偏好设置（不含密码、API Key、应用锁哈希与更新 Token），导入后立即应用。
- **应用锁**：在设置中心设置、修改、清除密码；从状态栏或按无操作自动锁定时间一键锁定，立即断开全部连接并清空工作区标签；支持密码解锁与平台生物识别（macOS Touch ID、Windows Windows Hello），且仅在用户主动点击时唤起。密码仅以加盐 PBKDF2-HMAC-SHA256（100,000 次迭代）哈希保存在 0600 权限的 `credentials.json`。
- **平台自适应窗口**：标题栏与标签栏合并为单行 38px 顶栏（按平台预留窗口按钮安全区），标签右键可关闭当前 / 左侧全部 / 右侧全部；28px 状态栏固定「全部标签 / 通知中心 / 设置 / 锁定」锚点，全部标签支持搜索过滤切换，通知中心聚合更新提示、连接失败与配置读取失败；系统菜单栏新增「设置…」（`CmdOrCtrl+,`）。
- **内嵌更新日志与反馈**：关于页在应用内查看 `CHANGELOG.md`（仅包含本次发布，历史版本请查看之前的 GitHub Releases）；日志页可把 `debug.log` 压缩为 zip 并打开预填 GitHub Issue 页面。
- **调试模式**：把连接测试、概览刷新、搜索、索引操作、请求与错误写入配置目录的 `debug.log`（不记录密码、API Key 与 Token）；支持复制、导出、清空日志与打开日志目录。
- **在线更新**：支持稳定版 / 预发布版通道；发现新版本后可直接在应用内下载并覆盖安装——优先使用 MyGo 原生签名自更新，非签名构建从 GitHub Releases 选择当前平台安装包/便携包，经可选 HTTPS 镜像下载、始终用官方 SHA-256 校验值验证，显示下载 / 安装阶段与进度，安装完成后可立即重启。
- **纯原生实现**：仅依赖 `github.com/egoist/mygo`，标准库 `net/http` 完成 Elasticsearch REST 调用，无 cgo。

---

## 与 elasticsearch-head 的功能对照

| es-head（Chrome 扩展） | EsDuo 原生客户端 |
| --- | --- |
| Overview 集群健康 / 节点 / 索引概览 | 集群概览标签页（健康卡片、节点表、别名、索引预览、未就绪分片、分片分配诊断） |
| Indices 索引概览、新建索引 | 索引管理标签页 + 新建索引对话框 |
| Browser 文档浏览（query_string、分页、排序、详情） | 文档浏览标签页（虚拟化表格、分页、排序、`_source` 详情、JSON/CSV 导出） |
| Structured Query 结构化查询 | 结构化查询标签页（bool 条件构建器、DSL 预览、表格 / JSON / `_source` 视图） |
| Any Request 任意 REST 请求 | 任意请求标签页（方法 / 路径 / JSON 体、预置请求、历史、格式化响应） |
| Index Actions：refresh / flush / optimize / open / close / delete / alias / analyze | 索引表行右键菜单与对应对话框 |
| Header 集群健康显示 | 顶栏健康 pill、集群名与节点数、状态栏 |
| 多集群连接（base_uri） | 多连接管理、故障转移、凭据隔离存储、中英双语、主题预览设置中心与应用锁 |

---

## 安装与运行

从 [Releases](https://github.com/ahxwd/esduo/releases) 下载对应平台安装包：

- **macOS**：打开 `esduo-<version>-arm64.dmg`（Apple Silicon）或 `esduo-<version>-amd64.dmg`（Intel），将 EsDuo 拖入「应用程序」；也可下载 `esduo-<version>-<arch>-portable.zip`，解压后直接运行 `EsDuo.app`。
- **Windows**：运行 NSIS 安装程序 `esduo-setup-<version>-amd64.exe`；也可使用 `esduo-<version>-windows-amd64-portable.zip`，解压后运行 `EsDuo/EsDuo.exe`。
- **Linux**：使用 `apt` / `dpkg` 安装 `esduo_<version>_amd64.deb`，或使用 `dnf` / `rpm` 安装对应的 `.rpm` 包；也可解压 `esduo-<version>-linux-amd64.tar.gz` 直接运行。

Release 发布各平台安装包与免安装便携包，并附带 `SHA256SUMS.txt` 校验文件。

首次启动后：

1. 点击顶栏「新建连接」，填写节点地址（如 `http://localhost:9200`）与认证方式；
2. 点击连接行上的「连接」测试并接入集群，自动加载健康状态、节点与索引；
3. 在左侧展开树中打开集群概览、索引管理、结构化查询、任意请求，或点击索引名称浏览文档。

> 写操作（删除索引、关闭索引、修改别名、Force Merge 等）会真实作用到集群，请谨慎执行。

---

## 从源码构建

要求：Go 1.27.3（`go.mod` 指定）与 `github.com/egoist/mygo` CLI（通过 `go tool mygo` 调用，无需单独安装）。

```bash
# 运行测试与原生 UI 静态检查
go test ./...
go tool mygo vet .

# 仅构建当前宿主平台的安装包与便携包
./scripts/build-all.sh
# 或指定目标
./scripts/build-all.sh darwin/arm64

# 由 docs/guide*.md 重新生成官网手册页面 /docs 与 /zh/docs
python3 scripts/build-site-docs.py
```

`scripts/build-all.sh` 只调用 `go tool mygo build` 构建当前宿主平台（或指定目标）的安装包与便携包：

| 宿主平台 | `build/` 下的安装包 | 便携包 |
| --- | --- | --- |
| macOS | `darwin-<arch>/esduo-<version>-<arch>.dmg` | `darwin-<arch>/esduo-<version>-<arch>-portable.zip`（内含 `EsDuo.app`） |
| Windows | `windows-amd64/esduo-setup-<version>-amd64.exe`（NSIS） | `windows-amd64/esduo-<version>-windows-amd64-portable.zip` |
| Linux | `linux-<arch>/esduo_<version>_<arch>.deb`、`esduo-<version>-1.<rpm-arch>.rpm` | `linux-<arch>/esduo-<version>-linux-<arch>.tar.gz` |

App 包、裸二进制、图标、plist、安装脚本、包构建文件等中间产物在打包后都会从 `build/` 中丢弃。

---

## 项目结构

```
.
├── main.go                  # 应用入口：加载配置、初始化主题/语言/更新器并打开窗口
├── mygo.json                # MyGo 应用元数据（名称、标识符、版本、产物目录）
├── es/                      # Elasticsearch 协议与业务层（纯 Go，可独立测试）
│   ├── config.go            # 连接配置、地址规范化、校验
│   ├── client.go            # HTTP 客户端、认证、多地址故障转移、API 错误解析
│   ├── cluster.go           # 集群健康、节点、索引、别名、分片概览、逐盘容量与连接测试
│   ├── index_detail.go      # 索引详情：GET {index}/_settings 解析与扁平化
│   ├── raw.go               # 任意 REST 请求、JSON 美化 / 校验、预置端点
│   ├── search.go            # 搜索、命中解析、字段展平、结果摘要
│   ├── mapping.go           # mapping 字段解析
│   ├── structured.go        # 结构化查询条件构建与 operator 表
│   ├── admin.go             # 索引管理：创建 / 删除 / refresh / flush / forcemerge / 别名 / analyze
│   └── export.go            # 搜索结果为 JSON / CSV
├── biometric/               # 平台生物识别（macOS Touch ID 走 purego + LocalAuthentication，Windows Hello 走 WinRT）
├── state/                   # 应用状态与异步动作（Signal 驱动）
│   ├── app_state.go         # 连接、标签页、概览刷新、索引与别名操作
│   ├── app_lock.go          # 锁定 / 解锁、密码管理、断开清空与生物识别解锁
│   ├── folders.go           # 连接文件夹的新建 / 重命名 / 删除与连接归属
│   ├── browser.go           # 文档浏览状态与搜索 / 分页
│   ├── query.go             # 结构化查询条件行与执行
│   ├── console.go           # 任意请求草稿、发送与历史
│   ├── update.go            # 在线更新状态
│   ├── debuglog.go          # 调试日志
│   └── i18n.go              # tr / trf 辅助
├── ui/                      # MyGo Native UI 视图（包名 uiapp）
│   ├── workspace.go         # 根布局、侧栏 / 工作区分割、自定义标题栏、标签栏、状态栏与自动锁定定时器
│   ├── sidebar.go           # KafkaDuo 风格侧栏：连接搜索、文件夹与可折叠分组
│   ├── conn_modal.go        # 新建 / 编辑连接弹窗与测试连接
│   ├── settings_modal.go    # 分类设置中心：外观、显示、启动、导出导入、应用锁、日志与关于
│   ├── settings_io.go       # esduo-settings 导出 / 导入
│   ├── feedback.go          # 调试日志压缩与 GitHub Issue 链接
│   ├── lock_screen.go       # 锁屏界面与密码 / 生物识别解锁
│   ├── app_dialog.go        # 统一对话框外观与钉底状态栏
│   ├── overview_view.go     # 集群概览
│   ├── cluster_details.go   # 磁盘占用卡片、分片分布矩阵（彩色小方块）与分片磁盘位置
│   ├── indices_view.go      # 索引管理与操作对话框
│   ├── index_detail_dialog.go # 索引详情对话框（设置、刷新间隔、磁盘位置）
│   ├── browser_view.go      # 文档浏览与导出
│   ├── query_view.go        # 结构化查询
│   ├── console_view.go      # 任意请求
│   ├── hit_table.go         # 搜索结果虚拟化表格
│   ├── highlight.go         # 结果内关键字搜索、高亮 spans 与安全上限
│   ├── themes.go            # 扁平主题配色、分组与字体族解析
│   ├── changelog_view.go    # 应用内更新日志（内嵌 CHANGELOG.md 副本）
│   ├── appicon.go           # 应用图标变体与自定义图标存储
│   ├── theme.go             # 设计 token、通用样式与辅助函数
│   └── i18n.go              # tr / trf 辅助
├── storage/                 # 原子写本地存储
│   ├── store.go             # connections.json / credentials.json / preferences.json
│   ├── app_lock.go          # PBKDF2 应用锁哈希管理
│   └── history.go           # request_history.json
├── i18n/                    # 运行时翻译表（中文源串 → 英文）
├── update/                  # GitHub Releases / 自定义更新源检查
├── resources/               # 应用图标等资源
├── scripts/build-all.sh     # 宿主平台安装包构建脚本（dmg / setup exe / deb + rpm）
├── website/                 # 静态双语官网（/ 默认英文，/zh/ 中文）
├── docs/screenshots/        # 界面截图（en / zh-CN）
└── webbrowser/es/           # 原始 elasticsearch-head Chrome 扩展（参考源）
```

---

## 本地数据文件

配置目录默认为系统用户配置目录下的 `EsDuo/`，可用环境变量 `ESDUO_HOME` 覆盖。

| 文件 | 内容 | 说明 |
| --- | --- | --- |
| `connections.json` | 连接名称、节点地址、认证方式、TLS 选项、超时 | **不包含**密码、API Key |
| `credentials.json` | Basic 密码、API Key、应用锁盐值与哈希、更新访问 Token | 权限 `0600`，与连接配置分离 |
| `preferences.json` | 主题、语言、字体族、应用图标、窗口透明度、默认每页条数、自动连接、调试模式、自动锁定分钟数、生物识别开关、侧栏宽度、各连接上次浏览索引 | — |
| `request_history.json` | 任意请求历史（方法与路径去重，最多 100 条） | 权限 `0600` |
| `debug.log` | 调试模式运行日志（不记录密码 / API Key / Token） | 开启调试模式后写入 |
| `custom_icon.png` | 自定义应用图标（本地图片裁为方形） | — |

所有写入采用「临时文件 + Sync + Rename + 目录 Sync」的原子替换方式，避免异常退出导致配置损坏。

---

## 测试

```bash
go test ./...        # es / biometric / storage / state / i18n / update / ui 全部单元与原生 UI 测试
go tool mygo vet .   # MyGo 原生 UI 静态检查（未跟踪读取、绑定内写入等）
./scripts/check-licenses.sh  # 按 THIRD_PARTY_NOTICES.md 核查依赖许可证
```

- `es/`：httptest 驱动的协议层测试（地址规范化、认证、故障转移、概览 / mapping / 搜索解析、查询构建、索引操作、任意请求等）。
- `biometric/`、`storage/`、`state/`：应用锁哈希、持久化与状态转换测试，以及多集群隔离与边界 / 规模测试。
- `i18n/`：语言规范化、翻译目录格式动词一致性校验。
- `ui/`：MyGo Tester 驱动的无窗口视图测试（空态、连接编辑校验与保存、已连接侧栏与主视图、文档浏览、语言切换、主题预览分组与选择、设置中心搜索与分类、应用锁设置流程、锁屏解锁、设置导出 / 导入、更新日志同步）。
- 重新生成官网截图：`ESDUO_SCREENSHOTS=1 go test ./ui/ -run TestGenerateScreenshots`。

---

## 许可证

[GNU Affero General Public License v3.0](LICENSE)（AGPL-3.0-or-later）。

第三方依赖的许可归属与声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)，可通过
`./scripts/check-licenses.sh` 核查 `go.mod` 直接 / 间接依赖的许可证。
