# EsDuo

![version](https://img.shields.io/badge/version-0.2.3-blue)
![Go](https://img.shields.io/badge/Go-1.27.3-00ADD8)
![platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)
![UI](https://img.shields.io/badge/UI-MyGo%20Native-6E56CF)
![languages](https://img.shields.io/badge/languages-English%20%7C%20%E4%B8%AD%E6%96%87-green)
![license](https://img.shields.io/badge/license-AGPL--3.0-blue)

**EsDuo is a cross-platform Elasticsearch desktop client built with Go and MyGo Native UI** — native GPU rendering, zero WebView, pure Go with no cgo, running on macOS, Windows and Linux.

EsDuo rewrites the Chrome extension **elasticsearch-head** (`webbrowser/es`) into a native desktop application following KafkaDuo's tech stack and architecture: multi-connection management, isolated credential storage, bilingual UI, flat themes with preview cards, an app lock with biometrics, debug logging and online updates.

[中文说明](README.zh-CN.md) · [Website](https://esduo.pages.dev/) · [User guide](https://esduo.pages.dev/docs) · [Releases](https://github.com/ahxwd/esduo/releases)

---

## Features

### Connections

- **KafkaDuo-style sidebar**: a header connection search box with live stats (`2 connections · 1 online` / `Matching 1 / 2 connections`), compact single-line connection rows (chevron, status dot, name, spinner while connecting and a `⋯` lifecycle menu), and a right-click menu with expand / collapse, connect / reconnect / disconnect, edit, duplicate, copy name / address, move to folder and delete. Double-clicking a disconnected connection connects it.
- **Collapsible tree**: expanded connections show 集群 (cluster overview), 索引 (index management + a toggleable index search row with refresh) and 查询与请求 (structured query, Any Request) sections, each collapsible; compact 22px tree rows, expand / collapse all with one click, and a single status dot that folds in the environment colour once connected.
- **Connection folders**: create folders inline at the bottom of the sidebar (no modal dialog); rename / delete from the folder context menu; drag connections onto a folder to group by environment, team or project, drag them back to the top level, or right-click the empty sidebar area to create a connection or folder. Searching keeps folders with matches expanded.
- **Multiple concurrent connections**: each connection owns an independent runtime session (health, node/index tree, request-history draft); switching or disconnecting never interferes with others.
- **Environment tags & read-only mode**: new connections default to the production environment (red guard strip) and read-only mode; turn read-only off explicitly in the editor when writes are needed. Tag each connection as Dev / Test / Staging / Prod with an optional warning-colour override; the badge appears in the sidebar, and a coloured guard strip marks the top of the workspace (prod red, staging orange, test green by default). Read-only connections show a "Read-only" pill and block index creation / deletion, open / close, Refresh, Flush, Force Merge, alias changes and PUT / DELETE / PATCH as well as mutation-capable POST endpoints (`_delete_by_query`, `_update_by_query`, `_bulk`, `_close`, `_refresh`, `_aliases`, `_cluster/settings`, …) in Any Request before any network call; only known read-only POST endpoints such as `_search`, `_count`, `_mget`, `_analyze` and `_explain` are allowed.
- **Connection editor**: widened to 860px with grouped cards (Basic info / Node addresses / Auth & TLS / Environment & safety / Connection test), a folder selector, and inline validation for name, addresses, auth and timeout.
- **Connection-state protection**: editing, copying and deleting are blocked while connecting or connected; disconnecting closes all tabs of that connection and clears its runtime snapshot while keeping the saved profile.
- **Access & auth**:
  - Multiple node addresses (comma / newline / space separated); missing schemes default to `http://`; failed requests automatically fail over and remember the preferred node;
  - Auth modes: None, Basic (username / password), API Key (encoded Base64 or `id:api_key`, sent as `Authorization: ApiKey`);
  - Optional TLS certificate verification skip (self-signed / test environments);
  - Configurable request timeout (default 10000 ms, range 1–120000 ms).
- **Step-by-step connection test**: config validation → node handshake (`GET /`) → cluster health (`_cluster/health`), each showing duration and result.
- **Accidental-close protection**: clicking the backdrop or pressing Esc in the connection dialog does not dismiss it; only Cancel / Save / Save & Connect close it.
- **Cluster-grouped top tabs and copyable details**: the top tab strip groups open tabs by cluster with status / environment badges, and clicking any tab switches the active connection group automatically; detail dialogs, key-value rows, read-only JSON / log views and table cells support drag-selection and Cmd/Ctrl+C copying. A settings action sits beside the new-connection / sidebar toggle in the top row.
- **KafkaDuo-style status bar**: connection title with environment and read-only badges, connection state, wide-window active-tab / index context, auto-lock state, process RSS / CPU sampling, one-click memory release with toast / notification, and the fixed all-tabs / notifications / settings / lock anchors.

### Cluster overview

- Health card: status (GREEN / YELLOW / RED), nodes / data nodes, active shards, active primary shards, unassigned shards, initializing / relocating shards, active shards percentage and delayed unassigned shards; when unhealthy, clickable diagnostic counters filter the shard table, and healthy clusters show "No anomalies".
- Node table: master badge, name, configured connection address, version, roles, heap usage and percentage (plus memory, CPU, load, disk and uptime from `_nodes/stats`), with node detail dialog. Cluster-internal host / IP / transport addresses reported by `_nodes` and `_cat/shards` only appear in the detail dialogs under explicit "cluster-internal" labels, so K8s / NAT deployments never show unreachable internal addresses in the main views.
- Per-disk usage: the cluster overview "Disks" card lists each node's `_nodes/stats/fs` `fs.data[]` data paths / mount points with type, total, used, available and usage percentage; the node detail dialog shows the same per-disk breakdown.
- Shard distribution: the overview "Shard distribution (nodes × indices)" matrix renders shards as small coloured squares (green STARTED, yellow initializing / recovering, blue relocating, grey unassigned; solid for primaries, tinted for replicas, number = shard id, hover for state and reason, click a square to open shard details and allocation diagnostics).
- Alias list, index preview table (with primary / non-replica and replica storage columns) with shared RED / YELLOW / closed health filter chips, and unready-shard warnings; tables hug their row count with internal scrolling, and node / shard / disk / shard-distribution / index preview / alias cards collapse with a compact 22px chevron.
- Shard table with keyword filter and unready-only toggle; clicking a row opens shard details with online `POST _cluster/allocation/explain` diagnostics (`can_allocate`, unassigned info, per-node deciders, raw JSON).
- Top bar and status bar always show the active connection, health pill, cluster name, node count, version and index count.
- **Table filtering and sorting**: every table across the app has top-right Filter and Sort controls — combine multiple conditions with AND / OR across fields and operators (contains, equals, comparisons, regex, empty / not empty), and sort by multiple columns with priority and ascending / descending order; clickable headers stay in sync and Shift / Cmd-click adds extra sort columns.

### Index management

- Filterable index table: index-name / alias search and shared RED / YELLOW / closed health filter chips; the table hugs its rows and scrolls internally; columns show name, health, status (open / closed), primaries, replicas, docs, deleted docs, primary (non-replica) store size, replica store size, aliases and an Index details action.
- Index details dialog: basics (health, status, shards, docs, total / primary store / replica store, aliases) plus every setting from `GET {index}/_settings?flat_settings=true` (refresh interval `refresh_interval`, creation time, UUID, created version, store type, codec, routing / allocation, etc.), with copy / raw settings JSON; the "Shard disk locations" table combines the node's `fs.data[]` to show each shard's node and data paths / mount points.
- Create-index dialog with index name, primaries and replicas validation.
- Row context menu / double-click actions:
  - Index details (settings, refresh interval, disk locations and shard distribution)
  - Browse documents (double-click)
  - Manage aliases (list, remove, add via `POST _aliases`)
  - Analyze text (`POST {index}/_analyze`, optional analyzer, position / token / type / offset)
  - Refresh, Flush
  - Optimize (Force Merge dialog: `max_num_segments`, `only_expunge_deletes`, `flush`)
  - Open / Close index (depending on current state)
  - Delete index (writable connections require secondary confirmation by typing `确认` / `CONFIRM`; read-only connections disable the action)

### Document browser

- `query_string` search box (Enter or click Search; empty means `match_all`).
- Page size (1–10000), sort field (`_doc`, `_score` and mapping fields) and ascending / descending order.
- Virtualized hit table: `_index`, `_id`, `_score` and flattened `_source` columns.
- Paging bar with total (`≥10000` prefix), current range and elapsed time.
- Selected row opens the `_source` panel with formatted JSON, keyword highlight search (`Ctrl+F` to focus, previous / next matches), table / JSON views and per-field copy.
- Export results as **JSON** (full raw response) or **CSV** via the native save dialog.

### Structured query

- Index expression input (`_all`, index name, wildcard) with mapping field loading.
- Clause rows: `must` / `must_not` / `should` slots, field dropdown (`match_all`, `_all`, mapping fields), operators following the field type: `term`, `match`, `match_phrase`, `wildcard`, `prefix`, `fuzzy`, `query_string`, `range`, `exists`, `missing`.
- `range` supports lower / upper bounds and comparison operators; `exists` / `missing` need no value.
- Add / remove clauses; empty clauses or `match_all` produce `{"match_all":{}}`.
- Live DSL preview, table / JSON / `_source` result views, copy and JSON / CSV export.
- Results search box: filters table rows by keyword across index, `_id` and `_source` (`n / total hits`) with glyph-level highlighting in table cells and `_source` cards; in JSON view it reports occurrence counts with previous / next match navigation. `Ctrl+F` focuses the search box. Opening the page only loads field mappings and does not run a query until Search is clicked.

### Any Request

- Any HTTP method (GET / POST / PUT / DELETE / HEAD / PATCH) and API address: the address field is prefilled with the active cluster node (e.g. `http://127.0.0.1:9200/_search`) so only the path needs editing; relative paths still get a leading `/`, while full URLs on other hosts are rejected so credentials never leave the configured cluster.
- JSON body editor with live validation, pretty formatting and clearing.
- 14 preset endpoint menu items (cluster info, health, state, nodes, stats, `_cat/*`, templates, `_search`, …).
- Request history sidebar: deduplicated by method and path, up to 100 entries, click to restore, persisted to `request_history.json`; history is stored per connection and never shows or overwrites another cluster's history.
- Response viewer with status code, method / path, actual node address, duration, byte count, one-click copy and **JSON / table** views: `_search` hits flatten into an `_index` / `_id` / `_score` + `_source` table, arrays of objects become rows, and plain objects flatten into field / value rows; copy or export as `.json` / `.txt`.
- The configured cluster address lives inside the API address field instead of the page header; the response search box (`Ctrl+F` to focus) highlights matches in JSON view with occurrence count and previous / next navigation, and filters rows with highlighting in table view.

### Appearance, settings center, app lock

- **Themes**: follow-system, built-in light / dark, plus 5 flat palettes shared with KafkaDuo — One Dark Pro Flat (`#282c34`), One Dark Pro Night Flat (`#16191d`), One Light Flat (`#fafafa`), GitHub Light (`#f6f8fa` sidebar) and GitHub Light Flat. The settings center presents them as grouped miniature-window preview cards (System / Light / Dark).
- **Display & layout**: font family (System default / Sans / Serif / Monospace), font size (80%–140%, backed by five semantic font sizes and a 4-point spacing grid), window opacity (75%–100%), sidebar collapse persisted, default page size for browsing and queries; long settings and form explanations fold into label tooltips to keep pages compact.
- **App icon**: Default, Dark, Light, Mono and a custom image (PNG / JPEG, resized to a square icon), applied to the window and the macOS Dock.
- **Settings workspace page**: settings open as an independent workspace page (the sidebar and status anchors stay interactive, and selecting a tab closes settings); left category navigation (General, Browsing & Query, Logs, About) with a search box that filters categories and jumps to the first match; Reset Defaults / Cancel / Apply / Save Settings footer.
- **Export / import settings**: `esduo-settings` JSON containing preferences only (no passwords, API keys, app-lock hash or update token).
- **App lock**: set, change and clear a password in Settings; lock from the status bar or after an idle auto-lock interval, disconnecting every session and clearing all tabs; unlock with the password or platform biometrics (Touch ID on macOS, Windows Hello on Windows, triggered only on explicit click). Only a salted PBKDF2-HMAC-SHA256 hash (100,000 iterations) is stored in `credentials.json` (0600).
- **Custom window chrome**: the title bar and tab strip merge into one 38px row with platform-aware window-control slots; tabs offer close-current / close-left / close-right context actions; the 28px status bar pins [All tabs] [Notifications] [Settings] [Lock] anchors, with a searchable all-tabs switcher and a notification center for update, connection-failure and config-load events; macOS menu bar adds Settings… (`CmdOrCtrl+,`).
- **In-app changelog & feedback**: About page shows the bundled changelog for the current release (older notes live in previous GitHub Releases); Logs page can zip `debug.log` and open a prefilled GitHub issue page.
- **Debug mode**: writes connection tests, overview refreshes, searches, index actions, requests and errors to `debug.log` (never passwords, API keys or tokens); copy, export, clear and open log directory from Settings.
- **Online updates**: stable / prerelease channels; when a newer release is found, download and install it in place — signed builds use the MyGo native updater first, while other builds pick the platform installer / portable package from GitHub Releases, download through an optional HTTPS mirror, always verify the official SHA-256 checksum, show download / install phases and progress, and offer an immediate restart after installation.
- **Pure native**: only `github.com/egoist/mygo` and the standard library `net/http`; no cgo.

---

## Mapping from elasticsearch-head

| es-head (Chrome extension) | EsDuo native client |
| --- | --- |
| Overview cluster health / nodes / indices | Overview tab (health cards, node table, aliases, index preview, unready shards, shard explain) |
| Indices table, create index | Indices tab + create-index dialog |
| Browser (query_string, paging, sorting, detail) | Document browser tab (virtualized table, paging, sorting, `_source` detail, JSON / CSV export) |
| Structured Query | Structured query tab (bool builder, DSL preview, table / JSON / `_source` views) |
| Any Request | Any Request tab (method / path / JSON body, presets, history, formatted response) |
| Index Actions: refresh / flush / optimize / open / close / delete / alias / analyze | Index table context menu and dialogs |
| Header health display | Top bar health pill, cluster name and node count, status bar |
| Multi-cluster connections | Multi-connection manager, failover, isolated credentials, bilingual UI, themed settings center and app lock |

---

## Install & run

Download the installer for your platform from [Releases](https://github.com/ahxwd/esduo/releases):

- **macOS**: open `esduo-<version>-arm64.dmg` (Apple Silicon) or `esduo-<version>-amd64.dmg` (Intel), then drag EsDuo into Applications; or download `esduo-<version>-<arch>-portable.zip` and run `EsDuo.app` directly.
- **Windows**: run the NSIS setup `esduo-setup-<version>-amd64.exe`; or use `esduo-<version>-windows-amd64-portable.zip` and run `EsDuo/EsDuo.exe`.
- **Linux**: install `esduo_<version>_amd64.deb` with `apt` / `dpkg`, or the matching `.rpm` package with `dnf` / `rpm`; or extract `esduo-<version>-linux-amd64.tar.gz` and run it directly.

Releases publish installers and portable packages for every platform, together with `SHA256SUMS.txt`.

On first launch:

1. Click **New Connection** in the top chrome row and enter node addresses (e.g. `http://localhost:9200`) and auth mode;
2. Click **Connect** on the row to test and connect; health, nodes and indices load automatically;
3. Open Overview, Indices, Structured Query or Any Request from the sidebar tree, or click an index name to browse documents.

> Write operations (delete index, close index, modify aliases, Force Merge, …) affect the real cluster; use with care.

---

## Build from source

Requirements: Go 1.27.3 (pinned in `go.mod`) and the `github.com/egoist/mygo` CLI (invoked via `go tool mygo`, no separate install needed).

```bash
# Run tests and native UI static checks
go test ./...
go tool mygo vet .

# Build the current host platform's installers and portable packages
./scripts/build-all.sh
# or build a specific target
./scripts/build-all.sh darwin/arm64

# Regenerate the website guide pages /docs and /zh/docs from docs/guide*.md
python3 scripts/build-site-docs.py
```

`scripts/build-all.sh` builds installers and portable packages for the current host platform (or explicit targets) with `go tool mygo build`:

| Host | Installers under `build/` | Portable package |
| --- | --- | --- |
| macOS | `darwin-<arch>/esduo-<version>-<arch>.dmg` | `darwin-<arch>/esduo-<version>-<arch>-portable.zip` (contains `EsDuo.app`) |
| Windows | `windows-amd64/esduo-setup-<version>-amd64.exe` (NSIS) | `windows-amd64/esduo-<version>-windows-amd64-portable.zip` |
| Linux | `linux-<arch>/esduo_<version>_<arch>.deb`, `esduo-<version>-1.<rpm-arch>.rpm` | `linux-<arch>/esduo-<version>-linux-<arch>.tar.gz` |

App bundles, raw binaries, icons, plist files, install scripts, package build files and intermediate archives are discarded from `build/` after packaging.

---

## Project structure

```
.
├── main.go                  # Entry point: load config, init theme/language/updater, open window
├── mygo.json                # MyGo app metadata (name, identifier, version, output dir)
├── es/                      # Elasticsearch protocol layer (pure Go, independently testable)
│   ├── config.go            # Profiles, address normalization, validation
│   ├── client.go            # HTTP client, auth, multi-address failover, API error parsing
│   ├── cluster.go           # Health, nodes, indices, aliases, shards, per-disk usage, connection test
│   ├── index_detail.go      # Index details: GET {index}/_settings parsing and flattening
│   ├── raw.go               # Any REST request, JSON pretty-print / validation, presets
│   ├── search.go            # Search, hit parsing, field flattening, summaries
│   ├── mapping.go           # Mapping field parsing
│   ├── structured.go        # Structured query builder and operator table
│   ├── admin.go             # Index management: create / delete / refresh / flush / forcemerge / alias / analyze
│   └── export.go            # Search result JSON / CSV export
├── biometric/               # Platform biometrics (Touch ID via purego+LocalAuthentication, Windows Hello via WinRT)
├── state/                   # App state and async actions (Signal driven)
│   ├── app_state.go         # Connections, tabs, overview refresh, index and alias actions
│   ├── app_lock.go          # Lock / unlock, password management, disconnect-and-clear, biometric unlock
│   ├── folders.go           # Connection folders: create / rename / delete and profile assignment
│   ├── browser.go           # Document browser state, search and paging
│   ├── query.go             # Structured query clauses and execution
│   ├── console.go           # Any Request draft, send and history
│   ├── update.go            # Online update state
│   ├── debuglog.go          # Debug log
│   └── i18n.go              # tr / trf helpers
├── ui/                      # MyGo Native UI views (package uiapp)
│   ├── workspace.go         # Root layout, sidebar/workspace split, custom title bar, tabs, status bar, auto-lock timer
│   ├── sidebar.go           # KafkaDuo-style sidebar: search, folders, collapsible sections
│   ├── conn_modal.go        # New / edit connection dialog and connection tests
│   ├── settings_modal.go    # Categorized settings center: appearance, display, startup, export/import, app lock, logs, about
│   ├── settings_io.go       # esduo-settings export / import
│   ├── feedback.go          # Debug log zip + GitHub issue URL
│   ├── lock_screen.go       # Lock screen with password and biometric unlock
│   ├── app_dialog.go        # Shared dialog chrome and pinned status bar
│   ├── overview_view.go     # Cluster overview
│   ├── cluster_details.go   # Disk usage card, shard distribution squares and shard disk locations
│   ├── indices_view.go      # Index management and action dialogs
│   ├── index_detail_dialog.go # Index detail dialog (settings, refresh interval, disk locations)
│   ├── browser_view.go      # Document browser and export
│   ├── query_view.go        # Structured query
│   ├── console_view.go      # Any Request
│   ├── hit_table.go         # Virtualized hit table
│   ├── highlight.go         # In-result keyword search, highlighting spans and safety caps
│   ├── themes.go            # Flat theme palettes, grouping and font family resolution
│   ├── changelog_view.go    # In-app changelog dialog (embedded copy of CHANGELOG.md)
│   ├── appicon.go           # App icon variants and custom icon storage
│   ├── theme.go             # Design tokens, shared styles and helpers
│   └── i18n.go              # tr / trf helpers
├── storage/                 # Atomic local storage
│   ├── store.go             # connections.json / credentials.json / preferences.json
│   ├── app_lock.go          # PBKDF2 app-lock hash management
│   └── history.go           # request_history.json
├── i18n/                    # Runtime translation table (Chinese source strings → English)
├── update/                  # GitHub Releases / custom feed checks
├── resources/               # App icon and assets
├── scripts/build-all.sh     # Host-platform installer build script (dmg / setup exe / deb + rpm)
├── website/                 # Static bilingual website (English default at /, Chinese at /zh/)
├── docs/screenshots/        # UI screenshots (en / zh-CN)
└── webbrowser/es/           # Original elasticsearch-head Chrome extension (reference)
```

---

## Local data files

The config directory defaults to the system user config directory under `EsDuo/` and can be overridden with `ESDUO_HOME`.

| File | Contents | Notes |
| --- | --- | --- |
| `connections.json` | Connection names, node addresses, auth mode, TLS options, timeout | **No** passwords or API keys |
| `credentials.json` | Basic passwords, API keys, app-lock salt & hash, update access token | Mode `0600`, separated from connections |
| `preferences.json` | Theme, language, font family, app icon, window opacity, default page size, auto-connect, debug mode, auto-lock minutes, biometric toggle, sidebar layout, last index per profile | — |
| `request_history.json` | Any Request history (deduplicated, up to 100) | Mode `0600` |
| `debug.log` | Debug-mode runtime log (no passwords / API keys / tokens) | Written only when debug mode is on |
| `custom_icon.png` | Custom app icon (local image squared) | — |

All writes use atomic replacement (temp file + sync + rename + directory sync) to avoid config corruption on abnormal exit.

---

## Testing

```bash
go test ./...        # es / biometric / storage / state / i18n / update / ui unit and headless UI tests
go tool mygo vet .   # MyGo native UI static checks (untracked reads, writes inside bindings, …)
./scripts/check-licenses.sh  # verify dependency licenses against THIRD_PARTY_NOTICES.md
```

- `es/`: httptest-driven protocol tests (address normalization, auth, failover, overview / mapping / search parsing, query building, index actions, Any Request).
- `biometric/`, `storage/`, `state/`: app-lock hashing, persistence and state transitions, plus multi-cluster isolation and boundary / scale tests.
- `i18n/`: language normalization and format-verb consistency in the catalog.
- `ui/`: MyGo Tester headless view tests (empty state, connection editor, connected sidebar and views, document browser, language switch, theme previews, settings center search and categorization, app-lock flow, lock screen, settings export/import, changelog sync).
- Regenerate website screenshots with `ESDUO_SCREENSHOTS=1 go test ./ui/ -run TestGenerateScreenshots`.

---

## License

[GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0-or-later).

Third-party dependency licenses and attributions are listed in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and can be verified with
`./scripts/check-licenses.sh`.
