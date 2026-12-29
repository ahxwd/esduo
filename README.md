# EsDuo

![version](https://img.shields.io/badge/version-0.1.0-blue)
![Go](https://img.shields.io/badge/Go-1.27.3-00ADD8)
![platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)
![UI](https://img.shields.io/badge/UI-MyGo%20Native-6E56CF)
![languages](https://img.shields.io/badge/languages-%E4%B8%AD%E6%96%87%20%7C%20English-green)
![license](https://img.shields.io/badge/license-AGPL--3.0-blue)

**EsDuo 是一个基于 Go + MyGo Native UI 的跨平台 Elasticsearch 桌面客户端** —— 原生 GPU 渲染、零 WebView、纯 Go 无 cgo，覆盖 macOS / Windows / Linux。

EsDuo 把 Chrome 扩展版 **elasticsearch-head**（`webbrowser/es`）的集群概览、索引管理、文档浏览、结构化查询与任意 REST 请求功能，重写为参考 KafkaDuo 技术栈与架构风格的原生桌面应用，并补齐了多连接管理、凭据隔离存储、中英双语、多套扁平主题、调试日志与在线更新。

---

## 功能特性

### 连接管理

- **多连接并存**：每个连接拥有独立运行时会话（健康状态、节点与索引导航树、任意请求历史草稿），切换与断开互不影响。
- **紧凑两行连接项**：首行显示展开箭头、状态点、连接名称与主操作（未连接时显示「连接」，已连接后收拢为 `⋯` 编辑 / 复制 / 删除）；第二行显示 `已连接 · GREEN · 1 节点 / 2 索引` 等状态摘要。支持右键菜单与整行点击展开 / 收起。
- **连接状态保护**：连接中或已连接时禁止编辑、复制、删除；断开会关闭该连接的全部标签页并清理运行时快照，但保留保存的配置。
- **接入与认证**：
  - 支持多个节点地址（逗号 / 换行 / 空格分隔），未写协议时默认 `http://`，请求失败自动轮询故障转移到可用节点并记住首选节点；
  - 认证方式：无认证、Basic（用户名 / 密码）、API Key（encoded Base64 或 `id:api_key`，作为 `Authorization: ApiKey` 头发送）；
  - 可跳过 TLS 证书校验（自签名 / 测试环境）；
  - 可配置请求超时（默认 10000 ms，范围 1–120000 ms）。
- **分步测试连接**：配置校验 → 节点握手（`GET /`）→ 集群健康（`_cluster/health`），逐项展示耗时与结果。
- **弹窗防误关闭**：新建 / 编辑连接弹窗点击遮罩或按 Esc 不会关闭，保留已填写内容；只有「取消」「保存」「保存并连接」显式关闭。

### 集群概览

- 集群健康卡片：状态（GREEN / YELLOW / RED）、节点数 / 数据节点数、活跃分片、活跃主分片、未分配分片、初始化 / 迁移中分片、活跃分片百分比、延迟未分配分片。
- 节点表：主节点标记、名称、主机 / IP、版本、角色、堆内存用量与百分比。
- 别名列表、索引预览表（前 10 个，含健康、状态、主分片、副本、文档数、存储、别名）与未就绪分片警告（最多显示 20 个）。
- 顶栏与状态栏常驻显示：当前连接、状态点、健康 pill、集群名与节点数、版本与发行版、索引数量与刷新状态。

### 索引管理

- 可过滤的索引表：索引名称、健康、状态（打开 / 关闭）、主分片、副本、文档数、已删除文档、存储、别名。
- 新建索引对话框：校验索引名称、主分片数、副本数。
- 行右键菜单 / 双击操作：
  - 浏览文档（双击行）
  - 管理别名（查看已有别名、移除别名、添加新别名，走 `POST _aliases`）
  - 测试分词（`POST {index}/_analyze`，可指定分词器，展示 position / token / type / offset）
  - 刷新（Refresh）、Flush
  - Optimize（Force Merge 对话框：`max_num_segments`、`only_expunge_deletes`、`flush`）
  - 打开 / 关闭索引（按当前状态显示对应项）
  - 删除索引（二次确认，不可恢复）

### 文档浏览

- 基于 `query_string` 的查询输入框（回车或点击“搜索”执行，留空为 `match_all`）。
- 每页条数（1–10000）、排序字段（`_doc`、`_score` 与 mapping 字段）与升 / 降序。
- 命中结果虚拟化表格：`_index`、`_id`、`_score` 与展开 `_source` 的扁平化列（自动跟随当前结果列集合变化）。
- 分页栏：总数（`≥10000` 时带 `≥` 前缀）、当前范围、耗时、首页 / 上一页 / 下一页。
- 选中行后在下方分割面板查看 `_source` 格式化 JSON，支持复制 `_source` 与 `_id`。
- 导出当前结果为 **JSON**（完整原始搜索响应）或 **CSV**（`_index,_type,_id,_score` + 全部 `_source` 列），通过系统保存对话框写入文件。

### 结构化查询（Structured Query）

- 索引表达式输入（`_all`、索引名、通配符），加载 mapping 字段列表。
- 条件行编辑：`must` / `must_not` / `should` 逻辑槽，字段下拉（`match_all`、`_all`、mapping 字段），
  操作符随字段类型变化：`term`、`match`、`match_phrase`、`wildcard`、`prefix`、`fuzzy`、
  `query_string`、`range`、`exists`、`missing`。
- `range` 支持上下限与比较符（`gt` / `gte` / `lt` / `lte`）；`exists` / `missing` 无需填值。
- 可增删条件行；空条件或 `match_all` 行生成 `{"match_all":{}}`。
- 实时校验条件并生成 bool 查询 DSL，可展开「显示查询 DSL」预览请求体。
- 结果支持 **表格**（可选中查看文档详情）、**JSON** 原始响应、以及「以 `_source` JSON 展示」逐条查看命中文档，支持复制结果 JSON 与导出 JSON / CSV。

### 任意请求（Any Request）

- 任意 HTTP 方法（GET / POST / PUT / DELETE / HEAD / PATCH）与路径（自动补全前导 `/`）。
- JSON 请求体编辑器：实时校验格式、发送前格式化（`Pretty`）、手动格式化与清空。
- 14 个常用端点预置菜单（集群信息、健康、状态、节点、统计、`_cat/*`、模板、`_search` 等）。
- 请求历史侧栏：按方法与路径去重，最多保留最近 100 条，点击回填到编辑器，随每次发送持久化到 `request_history.json`。
- 响应查看：状态码、方法 / 路径、实际节点地址、耗时、字节数，JSON 自动缩进格式化，支持一键复制响应。

### 外观、国际化与运维

- **多套主题**：除跟随系统与内置浅色 / 深色外，提供 5 套与 KafkaDuo 同款的扁平风格配色——深色系的 One Dark Pro Flat（`#282c34` 画布）、One Dark Pro Night Flat（`#16191d` 深夜画布），浅色系的 One Light Flat（`#fafafa` 画布）、GitHub Light（白色画布 + `#f6f8fa` 侧栏）、GitHub Light Flat（纯白画布 + 细线边框）；切换后标题栏与原生窗口外观同步明暗，选择结果持久化到 `preferences.json` 并在启动时恢复。
- **界面语言**：中文 / English 全量切换（456 条源字符串英译目录），静态标签与动态文案同步刷新。
- **调试模式**：把连接测试、概览刷新、搜索、索引操作、请求与错误写入配置目录的 `debug.log`（不记录密码、API Key 与 Token）；设置页支持复制、导出、清空日志与打开日志目录。
- **在线更新**：支持稳定版 / 预发布版通道、自定义更新源与访问 Token；打包构建优先使用 MyGo 原生签名自更新，否则读取 GitHub Releases 并打开发布页 / 下载安装包。
- **纯原生实现**：仅依赖 `github.com/egoist/mygo`，标准库 `net/http` 完成 Elasticsearch REST 调用，无 cgo。

---

## 与 elasticsearch-head 的功能对照

| es-head（Chrome 扩展） | EsDuo 原生客户端 |
| --- | --- |
| Overview 集群健康 / 节点 / 索引概览 | 集群概览标签页（健康卡片、节点表、别名、索引预览、未就绪分片） |
| Indices 索引概览、新建索引 | 索引管理标签页 + 新建索引对话框 |
| Browser 文档浏览（query_string、分页、排序、详情） | 文档浏览标签页（表格、分页、排序、详情 JSON、JSON/CSV 导出） |
| Structured Query 结构化查询 | 结构化查询标签页（bool 条件构建器、DSL 预览、表格 / JSON / _source 视图） |
| Any Request 任意 REST 请求 | 任意请求标签页（方法 / 路径 / JSON 体、预置请求、历史、格式化响应） |
| Index Actions：refresh / flush / optimize / open / close / delete / alias / analyze | 索引表行右键菜单与对应对话框 |
| Header 集群健康显示 | 顶栏健康 pill、集群名与节点数、状态栏 |
| 多集群连接（base_uri） | 多连接管理、故障转移、凭据隔离存储、中英双语与多套主题 |

---

## 安装与运行

从 [Releases](https://github.com/ahxwd/esduo/releases) 下载对应平台安装包，或直接运行本地构建产物：

```bash
# Windows
build\windows-amd64\EsDuo.exe
```

首次启动后：

1. 点击左侧「新建连接」，填写节点地址（如 `http://localhost:9200`）与认证方式；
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

# 构建当前平台 / 指定平台
go tool mygo build -platform windows/amd64 -skip-installer
go tool mygo build -platform darwin/universal
go tool mygo build -platform linux/amd64

# 或使用脚本构建全部平台
scripts/build-all.sh
```

产物位于 `build/<os>-<arch>/`，Windows 为 `EsDuo.exe`（`-skip-installer` 跳过 NSIS 安装包）。

---

## 项目结构

```
.
├── main.go                  # 应用入口：加载配置、初始化主题/语言/更新器并打开窗口
├── mygo.json                # MyGo 应用元数据（名称、标识符、版本、产物目录）
├── es/                      # Elasticsearch 协议与业务层（纯 Go，可独立测试）
│   ├── config.go            # 连接配置、地址规范化、校验
│   ├── client.go            # HTTP 客户端、认证、多地址故障转移、API 错误解析
│   ├── cluster.go           # 集群健康、节点、索引、别名、分片概览与连接测试
│   ├── raw.go               # 任意 REST 请求、JSON 美化 / 校验、预置端点
│   ├── search.go            # 搜索、命中解析、字段展平、结果摘要
│   ├── mapping.go           # mapping 字段解析
│   ├── structured.go        # 结构化查询条件构建与 operator 表
│   ├── admin.go             # 索引管理：创建 / 删除 / refresh / flush / forcemerge / 别名 / analyze
│   └── export.go            # 搜索结果为 JSON / CSV
├── state/                   # 应用状态与异步动作（Signal 驱动）
│   ├── app_state.go         # 连接、标签页、概览刷新、索引与别名操作
│   ├── browser.go           # 文档浏览状态与搜索 / 分页
│   ├── query.go             # 结构化查询条件行与执行
│   ├── console.go           # 任意请求草稿、发送与历史
│   ├── update.go            # 在线更新状态
│   ├── debuglog.go          # 调试日志
│   └── i18n.go              # tr / trf 辅助
├── ui/                      # MyGo Native UI 视图（包名 uiapp）
│   ├── workspace.go         # 根布局、侧栏 / 工作区分割、顶栏、标签栏、状态栏
│   ├── sidebar.go           # 连接树、索引导航、连接编辑 / 删除 / 设置弹窗挂载
│   ├── conn_modal.go        # 新建 / 编辑连接弹窗与测试连接
│   ├── settings_modal.go    # 设置、在线更新、调试日志、数据目录
│   ├── overview_view.go     # 集群概览
│   ├── indices_view.go      # 索引管理与操作对话框
│   ├── browser_view.go      # 文档浏览与导出
│   ├── query_view.go        # 结构化查询
│   ├── console_view.go      # 任意请求
│   ├── hit_table.go         # 搜索结果虚拟化表格
│   ├── theme.go             # 设计 token、通用样式与辅助函数
│   ├── themes.go            # 内置主题配色（One Dark Pro Flat / Night Flat、One Light Flat、GitHub Light / Flat）
│   └── i18n.go              # tr / trf 辅助
├── storage/                 # 原子写本地存储
│   ├── store.go             # connections.json / credentials.json / preferences.json
│   └── history.go           # request_history.json
├── i18n/                    # 运行时翻译表（中文源串 → 英文）
├── update/                  # GitHub Releases / 自定义更新源检查
├── resources/               # 应用图标等资源
├── scripts/build-all.sh     # 多平台构建脚本
└── webbrowser/es/           # 原始 elasticsearch-head Chrome 扩展（参考源）
```

---

## 本地数据文件

配置目录默认为系统用户配置目录下的 `EsDuo/`，可用环境变量 `ESDUO_HOME` 覆盖。

| 文件 | 内容 | 说明 |
| --- | --- | --- |
| `connections.json` | 连接名称、节点地址、认证方式、TLS 选项、超时 | **不包含**密码、API Key |
| `credentials.json` | Basic 密码、API Key、更新访问 Token | 权限 `0600`，与连接配置分离 |
| `preferences.json` | 主题、语言、默认每页条数、自动连接、调试模式、侧栏宽度、各连接上次浏览索引 | — |
| `request_history.json` | 任意请求历史（方法与路径去重，最多 100 条） | 权限 `0600` |
| `debug.log` | 调试模式运行日志（不记录密码 / API Key / Token） | 开启调试模式后写入 |

所有写入采用「临时文件 + Sync + Rename + 目录 Sync」的原子替换方式，避免异常退出导致配置损坏。

---

## 测试

```bash
go test ./...        # es / storage / i18n / update / ui 全部单元与原生 UI 测试
go tool mygo vet .   # MyGo 原生 UI 静态检查（未跟踪读取、绑定内写入等）
```

- `es/`：httptest 驱动的协议层测试（地址规范化、认证、故障转移、概览 / mapping / 搜索解析、查询构建、索引操作、任意请求等）。
- `storage/`：连接与凭据分离持久化、偏好默认与钳制、请求历史去重截断、损坏文件报错、`ESDUO_HOME` 覆盖。
- `i18n/`：语言规范化、翻译目录格式动词一致性校验。
- `ui/`：MyGo Tester 驱动的无窗口视图测试（空态、连接编辑校验与保存、已连接侧栏与四个主视图、文档浏览渲染、语言切换）。

---

## 许可证

[GNU Affero General Public License v3.0](LICENSE)（AGPL-3.0-or-later）。

第三方依赖的许可归属与声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)，可通过
`./scripts/check-licenses.sh` 核查 `go.mod` 直接 / 间接依赖的许可证。
