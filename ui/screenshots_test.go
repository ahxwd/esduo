// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/i18n"
	"mygo-esduo/state"
	"mygo-esduo/storage"
)

// registerScreenshotCJKFont registers a CJK-capable font with MyGo's headless
// text engine under the first "sans" candidate family for the host platform.
// The tester renderer does not inherit desktop font fallback, so without this
// the Chinese documentation screenshots lose every CJK glyph.
func registerScreenshotCJKFont(t *testing.T) bool {
	t.Helper()
	cands := fontFamilyCandidates("sans")
	if len(cands) == 0 {
		return false
	}
	family := cands[0]
	paths := []string{
		os.Getenv("ESDUO_CJK_FONT"),
		"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
		"/Library/Fonts/Arial Unicode.ttf",
		"/System/Library/Fonts/Hiragino Sans GB.ttc",
		"/System/Library/Fonts/PingFang.ttc",
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/truetype/noto/NotoSansSC-Regular.ttf",
		"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
		"/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
		"C:\\Windows\\Fonts\\msyh.ttc",
		"C:\\Windows\\Fonts\\msyh.ttf",
		"C:\\Windows\\Fonts\\simhei.ttf",
		"C:\\Windows\\Fonts\\arialuni.ttf",
	}
	for _, path := range paths {
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil || len(data) == 0 {
			continue
		}
		if err := ui.RegisterFont(data, family); err == nil {
			return true
		}
	}
	t.Log("no CJK font found for headless screenshots; Chinese glyphs may be missing")
	return false
}

// TestScreenshotFontRendersCJK guards the documentation screenshot pipeline:
// when a CJK font is available it must be drawn, not silently dropped.
func TestScreenshotFontRendersCJK(t *testing.T) {
	if !registerScreenshotCJKFont(t) {
		t.Skip("no CJK font available on this host")
	}
	tt := ui.NewTester(func() {
		ui.Text("中文渲染验证").Style(s.Font(fontFamilyCandidates("sans")[0]), s.FontSize(20))
	}, 220, 60)
	t.Cleanup(tt.Close)
	tt.Frame()
	r, ok := tt.Find("中文渲染验证")
	if !ok || r.W < 40 || r.H < 10 {
		t.Fatalf("CJK text box = %+v ok=%v, want visible glyphs", r, ok)
	}
	img := tt.Image()
	dark := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if x >= 0 && y >= 0 && x < img.Rect.Dx() && y < img.Rect.Dy() {
				if img.RGBAAt(x, y).R < 128 && img.RGBAAt(x, y).G < 128 && img.RGBAAt(x, y).B < 128 {
					dark++
				}
			}
		}
	}
	if dark < 20 {
		t.Fatalf("CJK test text painted only %d dark pixels; font fallback is not working", dark)
	}
}

// TestGenerateScreenshots renders the current UI headlessly into
// docs/screenshots/zh-CN and docs/screenshots/en for the project website.
// It only runs when ESDUO_SCREENSHOTS=1 is set so ordinary test runs stay
// fast and do not write files.
func TestGenerateScreenshots(t *testing.T) {
	if os.Getenv("ESDUO_SCREENSHOTS") == "" {
		t.Skip("set ESDUO_SCREENSHOTS=1 to regenerate docs/screenshots")
	}
	registerScreenshotCJKFont(t)
	for _, lang := range []string{i18n.LanguageChinese, i18n.LanguageEnglish} {
		generateScreenshotsForLanguage(t, lang)
	}
	i18n.Set(i18n.LanguageChinese)
}

