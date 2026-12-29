# EsDuo Changelog

Release notes for the current version come first in English, followed by the Chinese version. This file only contains the latest release; older release notes live on previous GitHub Releases: https://github.com/ahxwd/esduo/releases
本文件仅保留本次发布的更新日志，英文在前、中文在后；历史版本说明请查看之前的 GitHub Releases：https://github.com/ahxwd/esduo/releases

## v0.2.3 (2026-12-29)

### English

#### New Features
- **Multi-condition table filtering**: every table across the app now carries Filter and Sort controls at its top right. The filter popover supports adding multiple conditions combined with AND / OR, selecting a field and operator per condition (contains, not contains, equals, not equals, starts with, ends with, greater / greater-equal / less / less-equal, regex, empty / not empty), live filtering as you type, an active-condition count and a filtered row summary.
- **Multi-column sorting**: the sort popover manages ordered sort keys with ascending / descending direction, priority up / down and add / remove actions. Clicking sortable table headers updates the same sort state, and Shift / Cmd-click adds extra sort columns.
- **Filter and sort coverage across all tables**: cluster overview cards (nodes, disks, shard distribution, unready shards, all shards, index preview), index management, node detail disks, index detail shards, analyzer tokens, document browser and structured query results, document detail fields and Any Request response tables all support the same filter and sort workflow.

#### Improvements
- **Field-aware numeric filtering and sorting**: numeric comparisons and sorting use raw values behind formatted cells (byte sizes, document counts, percentages and uptime) while text filters also match raw state codes and aliases, keeping database-style queries accurate on human-readable columns.
- **Bilingual UI and documentation**: new controls, popovers, operators and empty states are translated in Chinese and English; the in-app changelog, README badges/features, user guides and website release pages are updated for v0.2.3.
- **Test coverage**: added unit and UI tests for multi-condition AND / OR filtering, numeric comparisons, regex and empty checks, multi-column sorting, header-click synchronization, and the index, query result, document detail and Any Request table controls.

#### Fixes
- No bug fixes in this release.

### 中文

#### 新功能
- **多条件表格筛选**：全应用所有表格右上角新增「筛选」与「排序」控件。筛选面板支持添加多个条件并以 AND / OR 组合，每个条件可选择字段与运算符（包含、不包含、等于、不等于、开头是、结尾是、大于 / 大于等于 / 小于 / 小于等于、正则匹配、为空 / 不为空），输入即时过滤，并显示生效条件数与命中行数。
- **多列排序**：排序面板支持按优先级管理多个排序字段，可切换升序 / 降序、上移 / 下移调整顺序以及增删条件；点击可排序表头会同步更新同一份排序状态，按住 Shift 或 Cmd 点击表头可追加多列排序。
- **全部表格统一支持**：集群概览各卡片（节点、磁盘、分片分布、未就绪分片、全部分片、索引概览）、索引管理、节点详情磁盘、索引详情分片、分词结果、文档浏览与结构化查询结果、文档详情字段以及任意请求响应表格均使用同一套筛选与排序交互。

#### 提升
- **字段感知的数值筛选与排序**：数值比较与排序使用格式化单元格背后的原始值（字节大小、文档数、百分比与运行时长），文本筛选同时匹配原始状态码与别名，使数据库风格的查询在可读展示列上同样准确。
- **中英文界面与文档同步**：新增控件、面板、运算符与空状态均已补齐中英文文案；同步更新应用内更新日志、README 徽章与功能列表、使用手册以及官网版本页与更新日志。
- **测试覆盖**：新增单元测试与界面测试，覆盖多条件 AND / OR 筛选、数值比较、正则与空值判断、多列排序、表头点击同步，以及索引、查询结果、文档详情与任意请求表格控件。

#### 修复
- 本次发布无缺陷修复。
