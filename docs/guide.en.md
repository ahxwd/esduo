# EsDuo User Guide

EsDuo is a native cross-platform Elasticsearch desktop client built with Go and MyGo Native UI. This guide is split into short chapters: start with **Quick start**, then jump to any topic with the chapter list, the top navigation or the Previous / Next links at the bottom of each page.

> Screenshots come from v0.2.3 on macOS (light theme, 1440×900) with a sample cluster. The Chinese guide is at [esduo.pages.dev/zh/docs](https://esduo.pages.dev/zh/docs) and the Markdown source is [docs/guide.en.md](https://github.com/ahxwd/esduo/blob/main/docs/guide.en.md).

## Quick start

![Quick start: connected cluster overview](screenshots/en/01-overview.png)

1. **Install EsDuo** — download the macOS `.dmg`, Windows setup `.exe`, Linux `.deb` / `.rpm`, or a portable package from [GitHub Releases](https://github.com/ahxwd/esduo/releases). See [Installation](install.html) for every asset name.
2. **Create a connection** — click **New Connection** in the top-left toolbar, enter a name and one or more node addresses (for example `http://localhost:9200`), choose authentication and keep the safe defaults. Click **Test connection**, then **Save & Connect**.
3. **Check cluster health** — open **Cluster Overview** from the sidebar. Clickable health tiles filter the shard table, nodes and shards open detail dialogs, and the refresh menu reloads the overview.
4. **Manage and explore data** — open **Index Management** to create, inspect, open / close, alias, analyze or delete indices; click an index name to browse documents, build a structured query, or use **Any Request** for raw REST calls.
5. **Make it yours** — open **Settings** from the status bar to pick a theme, app icon, custom background image, font size and display scale; enable the app lock and debug log archive when needed.

## Interface overview

![Settings workspace page with theme previews](screenshots/en/05-settings.png)

- **Merged top row**: New Connection, Settings and sidebar toggle on the left; workspace tabs grouped by cluster connection on the right. Right-click a tab to close it or close tabs to the left / right. The empty area drags the window.
- **Sidebar**: connection search, live stats, folders nested up to three levels, connection tree and an inline **＋ New Folder** action. Each connection row shows an expander, status dot, name, compact environment and read-only / writable badges, and a `⋯` menu.
- **Connection tree**: collapsible **Cluster**, **Indices** and **Query & Request** groups. Long index lists show an alphabet anchor strip; the right edge has a wide draggable scrollbar and a right-click shortcut menu.
- **Workspace**: a coloured environment guard strip at the top, then the active tab or the Settings page. Every table has Filter and Sort controls at its top right; detail dialogs and table texts can be selected and copied.
- **Status bar**: connection summary and badges, active tab / index context on wide windows, RSS / CPU with **Release**, and the fixed **All tabs / Notifications / Settings / Lock** anchors. **All tabs** switches between open tabs and **Notifications** keeps update, connection and config events.

## 1. Connect to an Elasticsearch cluster

![New connection dialog](screenshots/en/09-new-connection.png)

Click **New Connection** to open the connection dialog: **Basic info**, **Node addresses**, **Authentication & TLS**, **Environment & safety** and **Connection test**.

- **Basic info**: connection name (required), optional folder, request timeout (default `10000` ms, max `120000`).
- **Node addresses**: separate multiple nodes with commas or newlines; missing schemes default to `http://`; failed requests fail over to healthy nodes and remember the preferred node.
- **Authentication**: None, Basic (username / password) or API Key (encoded Base64 or `id:api_key`). Optional **Skip TLS certificate verification** for self-signed test clusters. Passwords and API keys are stored only in `credentials.json` (0600).
- **Environment & safety**: environment tag (Dev / Test / Staging / Prod; new connections default to **production**), top guard border colour, and **Read-only mode** (on by default). Read-only blocks index writes and mutating Any Request calls before they are sent.
- **Test and save**: **Test connection** runs configuration validation, node handshake (`GET /`) and cluster health checks step by step; **Save & Connect** connects immediately. Inline errors appear under the matching field.
- **Folders and rows**: the row `⋯` / right-click menu connects, reconnects, disconnects, edits, duplicates, copies the name / address, moves to a folder (submenu) or deletes. Ctrl/Cmd- and Shift-click select multiple rows, then drag the selection onto folders or onto empty sidebar space to move them together. Create folders inline at the sidebar bottom (paths such as `parent/child` are accepted); right-click a folder to create a subfolder, move, rename or delete it, with up to three nested levels.

## 2. Cluster overview and health diagnostics

![Cluster overview with clickable health tiles](screenshots/en/01-overview.png)

The overview is the health dashboard for one connection:

- **Health tiles**: cluster status, nodes / data nodes, active shards, active primary shards, unassigned shards, initializing / relocating shards and active shard percentage. Clickable tiles show an arrow and filter the shard table below; **Unassigned / Initializing / Relocating / Delayed** counters appear only when anomalies exist.
- **Refresh menu**: the top-right **Refresh** menu offers **Refresh cluster overview** and **Refresh cluster health**, with the latest fetch time shown beside it.
- **Cluster info**: configured connection address, cluster name, UUID, version and Lucene version, master node, node / index / shard / document counters, and total / primary (non-replica) / replica storage breakdown with fetch time.
- **Unready shards**: shown only when shards are not `STARTED`; click a row or **View reason** to open shard details and `POST _cluster/allocation/explain`.
- **Nodes**: master marker, name, roles, heap, memory, CPU, load, disk, uptime and **Details**. The table shows configured connection addresses in tooltips and keeps headers readable without clipping.
- **Disks**: per-node data paths and mount points with total, used, available and colour-coded usage percentage (green safe / yellow warning / red danger).
- **Shard distribution**: a node × index matrix of coloured squares — green STARTED, yellow initializing / recovering, blue relocating, grey unassigned; solid squares are primaries, tinted ones replicas; click a square for shard details.
- **Shards and indices**: filter shards by index / node / state / reason, toggle **Unready only**, open shard details; index preview supports shared `All / RED / YELLOW / Closed` chips and **View all indices**.
- **Aliases**: alias names with their related indices.
- **Pagination and scrolling**: long lists (nodes, disks, shard distribution, unready shards, all shards, index preview and aliases) paginate at the **Default page size** from Settings with First / Previous / Next / Last controls and a page / range summary; the page keeps a single outer scroll.

![Node detail dialog with attributes and disk breakdown](screenshots/en/08-node-detail.png)

Node, shard and index detail dialogs open at about half the application window width so complete tables and settings values fit. **Every page, dialog and popover supports text selection and Cmd/Ctrl+C copying.**

## 3. Index management

![Index management page](screenshots/en/02-indices.png)

Open **Index Management** from the sidebar. The table fills the full workspace width and includes an index-name / alias filter, shared `All / RED / YELLOW / Closed` chips, **Clear filters**, multi-condition filtering and multi-column sorting.

- **Columns**: index name, health, state, primaries, replicas, documents, deleted documents, primary (non-replica) store size, replica store size, aliases and **Index details**. Double-click a row to browse documents.
- **Index details**: basic info plus `GET {index}/_settings?flat_settings=true` values (refresh interval, creation time, UUID, version, store type, codec, routing and allocation), copyable raw settings JSON and a shard disk-location table derived from each node's `fs.data[]`.
- **Row actions**: browse documents, manage aliases (`POST _aliases`), test analyzer (`POST {index}/_analyze`), Refresh, Flush, Optimize (Force Merge), open / close index and delete; writable connections require typing `确认` / `CONFIRM` in the secondary confirmation dialog before deletion, while read-only connections disable the delete entry.
- **New index**: validates the index name, primaries (1–1024) and replicas (0–1024); zero replicas may keep cluster health YELLOW.

## 4. Document browser, search and export

![Document browser and _source details](screenshots/en/03-browse.png)

Click an index name in the sidebar or double-click an index row to open a document browser tab.

- **Query bar**: `query_string` syntax such as `status:200 AND message:error`, page size (1–10000, default comes from Settings), sort field, and Search. The header also has Refresh, Structured Query, Export JSON and Export CSV.
- **Hits table**: virtualized table with `_index`, `_id`, `_score` and flattened `_source` columns; resizable columns, horizontal scrolling and Filter / Sort controls. Paging shows total hits, current range and elapsed time.
- **Document details**: select a hit to open the detail pane; switch between **Table** and **JSON**, copy `_source` / `_id` or individual fields, press `Ctrl+F` to search and highlight matches with previous / next navigation.
- **Export**: Export JSON saves the raw search response; Export CSV writes `_index,_type,_id,_score` plus all `_source` columns.

## 5. Structured query

![Structured query builder](screenshots/en/04-query.png)

Open **Structured Query** from the sidebar. Opening the page loads index field mappings only; no query runs until you click Search.

- **Query builder**: choose an index (including `_all`), page size, output view, load fields or show the query DSL. Each condition row has a `must` / `must_not` / `should` slot, field, operator and value. Operators follow the field type: `term`, `match`, `match_phrase`, `wildcard`, `prefix`, `fuzzy`, `query_string`, `range`, `exists`, `missing`.
- **Range and clauses**: `range` supports `gt` / `gte` / `lt` / `lte` with at least one bound; `exists` / `missing` need no value. Add or remove rows; empty clauses or `match_all` produce `{"match_all":{}}`.
- **Live DSL**: toggle **Show query DSL** to preview and copy the request body.
- **Results**: table, raw JSON or `_source` JSON views; `Ctrl+F` focuses the in-result search. Table view filters rows with `n / total hits` and glyph-level highlighting; JSON view reports matches with previous / next navigation. Copy or export results as JSON / CSV.

## 6. Any Request console

![Any Request console](screenshots/en/07-console.png)

Open **Any Request** from the sidebar. The API address field is prefilled with the active cluster node and stays in sync when switching or reconnecting. On read-only connections, `PUT` / `DELETE` / `PATCH` and mutation-capable `POST` endpoints are blocked before any request is sent.

- **Method and address**: `GET` / `POST` / `PUT` / `DELETE` / `HEAD` / `PATCH`. A full URL must point at a node configured for this connection; relative paths get a leading `/`.
- **Body editor**: JSON editor with live validation, **Format JSON** in the request-body card, **Pretty before sending** and **Clear**.
- **Presets**: cluster info, health, state, nodes, stats, `_cat/*`, templates, `_search`, `_cat/count`, `_count`, `<index>/_count`, cluster settings disk watermarks, `_nodes/stats/fs`, allocation explain and retry-failed reroute.
- **Request history**: deduplicated by method and path, up to 100 entries per connection, persisted to `request_history.json` (0600). Click an entry to restore it.
- **Send and response**: one **Send Request** action; the response shows status, method / path, node address, elapsed time and bytes, with JSON / table views, copy and export `.json` / `.txt`. `Ctrl+F` searches and highlights within the response.

## 7. Appearance, settings and app lock

![Settings workspace page](screenshots/en/05-settings.png)

Open **Settings** from the status bar gear anchor. It is an independent workspace page: the sidebar and status bar stay usable, while clicking any tab or sidebar entry closes settings.

- **Appearance**: only Follow System, Light and Dark remain; all three use the refreshed borderless layout, softer surface hierarchy and higher-contrast accents, with miniature preview cards and a check badge.
- **App icon**: Default, Dark, Light, Mono or a custom PNG / JPEG image; the new **Es** monogram icon is the default.
- **Background image**: pick a local PNG / JPEG (max 32 MiB, 8192×8192), preview, clear or restore the default; stored as `background_image` with `0600` permissions and rendered behind translucent panels.
- **Display and layout**: font family, font size 80–140%, UI zoom 70–160%, window opacity 50–100%; percentage inputs accept a trailing `%` and validate range with explicit errors. Each has a reset button and the footer **Reset to Defaults** restores everything.
- **Interface language**: Chinese / English. **Startup behavior**: optional auto-connect to the last active connection (off by default).
- **Config, export and import**: open the config directory; export / import `esduo-settings` JSON containing preferences only (never passwords, API keys, app-lock hash or update tokens).
- **Logs and About**: debug mode, log retention 1–90 days (default 7), archive statistics and **Compress & Clean Now**; copy / export / clear logs, open the log folder and create a zipped feedback bundle. About shows version, AGPL-3.0 license, changelog and in-app online updates with mirror support and SHA-256 verification.

![App lock screen](screenshots/en/06-lock.png)

- **App lock**: set / change / clear a password, configure idle auto-lock and biometric unlock, or lock immediately. Locking disconnects every connection and clears tabs, showing only the lock screen.
- **Biometrics**: Touch ID on macOS and Windows Hello on Windows are invoked only when you click unlock. Passwords are stored only as a salted PBKDF2-HMAC-SHA256 hash in `credentials.json` (0600).

## 8. Command palette, sidebar and copy tools

![Command palette](screenshots/en/10-command-palette.png)

- **Command palette**: press `Cmd/Ctrl+K` to search actions, open tabs, connections and the active profile's indices; use arrow keys, Enter to run and Esc to close.
- **Sidebar letter anchors**: lists with 20+ indices show an alphabet strip; clicking a letter centers the first matching row in the sidebar viewport.
- **Sidebar scrollbar and quick menu**: wide custom scrollbar draggable with the left mouse button; right-click the right edge or click the bottom `⋯` button for Go to top / bottom, Locate active tab, current connection shortcuts, Expand / Collapse all, New connection and New folder.
- **Folders and menus**: right-click menus and `⋯` menus are drawn with the active app theme. Move a connection into a folder from the **Move to folder** submenu.
- **Copy everywhere**: pages, tables, detail dialogs, key-value rows, read-only JSON / log views and filter / sort popovers support selection, Cmd/Ctrl+C and right-click Copy / Select All.
- **Tables**: every table supports multi-condition filtering (AND / OR, type-aware comparisons, regex, empty checks) and multi-column sorting with priority and Shift / Cmd-click headers.

## 9. Installation: installers and portable packages

Every release publishes standalone binaries, portable packages and installers for macOS, Windows and Linux on [GitHub Releases](https://github.com/ahxwd/esduo/releases).

| Platform | Installer | Portable package | Standalone binary |
| --- | --- | --- | --- |
| macOS | `esduo-<version>-macos-arm64.dmg` (Apple Silicon), `esduo-<version>-macos-amd64.dmg` (Intel) | `esduo-<version>-macos-<arch>-portable.zip` containing `EsDuo.app` | `esduo-<version>-macos-<arch>` |
| Windows | `esduo-<version>-windows-amd64-setup.exe` (NSIS) | `esduo-<version>-windows-amd64-portable.zip` containing `EsDuo/EsDuo.exe` | `esduo-<version>-windows-amd64.exe` |
| Linux | `esduo-<version>-linux-amd64.deb`, `esduo-<version>-linux-amd64.rpm` | `esduo-<version>-linux-amd64-portable.tar.gz` | `esduo-<version>-linux-amd64` |

- Portable packages need no administrator rights and do not touch system install directories; settings, credentials and history still live in the local config directory (override with `ESDUO_HOME`).
- Verify downloads with `SHA256SUMS.txt` (`shasum -a 256 -c` on macOS, `sha256sum -c` on Linux).

## 10. Debug logs, notifications and troubleshooting

- **Debug mode**: Settings → Logs writes connection tests, overview refreshes, searches, index actions, Any Request calls and errors to `debug.log` in the config directory; logs never contain passwords, API keys or tokens.
- **Log archives**: when `debug.log` reaches 4 MiB or crosses midnight it rotates into `debug-<time>.log.gz` (0600). Archives older than the configured retention (1–90 days, default 7), beyond 200 files or 64 MiB are pruned automatically. **Compress & Clean Now** triggers this manually and archive count / size is shown in Settings → Logs.
- **Feedback**: **Report an issue** zips the debug log, copies its path and opens a prefilled GitHub Issue page; attach the zip to the issue.
- **Notifications and errors**: the status-bar bell records update notices, connection failures and config read errors; startup problems also appear in the top banner. Check the connection dialog **Test connection** steps and read-only state first when a request is rejected.

## 11. Credential safety and write protection

- **Credential isolation**: `connections.json` stores only non-sensitive fields; Basic passwords, API keys, the app-lock hash and update tokens live in `credentials.json` with `0600` permissions.
- **Safe defaults**: new connections default to production + read-only, with the environment guard colour reflected on the sidebar status dot and the workspace top strip.
- **Read-only interception**: read-only connections disable write actions in the UI and reject them in the state layer and before any request — index create / delete, open / close, Refresh, Flush, Force Merge, alias changes and `PUT` / `DELETE` / `PATCH` plus mutating `POST` in Any Request (only read-only POST queries are allowed).
- **High-risk confirmations**: deleting indices on writable connections requires typing the confirmation word and explains irreversible impact; Force Merge, alias changes and similar actions require explicit confirmation.
- **Local first**: the app contacts only the Elasticsearch nodes you configure; GitHub is contacted only for update checks, downloads, the website or feedback. Locking disconnects every connection and clears workspace tabs immediately.
