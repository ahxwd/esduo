// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Hit is one document in a search response.
type Hit struct {
	Index     string
	Type      string
	ID        string
	Score     float64
	HasScore  bool
	Source    map[string]any
	Fields    map[string]any
	Sort      []any
	Highlight map[string]any
	Raw       map[string]any
}

// Value returns a display string for a meta field (_index, _id, _score …) or
// a (possibly dotted/nested) field of _source.
func (h Hit) Value(field string) string {
	switch field {
	case "_index":
		return h.Index
	case "_type":
		return h.Type
	case "_id":
		return h.ID
	case "_score":
		if !h.HasScore {
			return "-"
		}
		return strconv.FormatFloat(h.Score, 'f', -1, 64)
	case "_source":
		return h.SourceText()
	}
	v, ok := lookupPath(h.Source, field)
	if !ok {
		return ""
	}
	return FormatValue(v)
}

func lookupPath(src map[string]any, path string) (any, bool) {
	if src == nil {
		return nil, false
	}
	if v, ok := src[path]; ok {
		return v, true
	}
	parts := strings.Split(path, ".")
	var cur any = src
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[p]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

// FormatValue renders a decoded JSON value as compact text for tables.
func FormatValue(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// SourceText returns the indented JSON of _source.
func (h Hit) SourceText() string {
	if h.Source == nil {
		if len(h.Raw) > 0 {
			if b, err := json.MarshalIndent(h.Raw, "", "  "); err == nil {
				return string(b)
			}
		}
		return ""
	}
	b, err := json.MarshalIndent(h.Source, "", "  ")
	if err != nil {
		return ""
	}
	return string(b)
}

// FlattenDoc flattens nested objects into dotted keys; arrays and scalars are
// formatted compactly.
func FlattenDoc(src map[string]any) map[string]string {
	out := map[string]string{}
	var walk func(prefix string, v any)
	walk = func(prefix string, v any) {
		switch t := v.(type) {
		case map[string]any:
			if len(t) == 0 {
				out[prefix] = "{}"
				return
			}
			for k, child := range t {
				next := k
				if prefix != "" {
					next = prefix + "." + k
				}
				walk(next, child)
			}
		default:
			out[prefix] = FormatValue(t)
		}
	}
	for k, v := range src {
		walk(k, v)
	}
	return out
}

// SearchResult is a parsed _search response together with the raw JSON.
type SearchResult struct {
	Took             int
	TimedOut         bool
	Total            int64
	TotalRelation    string
	MaxScore         float64
	HasMaxScore      bool
	TotalShards      int
	SuccessfulShards int
	FailedShards     int
	ScrollID         string
	Hits             []Hit
	Aggregations     map[string]any
	Raw              any
	RawJSON          string
}

// TotalLabel renders "123" or "≥10000" for relation gte.
func (r *SearchResult) TotalLabel() string {
	if r.TotalRelation == "gte" {
		return "≥" + FormatCount(r.Total)
	}
	return FormatCount(r.Total)
}

// Columns lists the flattened _source keys across all hits, sorted, capped at
// limit (0 means no cap). Meta columns are added by the UI.
func (r *SearchResult) Columns(limit int) []string {
	seen := map[string]bool{}
	for _, h := range r.Hits {
		flat := FlattenDoc(h.Source)
		for k := range flat {
			seen[k] = true
		}
	}
	cols := make([]string, 0, len(seen))
	for k := range seen {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	if limit > 0 && len(cols) > limit {
		cols = cols[:limit]
	}
	return cols
}

// NormalizeIndexExpr trims slashes and whitespace from an index expression;
// empty or "all" becomes "_all".
func NormalizeIndexExpr(index string) string {
	index = strings.Trim(strings.TrimSpace(index), "/")
	if index == "" || index == "*" {
		return "_all"
	}
	return index
}

// Search runs POST {index}/_search with body.
func Search(ctx context.Context, c *Client, index string, body any) (*SearchResult, error) {
	index = NormalizeIndexExpr(index)
	if body == nil {
		body = map[string]any{"query": map[string]any{"match_all": map[string]any{}}}
	}
	resp, err := c.JSON(ctx, "POST", "/"+index+"/_search", body, nil)
	if err != nil {
		return nil, err
	}
	return ParseSearchResponse(resp.Body)
}

// ParseSearchResponse parses a raw _search JSON body.
func ParseSearchResponse(raw []byte) (*SearchResult, error) {
	var env struct {
		Took     int    `json:"took"`
		TimedOut bool   `json:"timed_out"`
		ScrollID string `json:"_scroll_id"`
		Shards   struct {
			Total      int `json:"total"`
			Successful int `json:"successful"`
			Failed     int `json:"failed"`
		} `json:"_shards"`
		Hits struct {
			Total    json.RawMessage `json:"total"`
			MaxScore *float64        `json:"max_score"`
			Hits     []struct {
				Index     string          `json:"_index"`
				Type      string          `json:"_type"`
				ID        string          `json:"_id"`
				Score     *float64        `json:"_score"`
				Source    json.RawMessage `json:"_source"`
				Fields    map[string]any  `json:"fields"`
				Sort      []any           `json:"sort"`
				Highlight map[string]any  `json:"highlight"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("解析搜索响应失败：%w", err)
	}
	res := &SearchResult{
		Took:             env.Took,
		TimedOut:         env.TimedOut,
		ScrollID:         env.ScrollID,
		TotalShards:      env.Shards.Total,
		SuccessfulShards: env.Shards.Successful,
		FailedShards:     env.Shards.Failed,
	}
	if env.Hits.MaxScore != nil {
		res.MaxScore = *env.Hits.MaxScore
		res.HasMaxScore = true
	}
	res.Total, res.TotalRelation = parseTotal(env.Hits.Total)

	pretty, _ := PrettyJSON(raw)
	res.RawJSON = pretty
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var root map[string]any
	if dec.Decode(&root) == nil {
		res.Raw = root
		if aggs, ok := root["aggregations"].(map[string]any); ok {
			res.Aggregations = aggs
		}
	}
	var rawHits []any
	if root != nil {
		if hitsObj, ok := root["hits"].(map[string]any); ok {
			rawHits, _ = hitsObj["hits"].([]any)
		}
	}

	for i, rh := range env.Hits.Hits {
		hit := Hit{
			Index:     rh.Index,
			Type:      rh.Type,
			ID:        rh.ID,
			Fields:    rh.Fields,
			Sort:      rh.Sort,
			Highlight: rh.Highlight,
		}
		if rh.Score != nil {
			hit.Score = *rh.Score
			hit.HasScore = true
		}
		if len(rh.Source) > 0 && string(rh.Source) != "null" {
			d := json.NewDecoder(strings.NewReader(string(rh.Source)))
			d.UseNumber()
			var src map[string]any
			if d.Decode(&src) == nil {
				hit.Source = src
			}
		}
		if i < len(rawHits) {
			hit.Raw, _ = rawHits[i].(map[string]any)
		}
		res.Hits = append(res.Hits, hit)
	}
	return res, nil
}

func parseTotal(raw json.RawMessage) (int64, string) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return 0, "eq"
	}
	if strings.HasPrefix(trimmed, "{") {
		var obj struct {
			Value    int64  `json:"value"`
			Relation string `json:"relation"`
		}
		if json.Unmarshal([]byte(trimmed), &obj) == nil {
			if obj.Relation == "" {
				obj.Relation = "eq"
			}
			return obj.Value, obj.Relation
		}
	}
	var n int64
	if json.Unmarshal([]byte(trimmed), &n) == nil {
		return n, "eq"
	}
	return 0, "eq"
}

// Summary renders "命中 N 条 · 耗时 X ms".
func (r *SearchResult) Summary() string {
	return fmt.Sprintf("命中 %s 条 · 耗时 %d ms", r.TotalLabel(), r.Took)
}