func generateScreenshotsForLanguage(t *testing.T, lang string) {
	t.Helper()
	en := lang == i18n.LanguageEnglish
	outDir := filepath.Join("..", "docs", "screenshots", "en")
	if !en {
		outDir = filepath.Join("..", "docs", "screenshots", "zh-CN")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	st := newTestState(t)
	i18n.Set(lang)
	prefs := st.Prefs.Peek()
	prefs.Language = lang
	prefs.Theme = ""
	st.Prefs.Set(prefs)

	p := sampleProfile()
	if en {
		p.Name = "Production · Shanghai"
	} else {
		p.Name = "生产集群 · 上海"
	}
	p.URLs = "https://es.prod.internal:9200, https://es.prod.internal:9201, https://es.prod.internal:9202"
	installProfile(t, st, p)
	seedScreenshotCluster(st, p.ID, en)
	st.ProcessCPU.Set(18.0)
	st.ProcessMem.Set(96 << 20)

	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	defer tt.Close()
	tt.Frame()

	save := func(name string) {
		t.Helper()
		tt.Frame()
		img := tt.Image()
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatalf("encode %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(outDir, name), buf.Bytes(), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	// 01: cluster overview.
	st.OpenOverviewTab(nil)
	tt.Advance(30 * time.Millisecond)
	save("01-overview.png")

	// 08: node detail dialog (parameters, attributes and per-disk stats).
	nodeDetailLabel, closeLabel, cancelLabel := "查看节点详情 node-1", "关闭", "取消"
	if en {
		nodeDetailLabel, closeLabel, cancelLabel = "View node details node-1", "Close", "Cancel"
	}
	clickText(t, tt, nodeDetailLabel)
	tt.Advance(120 * time.Millisecond)
	save("08-node-detail.png")
	clickText(t, tt, closeLabel)
	tt.Advance(60 * time.Millisecond)

	// 02: index management.
	st.OpenIndicesTab(nil)
	tt.Advance(30 * time.Millisecond)
	save("02-indices.png")

	// 03: document browser on logs-2026-web with seeded hits.
	st.OpenBrowserTab(nil, "logs-2026-web")
	browserTab := st.ActiveTabID.Peek()
	if bd := st.BrowserDataFor(browserTab); bd != nil {
		bd.Loaded.Set(true)
		bd.Loading.Set(false)
		bd.Err.Set("")
		bd.Fields.Set(screenshotLogFields())
		bd.Result.Set(screenshotLogResult(en))
		bd.Selected.Set(0)
	}
	tt.Advance(30 * time.Millisecond)
	save("03-browse.png")

	// 04: structured query with seeded clauses and results.
	st.OpenQueryTab(nil)
	queryTab := st.ActiveTabID.Peek()
	if qd := st.QueryDataFor(queryTab); qd != nil {
		qd.Index.Set("orders-2026")
		qd.Loaded.Set(true)
		qd.Loading.Set(false)
		qd.Err.Set("")
		qd.Fields.Set(screenshotOrderFields())
		qd.Clauses.Set(screenshotOrderClauses())
		qd.Result.Set(screenshotOrderResult(en))
	}
	tt.Advance(30 * time.Millisecond)
	save("04-query.png")

	// 07: Any Request console with a seeded response and history.
	st.OpenConsoleTab(nil)
	tt.Advance(60 * time.Millisecond)
	d := st.Runtime(p.ID).Console
	consoleRaw := `{"took":12,"timed_out":false,"_shards":{"total":3,"successful":3,"skipped":0,"failed":0},"hits":{"total":{"value":12480320,"relation":"eq"},"max_score":1.0,"hits":[{"_index":"logs-2026-web","_id":"doc-a","_score":1.0,"_source":{"@timestamp":"2026-12-21T10:32:41Z","level":"INFO","service":"edge-gateway","status":200,"path":"/api/v1/orders","message":"order list fetched"}},{"_index":"logs-2026-web","_id":"doc-b","_score":0.9,"_source":{"@timestamp":"2026-12-21T10:32:44Z","level":"WARN","service":"orders-api","status":429,"path":"/api/v1/orders/4821","message":"rate limit exceeded"}}]}}`
	consolePretty, _ := es.PrettyJSON([]byte(consoleRaw))
	d.Method.Set("POST")
	d.Path.Set(p.PrimaryAddress() + "/logs-2026-web/_search")
	d.Body.Set("{\n  \"query\": {\n    \"match_all\": {}\n  },\n  \"size\": 20\n}")
	d.Result.Set(&es.RawResult{
		Method: "POST", Path: "/logs-2026-web/_search", Address: p.PrimaryAddress(),
		Status: 200, StatusText: "200 OK", DurationMs: 18,
		Body: consoleRaw, Pretty: consolePretty, IsJSON: true, Bytes: len(consoleRaw),
	})
	d.History.Set([]storage.RequestHistoryEntry{
		{ProfileID: p.ID, Method: "POST", Path: "/logs-2026-web/_search", Status: 200, At: "10:32:41"},
		{ProfileID: p.ID, Method: "GET", Path: "/_cluster/health", Status: 200, At: "10:31:06"},
		{ProfileID: p.ID, Method: "GET", Path: "/_cat/indices?v", Status: 200, At: "10:29:54"},
		{ProfileID: p.ID, Method: "POST", Path: "/_count", Body: `{"query":{"match_all":{}}}`, Status: 200, At: "10:28:20"},
	})
	tt.Advance(60 * time.Millisecond)
	save("07-console.png")

	// 05: settings center on the General page (theme previews visible).
	st.SettingsOpen.Set(true)
	tt.Advance(120 * time.Millisecond)
	save("05-settings.png")
	st.SettingsOpen.Set(false)
	tt.Frame()

	// 09: new connection dialog with sample values.
	newProfile := es.NewProfile()
	newProfile.Name = "Local dev cluster"
	newProfile.URLs = "http://localhost:9200"
	newProfile.AuthMode = es.AuthBasic
	newProfile.Username = "elastic"
	if !en {
		newProfile.Name = "本地开发集群"
	}
	shellFor(st).editing.Set(&newProfile)
	tt.Advance(120 * time.Millisecond)
	save("09-new-connection.png")
	clickText(t, tt, cancelLabel)
	tt.Advance(60 * time.Millisecond)

	// 10: Cmd/Ctrl+K command palette.
	shell := shellFor(st)
	shell.paletteQuery.Set("")
	shell.paletteIndex.Set(0)
	shell.paletteOpen.Set(true)
	tt.Advance(120 * time.Millisecond)
	save("10-command-palette.png")
	shell.paletteOpen.Set(false)
	tt.Advance(60 * time.Millisecond)

	// 06: lock screen after setting a password and locking.
	if err := st.SetAppLockPassword(nil, "", "esduo-demo"); err != nil {
		t.Fatal(err)
	}
	st.BiometricAvailable.Set(true)
	st.LockApp(nil)
	tt.Advance(700 * time.Millisecond)
	save("06-lock.png")
}

func seedScreenshotCluster(st *state.AppState, profileID string, en bool) {
	clusterName := "prod-es-01"
	version := "8.12.2"
	rt := st.Runtime(profileID)
	rt.Overview.Set(&es.Overview{
		Health: es.Health{
			ClusterName: clusterName, Status: "yellow",
			NumberOfNodes: 3, NumberOfDataNodes: 3,
			ActivePrimaryShards: 11, ActiveShards: 17,
			UnassignedShards: 1, ActiveShardsPercentAsNumber: 94.44,
		},
		Nodes: []es.NodeInfo{
			{
				ID: "n1", Name: "node-1", Host: "10.20.1.11", IP: "10.20.1.11",
				TransportAddress: "10.20.1.11:9300", Version: version,
				Roles: []string{"master", "data", "ingest"}, Master: true,
				HeapUsedBytes: 7_900_000_000, HeapMaxBytes: 16_000_000_000,
				CPUPercent: 34, HasCPU: true, CPUCores: 8, HasLoad: true, Load1m: 3.2, Load5m: 3.0, Load15m: 2.8,
				DiskTotalBytes: 2_000_000_000_000, DiskUsedBytes: 1_100_000_000_000, DiskAvailBytes: 900_000_000_000,
				MemUsedBytes: 21_000_000_000, MemTotalBytes: 32_000_000_000, UptimeMs: 29 * 24 * 3600 * 1000,
				Attributes: map[string]string{"rack": "rack-a", "zone": "cn-east-1a", "node.attr.data": "hot"},
				Disks: []es.DiskInfo{
					{Path: "/var/lib/elasticsearch/data", Mount: "/data", Type: "ext4", TotalBytes: 1_200_000_000_000, UsedBytes: 720_000_000_000, AvailBytes: 480_000_000_000},
					{Path: "/var/lib/elasticsearch/logs", Mount: "/logs", Type: "xfs", TotalBytes: 800_000_000_000, UsedBytes: 380_000_000_000, AvailBytes: 420_000_000_000},
				},
			},
			{
				ID: "n2", Name: "node-2", Host: "10.20.1.12", IP: "10.20.1.12",
				TransportAddress: "10.20.1.12:9300", Version: version,
				Roles:         []string{"data", "ingest"},
				HeapUsedBytes: 9_400_000_000, HeapMaxBytes: 16_000_000_000,
				CPUPercent: 41, HasCPU: true, CPUCores: 8, HasLoad: true, Load1m: 4.1, Load5m: 3.8, Load15m: 3.5,
				DiskTotalBytes: 2_000_000_000_000, DiskUsedBytes: 1_250_000_000_000, DiskAvailBytes: 750_000_000_000,
				MemUsedBytes: 23_000_000_000, MemTotalBytes: 32_000_000_000, UptimeMs: 29 * 24 * 3600 * 1000,
			},
			{
				ID: "n3", Name: "node-3", Host: "10.20.1.13", IP: "10.20.1.13",
				TransportAddress: "10.20.1.13:9300", Version: version,
				Roles:         []string{"data", "ingest"},
				HeapUsedBytes: 6_200_000_000, HeapMaxBytes: 16_000_000_000,
				CPUPercent: 27, HasCPU: true, CPUCores: 8, HasLoad: true, Load1m: 2.4, Load5m: 2.3, Load15m: 2.1,
				DiskTotalBytes: 2_000_000_000_000, DiskUsedBytes: 980_000_000_000, DiskAvailBytes: 1_020_000_000_000,
				MemUsedBytes: 18_000_000_000, MemTotalBytes: 32_000_000_000, UptimeMs: 29 * 24 * 3600 * 1000,
			},
		},
		Indices: []es.IndexSummary{
			{Name: "logs-2026-web", Health: "green", Status: "open", Pri: 3, Rep: 1, DocsCount: 12_480_320, DocsDeleted: 4_210, StoreSizeBytes: 8_600_000_000, PriStoreSizeBytes: 4_300_000_000, Aliases: []string{"logs-web", "logs"}},
			{Name: "logs-2026-api", Health: "green", Status: "open", Pri: 3, Rep: 1, DocsCount: 8_230_144, DocsDeleted: 512, StoreSizeBytes: 5_400_000_000, PriStoreSizeBytes: 2_700_000_000, Aliases: []string{"logs-api", "logs"}},
			{Name: "orders-2026", Health: "yellow", Status: "open", Pri: 2, Rep: 1, DocsCount: 1_204_880, DocsDeleted: 0, StoreSizeBytes: 2_400_000_000, PriStoreSizeBytes: 1_200_000_000, Aliases: []string{"orders"}},
			{Name: "metrics-2026-12", Health: "green", Status: "open", Pri: 1, Rep: 1, DocsCount: 48_220_901, DocsDeleted: 12_000, StoreSizeBytes: 22_400_000_000, PriStoreSizeBytes: 11_200_000_000, Aliases: []string{"metrics"}},
			{Name: "users", Health: "green", Status: "open", Pri: 1, Rep: 1, DocsCount: 92_120, DocsDeleted: 0, StoreSizeBytes: 48_000_000, PriStoreSizeBytes: 24_000_000},
			{Name: "events-2025", Health: "green", Status: "close", Pri: 1, Rep: 1, DocsCount: 3_100_000, StoreSizeBytes: 1_100_000_000, PriStoreSizeBytes: 550_000_000},
		},
		Aliases: []es.AliasInfo{
			{Alias: "logs", Indices: []string{"logs-2026-web", "logs-2026-api"}},
			{Alias: "logs-web", Indices: []string{"logs-2026-web"}},
			{Alias: "logs-api", Indices: []string{"logs-2026-api"}},
			{Alias: "orders", Indices: []string{"orders-2026"}},
			{Alias: "metrics", Indices: []string{"metrics-2026-12"}},
		},
		FetchedAt: time.Now(),
	})
	rt.OverviewLoaded.Set(true)
	rt.Health.Set(&es.Health{ClusterName: clusterName, Status: "yellow", NumberOfNodes: 3, NumberOfDataNodes: 3, ActiveShards: 17, ActiveShardsPercentAsNumber: 94.44})

	msg := "已连接"
	if en {
		msg = "Connected"
	}
	st.ConnStates.Set(map[string]state.ConnState{
		profileID: {
			Status: state.StatusConnected, Message: msg,
			ClusterName: clusterName, Version: version, Health: "yellow", Nodes: 3, Indices: 6,
			CheckedAt: time.Now(),
		},
	})
}

func screenshotLogFields() []es.FieldInfo {
	return []es.FieldInfo{
		{Name: "@timestamp", Type: "date", Searchable: true},
		{Name: "level", Type: "keyword", Searchable: true},
		{Name: "service", Type: "keyword", Searchable: true},
		{Name: "status", Type: "integer", Searchable: true},
		{Name: "latency_ms", Type: "float", Searchable: true},
		{Name: "path", Type: "keyword", Searchable: true},
		{Name: "message", Type: "text", Searchable: true},
	}
}

func screenshotLogResult(en bool) *es.SearchResult {
	levels := []string{"INFO", "INFO", "WARN", "INFO", "ERROR", "INFO", "INFO", "WARN"}
	services := []string{"edge-gateway", "orders-api", "orders-api", "payments", "payments", "search-api", "edge-gateway", "orders-api"}
	paths := []string{"/api/v1/orders", "/api/v1/orders/4821", "/api/v1/orders", "/api/v1/pay", "/api/v1/pay/callback", "/api/v1/search", "/api/v1/health", "/api/v1/orders/4821"}
	statuses := []int{200, 201, 200, 200, 502, 200, 200, 429}
	msgs := []string{
		"order list fetched",
		"order created",
		"order list fetched",
		"payment authorized",
		"upstream payment gateway timeout",
		"search query executed",
		"health check ok",
		"rate limit exceeded",
	}
	hits := make([]es.Hit, 0, len(msgs))
	base := time.Date(2026, 12, 21, 10, 32, 41, 0, time.UTC)
	for i := range msgs {
		ts := base.Add(time.Duration(i*3) * time.Second).Format(time.RFC3339)
		hits = append(hits, es.Hit{
			Index: "logs-2026-web", ID: "doc-" + string(rune('a'+i)), HasScore: true, Score: 1,
			Source: map[string]any{
				"@timestamp": ts,
				"level":      levels[i],
				"service":    services[i],
				"status":     statuses[i],
				"latency_ms": 14.0 + float64(i)*22.5,
				"path":       paths[i],
				"message":    msgs[i],
			},
		})
	}
	return &es.SearchResult{
		Took: 12, Total: 12_480_320, TotalRelation: "eq", MaxScore: 1, HasMaxScore: true,
		TotalShards: 3, SuccessfulShards: 3,
		Hits:    hits,
		RawJSON: `{"took":12,"timed_out":false}`,
	}
}

func screenshotOrderFields() []es.FieldInfo {
	return []es.FieldInfo{
		{Name: "order_id", Type: "keyword", Searchable: true},
		{Name: "user_id", Type: "keyword", Searchable: true},
		{Name: "status", Type: "keyword", Searchable: true},
		{Name: "region", Type: "keyword", Searchable: true},
		{Name: "amount", Type: "double", Searchable: true},
		{Name: "items", Type: "integer", Searchable: true},
		{Name: "created_at", Type: "date", Searchable: true},
	}
}

func screenshotOrderClauses() []*state.ClauseRow {
	mk := func(bool, field, op, val, lowOp, low, highOp, high string) *state.ClauseRow {
		return &state.ClauseRow{
			Bool: ui.NewSignal(bool), Field: ui.NewSignal(field), Op: ui.NewSignal(op), Value: ui.NewSignal(val),
			LowOp: ui.NewSignal(lowOp), Low: ui.NewSignal(low), HighOp: ui.NewSignal(highOp), High: ui.NewSignal(high),
		}
	}
	return []*state.ClauseRow{
		mk(es.BoolMust, "amount", es.OpRange, "", "gte", "100", "lte", "5000"),
		mk(es.BoolMust, "status", es.OpTerm, "paid", "", "", "", ""),
		mk(es.BoolMust, "region", es.OpTerm, "east-cn", "", "", "", ""),
		mk(es.BoolMustNot, "region", es.OpTerm, "test", "", "", "", ""),
		mk(es.BoolShould, "message", es.OpMatch, "expedited", "", "", "", ""),
	}
}

func screenshotOrderResult(en bool) *es.SearchResult {
	statuses := []string{"paid", "paid", "paid", "paid", "paid", "paid", "paid", "paid"}
	regions := []string{"east-cn", "east-cn", "north-cn", "east-cn", "south-cn", "east-cn", "east-cn", "north-cn"}
	amounts := []float64{1280.5, 349.0, 2199.0, 88.8, 760.0, 410.25, 1620.0, 95.0}
	items := []int{3, 1, 5, 1, 2, 2, 4, 1}
	hits := make([]es.Hit, 0, len(amounts))
	base := time.Date(2026, 12, 21, 9, 15, 0, 0, time.UTC)
	for i := range amounts {
		hits = append(hits, es.Hit{
			Index: "orders-2026", ID: "ord-20261221-" + string(rune('0'+i)), HasScore: true, Score: 2.5 - float64(i)*0.1,
			Source: map[string]any{
				"order_id":   "ord-20261221-" + string(rune('0'+i)),
				"user_id":    "u-" + string(rune('a'+i)) + "82",
				"status":     statuses[i],
				"region":     regions[i],
				"amount":     amounts[i],
				"items":      items[i],
				"created_at": base.Add(time.Duration(i*47) * time.Minute).Format(time.RFC3339),
			},
		})
	}
	return &es.SearchResult{
		Took: 18, Total: 42_180, TotalRelation: "eq", MaxScore: 2.5, HasMaxScore: true,
		TotalShards: 2, SuccessfulShards: 2,
		Hits:    hits,
		RawJSON: `{"took":18,"timed_out":false}`,
	}
}
