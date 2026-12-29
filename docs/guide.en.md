# EsDuo User Guide

This guide walks through EsDuo's everyday workflow: creating your first connection, checking cluster health and diagnostics, managing indices, browsing documents, building structured queries and using the Any Request console, followed by the settings workspace page, app lock, portable installation and credential safety. For the complete feature list see the [README](../README.md) and [CHANGELOG](../CHANGELOG.md).

> Screenshots were captured from v0.2.3 (2026-12-29) against a sample Elasticsearch cluster (English UI, macOS light theme, 1440×900). The Chinese version is available at [esduo.pages.dev/zh/docs](https://esduo.pages.dev/zh/docs) and the Markdown source lives at [docs/guide.en.md](https://github.com/ahxwd/esduo/blob/main/docs/guide.en.md).

## Interface overview

The main window is made up of these regions:

- **Merged chrome row**: New Connection, Settings and the sidebar collapse / expand toggle on the left, with workspace tabs grouped by cluster connection on the right. The title bar and tab strip share one 38px row that reserves safe space for macOS traffic lights or Windows / Linux caption buttons. Each group shows a status dot, environment badge, connection name and tab count, and clicking any tab switches the active connection automatically. Right-clicking a tab offers Close tab / Close all to the left / Close all to the right; blank space remains draggable.
- **Dockable sidebar**: connection search and live stats (`1 connection · 1 online` / `Matching 1 / 2 connections`) at the top, folders and the connection tree below, and an inline "+ New Folder" entry pinned at the bottom. Each connection row is one compact line: expander, status dot, name, environment badge, read-only badge and the `...` menu. Once connected, the status dot uses the environment guard colour (production red, staging orange, test green); connecting, error and idle keep warning, danger and neutral colours.
- **Connection tree**: expanding a connection shows three collapsible groups — Cluster, Indices and Query & Request. The Indices group header carries a search toggle and a refresh button; clicking search reveals the index search field temporarily. Tree rows use a compact 22px height.
- **Workspace**: a 4px environment guard strip sits at the top of the right-hand workspace in the connection's guard colour, followed by the active tab or the settings page. Page headers show the connection name, environment badge, health pill and page-level actions; there is no duplicated global connection bar.
- **Content-driven heights and collapsing**: node / shard / index preview / alias cards collapse with a compact 22px chevron. Tables size to their actual rows (up to 8 rows for overview cards and 12 for detail tables on wide windows, dropping to 5 / 7 below 1180px) and scroll internally past the cap, while empty and short states shrink automatically.
- **Status bar**: pinned to the bottom of the window across tabs, pages and dialogs. The left shows the disambiguated connection title with environment / read-only badges and connection state; wide windows add the active tab label and index count; the right shows process RSS / CPU with a Release memory action, plus the pinned `[All tabs] [Notifications] [Settings] [Lock]` anchors (Lock is hidden when no app-lock password is configured), and Settings / Lock stay clickable until the app is locked.
- **Table filtering and sorting**: every table has Filter and Sort controls at its top right. Filter supports multiple conditions combined with AND / OR, field and operator selection (contains, equals, comparisons, regex, empty / not empty) and live row filtering; Sort supports multiple ordered columns with ascending / descending direction and priority, stays in sync with sortable column headers, and supports Shift / Cmd-click to add columns.
- **Detail and table copying**: detail dialogs, key-value detail rows, read-only JSON / log views and table cells support drag-selection, Cmd/Ctrl+C copying and right-click Copy / Select All.

### All tabs and notifications

- **All tabs** (status-bar search anchor): opens a quick switcher over open tabs, filterable by connection name, environment, tab kind and title; click a row to switch and close the overlay.
- **Notifications** (status-bar bell anchor): aggregates in-app events such as a new release, connection failures and local configuration read errors. It shows an unread count and can be cleared in one click.

## 1. Connect to an Elasticsearch cluster

Click **New Connection** on the left of the top chrome row to open the connection dialog. It is grouped into **Basic info**, **Node addresses**, **Authentication & TLS**, **Environment & safety** and **Connection test** cards. Clicking the backdrop or pressing Esc does not close the dialog; entered values are preserved.

### Basic info

| Field | Description |
| --- | --- |
| Connection name | Required; shown in the sidebar, tabs and status bar, e.g. `Local dev cluster` |
| Folder (optional) | Empty means top level; pick an existing folder from the select, or create one at the bottom of the sidebar first |
| Request timeout (ms) | Defaults to `10000`; must be a positive number up to 120000 |

Node addresses live in their own **Node addresses** card: multiple addresses are supported (comma or newline separated), missing schemes default to `http://`, and failed requests automatically fail over to healthy nodes while remembering the preferred node.

### Authentication & TLS

| Auth mode | Fields | Notes |
| --- | --- | --- |
| None | — | Sends no auth header; choose Basic or API Key if the cluster has security enabled |
| Basic (username / password) | Username, password | Sent as `Authorization: Basic` |
| API Key | API Key | Accepts an encoded API Key (Base64) or `id:api_key`, sent as `Authorization: ApiKey` |

The card also provides **Skip TLS certificate verification (self-signed / test only)**. Passwords and API keys are stored only in `credentials.json` (0600), never in `connections.json`.

### Environment & safety

| Field | Description |
| --- | --- |
| Environment | Dev / Test / Staging / Prod; new connections default to Production |
| Top guard border colour | Follow environment default / Red / Orange / Yellow / Green / Blue / Purple / Gray |
| Read-only mode | On by default for new connections; when enabled it blocks index create / delete, open / close, Refresh, Flush, Force Merge, alias changes and PUT / DELETE / PATCH plus mutation-capable POST endpoints (`_delete_by_query`, `_bulk`, `_close`, …) in Any Request in the UI, the state layer and before any request is sent; only read-only POST endpoints such as `_search`, `_count`, `_mget`, `_analyze` and `_explain` stay allowed |

**Safe defaults**: new connections start in the production environment (red guard strip at the top of the workspace) with read-only mode enabled. To perform writes, turn read-only off explicitly in the connection editor and save.

### Test and save

- **Test connection** steps through configuration validation, node handshake (`GET /`) and cluster health (`_cluster/health`), showing per-step duration, pass / fail state and details.
- **Inline validation**: missing name, invalid addresses, missing credentials or invalid timeout errors appear directly under the matching field.
- **Save / Save & Connect**: saved connections appear in the sidebar; double-click a disconnected row or use the `...` / right-click menu to connect.

### Sidebar and connection folders

- The top search box filters by connection name, address and auth mode, reports the match count and automatically expands folders that contain matches.
- Connection row context menus / the `...` menu offer connect, reconnect, disconnect, edit, duplicate, copy name / address, move to folder and delete. Editing, duplicating and deleting are blocked while connecting or connected; disconnecting closes every tab of that connection and clears its runtime snapshot.
- Click **+ New Folder** at the bottom of the sidebar to type a name inline and save (Enter works) without a modal dialog. Right-click a folder to rename or delete it; deleting a folder moves its connections back to the top level instead of deleting them.
- Drag a connection row onto a folder to group it, or onto empty space to move it back to the top level. Right-click empty sidebar space to create a connection or folder.

## 2. Cluster overview and health diagnostics

![Cluster overview and health diagnostics](screenshots/en/01-overview.png)

Click **Cluster Overview** in the sidebar (or the shortcut on the empty workspace) after connecting. From top to bottom:

- **Cluster health**: status badge, nodes / data nodes, active shards, active primary shards, unassigned shards, initializing / relocating shards, active shards percentage and delayed unassigned shards.
- **Diagnostic strip**: when anomalies exist, clickable counters appear below the statistic tiles (Unassigned / Initializing / Relocating / Delayed unassigned). Clicking a counter turns on "Unready only", fills the shard filter below and expands the shard card; a healthy cluster shows just one line, "No anomalies".
- **Cluster info**: configured connection address, cluster name, UUID, version (including distribution and Lucene version), master node, node count, index count, shard count, document count, storage and fetch time.
- **Unready shards**: shown only when some shards are not `STARTED`, listing the reason and duration. Click a row or **View reason** to open shard details and run `POST _cluster/allocation/explain` for the diagnosis and raw JSON response.
- **Nodes**: master marker, name, configured connection address, roles, heap, memory, CPU, load, disk, uptime and **Details**. Clicking a row or Details opens the node dialog with all node parameters, attributes and the per-disk capacity breakdown from `fs.data[]` in `_nodes/stats/fs`.
- **Disks**: lists each node's data paths / mount points with type, total, used, available and usage percentage.
- **Shard distribution (nodes × indices)**: a matrix of small coloured squares showing which shards live on each node: green STARTED, yellow initializing / recovering, blue relocating, grey unassigned; solid squares are primaries, tinted ones replicas, the number is the shard id, hover for full state and reason, click a square to open shard details with allocation diagnostics, and unassigned shards get their own last row.
- **Shards**: filter by index / node / state / reason, the "Unready only" switch and a **Clear shard filters** action. The table supports dynamic height and horizontal scrolling; click a row or **Details** for shard parameters and allocation diagnostics.
- **Index overview**: total index, document and storage counts plus the first 10 indices; when indices are unhealthy or closed, shared `All / RED / YELLOW / Closed` health chips appear to filter the preview rows; **View all indices** opens the index management page.
- **Aliases**: lists related indices and index counts per alias.

All overview tables show the connection's configured address instead of pod-internal addresses reported by `_nodes` / `_cat/shards`; cluster-internal host / IP / transport values remain only in node and shard detail dialogs under explicit "cluster-internal" labels for diagnostics. Long explanations live in tooltips, and the 22px chevron at the left of each card title collapses its body.

## 3. Index management

![Index management and health filters](screenshots/en/02-indices.png)

Click **Index Management** in the sidebar. The header provides Refresh and **New Index**, while the toolbar contains:

- **Index-name / alias filter**: type to filter by index name or alias in real time; when filtering, `Showing x / y indices` appears next to the filter.
- **Health filter chips**: the same `All / RED / YELLOW / Closed` chips as the overview, showing only categories that exist; they combine with the name filter.
- **Clear index filters**: resets both name and health filters.
- **Row-hugging table**: the table sizes to its rows and caps with internal scrolling when long (up to 12 rows on wide windows, 7 on narrow windows).

Columns are index name, health, status (open / closed), primaries, replicas, docs, deleted docs, store size, aliases and an **Index details** action. Double-clicking a row opens the document browser; clicking Index details or using the right-click / `...` menu offers:

- **Index details**: basics plus every setting from `GET {index}/_settings?flat_settings=true` (refresh interval, creation time, UUID, created version, store type, codec, routing / allocation, etc.), copy / view the raw settings JSON, and a shard disk location table derived from each node's `fs.data[]`.
- **Browse documents**: opens the index in a document browser tab.
- **Manage aliases…**: list existing aliases, remove aliases and add a new alias via `POST _aliases`.
- **Test analyzer…**: calls `POST {index}/_analyze` with an optional analyzer and shows position / token / type / offset.
- **Refresh / Flush**: executes the real refresh and flush requests.
- **Optimize (Force Merge)…**: max segments, only expunge deletes and flush options.
- **Open / Close index**: shown according to the current state.
- **Delete index…**: requires confirmation and is irreversible.

The **New Index** dialog validates the index name (lowercase; must not contain spaces, commas, quotes, `* ? " < > / \`, and must not start with `- _ +`), primaries (1–1024) and replicas (0–1024). With zero replicas cluster health may show YELLOW.

## 4. Document browser, search and export

![Document browser and field details](screenshots/en/03-browse.png)

Click an index name in the sidebar index list (or double-click an index table row) to open a document browser tab.

### Query toolbar

- **Query**: Elasticsearch `query_string` syntax such as `status:200 AND message:error`; empty matches all. Press Enter or click Search to run.
- **Page size**: 1–10000; the default comes from the settings page.
- **Sort field**: unsorted (by relevance), `_doc`, `_score` and fields from the index mapping; a descending switch appears for an explicit field.
- **Search**: the primary action; the header also offers Refresh, Structured Query, Export JSON and Export CSV.

### Results and paging

Hits appear in a virtualized table with `_index`, `_id`, `_score` and flattened `_source` field columns; the column set follows the current result fields, with resizable columns and horizontal scrolling. The paging bar shows total hits, current range and elapsed time, plus first / previous / next page.

### Document details

Selecting a hit opens the detail pane below the split (click it again to deselect):

- **Table / JSON views**: the table view lists flattened fields and values (including nested paths such as `nested.path`), while JSON shows formatted `_source`. Copy `_source` / `_id` or individual field values.
- **Detail search**: `Ctrl+F` focuses the search box; type a keyword to count and highlight matches with previous / next navigation.
- **Export**: Export JSON saves the raw search response; Export CSV writes `_index,_type,_id,_score` plus all `_source` columns.

## 5. Structured query

![Structured query builder](screenshots/en/04-query.png)

Click **Structured Query** in the sidebar. Opening the page only loads index field mappings; no search runs until you click Search.

### Building a query

- **Index**: pick from the cluster index list (including `_all`), choose **Page size**, **Output** (table / JSON), **Load fields** and **Show query DSL**.
- **Condition rows**: each row combines a `must` / `must_not` / `should` slot, a field, an operator and a value. Operators follow the field type: `term`, `match`, `match_phrase`, `wildcard`, `prefix`, `fuzzy`, `query_string`, `range`, `exists`, `missing`.
- **range**: supports lower / upper bounds with `gt` / `gte` / `lt` / `lte` and needs at least one bound; `exists` / `missing` need no value.
- **Add / remove clauses**: **+ Add condition** appends a row and Delete removes it; empty clauses or `match_all` produce `{"match_all":{}}`.
- **Live DSL**: **Show query DSL** expands the request body preview, which can be copied to the clipboard or reused in Any Request.

### Viewing results

- **Output views**: table, raw JSON response, or **Show as `_source` JSON** to inspect each hit's source.
- **Result search**: `Ctrl+F` focuses the search box. The table view filters rows by keyword and reports `n / total hits`, highlighting matches at glyph level in table cells and `_source` cards; the JSON view reports occurrence counts with previous / next navigation that scrolls the current match into view. Copy result JSON or export JSON / CSV.
- **Paging**: the result table follows the page size and scrolls through hits.

## 6. Any Request console

Click **Any Request** in the sidebar. The API address field is prefilled with the active cluster node (e.g. `http://127.0.0.1:9200/_search`) instead of repeating the address in the page header, and stays in sync after switching or reconnecting. On read-only connections `PUT` / `DELETE` / `PATCH` requests and mutation-capable `POST` endpoints (`_delete_by_query`, `_update_by_query`, `_bulk`, `_close`, `_aliases`, `_cluster/settings`, …) are blocked before they leave the app; only read-only POST endpoints such as `_search`, `_count`, `_mget`, `_analyze` and `_explain` are allowed.

- **Method and API address**: `GET` / `POST` / `PUT` / `DELETE` / `HEAD` / `PATCH`. The address field accepts a full URL or a relative path: a full URL must point at a node configured for the active connection (only its path and query are sent; other hosts and embedded credentials are rejected), while relative paths get a leading `/`.
- **Body**: JSON editor with live validation, Pretty formatting and Clear.
- **Presets**: a menu of common endpoints including cluster info, health, state, nodes, stats, `_cat/*`, templates and `_search`.
- **Request history**: deduplicated by method and path, keeping up to 100 entries; click to restore into the editor; persisted per connection to `request_history.json` (0600) so clusters never share or overwrite each other's history.
- **Send and response**: shows status code, method / path, actual node address, elapsed time and byte count; switch between **JSON / table** views: `_search` responses expand into an `_index` / `_id` / `_score` + `_source` hits table, arrays of objects become rows, and plain objects flatten into field / value rows; pretty-printed JSON; copy or export the response as `.json` / `.txt`.
- **Response search**: `Ctrl+F` focuses the search box. JSON view counts keyword occurrences with previous / next navigation; table view filters rows and highlights cells with an `n / total hits` count.

## 7. Appearance, settings page and app lock

![Settings workspace page and theme previews](screenshots/en/05-settings.png)

Click the gear anchor **Open settings** in the status bar to open the settings page. Settings are now an **independent workspace page**: the sidebar and status bar anchors remain interactive, and clicking any tab or sidebar entry closes settings and returns to that page; Close or Cancel returns to the previous tab. The left column holds category navigation (General / Browsing & Query / Logs / About) with a search box, and the footer stays pinned with Reset Defaults / Cancel / Apply / Save Settings.

### General: appearance, display and layout

- **Theme**: follow-system, built-in light / dark, and five flat native palettes (One Dark Pro Flat, One Dark Pro Night Flat, One Light Flat, GitHub Light, GitHub Light Flat), grouped into System / Light / Dark preview cards.
- **App icon**: Default, Dark, Light, Mono or a custom image (PNG / JPEG, automatically cropped to a square).
- **Interface language**: Chinese / English.
- **Font and font size**: font family (System default / Sans / Serif / Monospace) and font size (80%–140%, default 100%) applied to all interface text.
- **Window opacity**: 75%–100%.
- **Startup**: optionally auto-connect the last active connection (off by default).
- **Config directory**: shows the local config directory path with a button to open it.
- **Export / import settings**: `esduo-settings` JSON contains preferences only — never passwords, API keys, the app-lock hash or update tokens; imports apply immediately.
- **App lock**: set / change / clear the password, configure idle auto-lock and biometric unlock, or lock immediately.

### Browsing & Query

Default page size controls the page size of subsequently opened document browser and structured query tabs (1–10000).

### Logs and About

- **Logs**: enable debug mode to write `debug.log` in the config directory (never passwords, API keys or tokens); copy, export, clear and open the log directory, or use **Report an issue** to bundle the zipped log with a prefilled GitHub Issue.
- **About**: current version, open-source license (GNU AGPL-3.0) and third-party dependency notices, in-app changelog for the current release, update channel and check for updates; a newer release can be downloaded and installed in place with an optional HTTPS download mirror, mandatory official SHA-256 verification, visible download / install progress and an immediate restart action.

### App lock and biometrics

![App lock screen](screenshots/en/06-lock.png)

- After setting an app-lock password, a lock anchor appears in the status bar. Clicking **Lock** or exceeding the idle auto-lock interval immediately disconnects all connections and clears workspace tabs, leaving only the lock screen.
- Unlock with the app-lock password (press Enter to submit) or platform biometrics (Touch ID on macOS, Windows Hello on Windows), invoked only when you click unlock.
- The app-lock password is stored only as a salted PBKDF2-HMAC-SHA256 hash (100,000 iterations) in `credentials.json` with 0600 permissions.

## 8. Installation: installers and portable packages

Every release ships both installers and no-install portable packages on GitHub Releases:

| Platform | Installer | Portable package (unpack and run) |
| --- | --- | --- |
| macOS | `esduo-<version>-arm64.dmg` (Apple Silicon), `esduo-<version>-amd64.dmg` (Intel); drag into Applications | `esduo-<version>-arm64-portable.zip`, `esduo-<version>-amd64-portable.zip`; unzip and run `EsDuo.app` |
| Windows | `esduo-setup-<version>-amd64.exe` (NSIS installer) | `esduo-<version>-windows-amd64-portable.zip`; unzip and run `EsDuo/EsDuo.exe` |
| Linux | `esduo_<version>_amd64.deb`, `esduo-<version>-1.x86_64.rpm` | `esduo-<version>-linux-amd64.tar.gz`; extract and run the launcher script / executable inside |

- Portable packages do not touch system install directories and need no administrator rights, which suits USB drives or temporary troubleshooting. Settings, credentials and request history still stay in the local config directory (override with `ESDUO_HOME`).
- Releases also include `SHA256SUMS.txt` so downloads can be verified with `shasum -a 256 -c` or `sha256sum -c`.

## 9. Debug logs, notifications and troubleshooting

- **Notification center** records update notices, connection failure reasons and config read errors; the status-bar bell shows the unread count, opening it marks entries read and it can be cleared in one click.
- **Debug mode** enabled under Settings → Logs records connection tests, overview refreshes, searches, index actions, Any Request calls and errors to `debug.log` in the config directory; logs never contain passwords, API keys, the app-lock hash or tokens.
- **Report an issue** zips the debug log, copies its path and opens a prefilled GitHub Issue page; attach the zip to the issue.
- Startup problems such as a config read error appear in the top banner and the notification center; all connection profiles, credentials and preferences stay in the local config directory.

## 10. Credential safety and write protection

- **Credential isolation**: `connections.json` stores only non-sensitive fields (name, addresses, auth mode, TLS, timeout, environment, read-only); Basic passwords, API keys, the app-lock hash and update tokens live in `credentials.json` with 0600 permissions.
- **Safe defaults**: new connections default to production + read-only, with the environment guard colour reflected on the sidebar status dot and the workspace top strip.
- **Read-only interception**: read-only connections disable write actions in the UI and reject them again in the state layer and before any request — index create / delete, open / close, Refresh, Flush, Force Merge, alias changes and `PUT` / `DELETE` / `PATCH` plus mutation-capable `POST` in Any Request (only read-only POST queries are allowed).
- **High-risk confirmations**: index delete, Force Merge, alias changes and similar dialogs require explicit confirmation and explain the impact of irreversible actions.
- **Local first**: the app only contacts the Elasticsearch nodes you configure; GitHub is contacted only for update checks, the website or issue feedback. Locking the app disconnects every connection and clears workspace tabs immediately.
