// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"fmt"
	"strings"
)

// Boolean clause slots of the structured query builder, mirroring es-head.
const (
	BoolMust    = "must"
	BoolMustNot = "must_not"
	BoolShould  = "should"
)

// Operator identifiers supported by the structured query builder.
const (
	OpMatchAll    = "match_all"
	OpQueryString = "query_string"
	OpTerm        = "term"
	OpMatch       = "match"
	OpMatchPhrase = "match_phrase"
	OpWildcard    = "wildcard"
	OpPrefix      = "prefix"
	OpFuzzy       = "fuzzy"
	OpRange       = "range"
	OpExists      = "exists"
	OpMissing     = "missing"
)

// BoolSlots lists clause slots in UI order.
var BoolSlots = []string{BoolMust, BoolMustNot, BoolShould}

// Clause is one filter row of the structured query builder.
type Clause struct {
	Bool   string // must | must_not | should
	Field  string // field name, "_all" or "match_all"
	Op     string // one of the Op* constants
	Value  string
	LowOp  string // gt | gte
	Low    string
	HighOp string // lt | lte
	High   string
}

var (
	// AllFieldOps are the operators usable with the synthetic "_all" field.
	AllFieldOps = []string{OpQueryString}
	// TextFieldOps are offered for text / keyword / string fields.
	TextFieldOps = []string{OpTerm, OpMatch, OpMatchPhrase, OpWildcard, OpPrefix, OpFuzzy, OpQueryString, OpRange, OpExists, OpMissing}
	// KeywordOps are offered for keyword (exact) fields.
	KeywordOps = []string{OpTerm, OpWildcard, OpPrefix, OpQueryString, OpRange, OpExists, OpMissing}
	// ValueFieldOps are offered for numeric, date and ip fields.
	ValueFieldOps = []string{OpTerm, OpRange, OpQueryString, OpExists, OpMissing}
	// BooleanFieldOps are offered for boolean fields.
	BooleanFieldOps = []string{OpTerm, OpExists, OpMissing}
)

// OpsForFieldType returns the operators offered for a mapping type.
func OpsForFieldType(typ string) []string {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "", "_all":
		return AllFieldOps
	case "text", "string", "match_only_text", "search_as_you_type":
		return TextFieldOps
	case "keyword", "constant_keyword", "wildcard":
		return KeywordOps
	case "boolean":
		return BooleanFieldOps
	case "geo_point", "geo_shape", "shape", "binary", "dense_vector", "sparse_vector", "rank_features":
		return []string{OpExists, OpMissing}
	default:
		// long, integer, short, byte, double, float, half_float, scaled_float,
		// date, date_nanos, ip, token_count, unsigned_long, version, alias…
		return ValueFieldOps
	}
}

// BuildQuery translates structured clauses into a Query DSL object.
// Empty clauses produce {"match_all":{}}.
func BuildQuery(clauses []Clause) map[string]any {
	must := make([]any, 0, len(clauses))
	mustNot := make([]any, 0, len(clauses))
	should := make([]any, 0, len(clauses))
	hasMatchAll := false
	for _, cl := range clauses {
		field := strings.TrimSpace(cl.Field)
		op := strings.TrimSpace(cl.Op)
		boolSlot := strings.TrimSpace(cl.Bool)
		if boolSlot == "" {
			boolSlot = BoolShould
		}
		if field == "match_all" || op == OpMatchAll {
			hasMatchAll = true
			continue
		}
		if field == "" || field == "_all" {
			field = ""
		}
		if op == "" {
			if field == "" {
				op = OpQueryString
			} else {
				op = OpTerm
			}
		}
		var clause any
		switch op {
		case OpQueryString:
			q := map[string]any{"query": cl.Value}
			if field != "" {
				q["default_field"] = field
			}
			clause = map[string]any{OpQueryString: q}
		case OpTerm:
			if field == "" {
				continue
			}
			clause = map[string]any{OpTerm: map[string]any{field: cl.Value}}
		case OpMatch:
			if field == "" {
				continue
			}
			clause = map[string]any{OpMatch: map[string]any{field: cl.Value}}
		case OpMatchPhrase:
			if field == "" {
				continue
			}
			clause = map[string]any{OpMatchPhrase: map[string]any{field: cl.Value}}
		case OpWildcard:
			if field == "" {
				continue
			}
			clause = map[string]any{OpWildcard: map[string]any{field: cl.Value}}
		case OpPrefix:
			if field == "" {
				continue
			}
			clause = map[string]any{OpPrefix: map[string]any{field: cl.Value}}
		case OpFuzzy:
			if field == "" {
				continue
			}
			clause = map[string]any{OpFuzzy: map[string]any{field: cl.Value}}
		case OpRange:
			if field == "" {
				continue
			}
			r := map[string]any{}
			lowOp := strings.TrimSpace(cl.LowOp)
			if lowOp == "" {
				lowOp = "gte"
			}
			highOp := strings.TrimSpace(cl.HighOp)
			if highOp == "" {
				highOp = "lte"
			}
			if strings.TrimSpace(cl.Low) != "" {
				r[lowOp] = cl.Low
			}
			if strings.TrimSpace(cl.High) != "" {
				r[highOp] = cl.High
			}
			if len(r) == 0 {
				continue
			}
			clause = map[string]any{OpRange: map[string]any{field: r}}
		case OpExists:
			if field == "" {
				continue
			}
			clause = map[string]any{OpExists: map[string]any{"field": field}}
		case OpMissing:
			if field == "" {
				continue
			}
			// "missing" is expressed as must_not exists.
			mustNot = append(mustNot, map[string]any{OpExists: map[string]any{"field": field}})
			continue
		default:
			continue
		}
		switch boolSlot {
		case BoolMust:
			must = append(must, clause)
		case BoolMustNot:
			mustNot = append(mustNot, clause)
		default:
			should = append(should, clause)
		}
	}
	if len(must) == 0 && len(mustNot) == 0 && len(should) == 0 {
		_ = hasMatchAll
		return map[string]any{OpMatchAll: map[string]any{}}
	}
	boolObj := map[string]any{}
	if len(must) > 0 {
		boolObj["must"] = must
	}
	if len(mustNot) > 0 {
		boolObj["must_not"] = mustNot
	}
	if len(should) > 0 {
		boolObj["should"] = should
	}
	return map[string]any{"bool": boolObj}
}

// BuildSearchBody wraps a structured query with paging and optional sort.
func BuildSearchBody(clauses []Clause, from, size int, sortField string, sortDesc bool) map[string]any {
	if from < 0 {
		from = 0
	}
	if size < 0 {
		size = 0
	}
	body := map[string]any{
		"query": BuildQuery(clauses),
		"from":  from,
		"size":  size,
	}
	if sf := strings.TrimSpace(sortField); sf != "" {
		order := "asc"
		if sortDesc {
			order = "desc"
		}
		body["sort"] = []any{map[string]any{sf: map[string]any{"order": order}}}
	}
	return body
}

// ValidateClause performs light client-side validation and returns a
// user-facing error for incomplete range/term rows.
func ValidateClause(cl Clause) error {
	field := strings.TrimSpace(cl.Field)
	op := strings.TrimSpace(cl.Op)
	if field == "match_all" || op == OpMatchAll {
		return nil
	}
	if field == "" || field == "_all" {
		if op == OpQueryString && strings.TrimSpace(cl.Value) == "" {
			return fmt.Errorf("请填写查询内容")
		}
		return nil
	}
	switch op {
	case OpRange:
		if strings.TrimSpace(cl.Low) == "" && strings.TrimSpace(cl.High) == "" {
			return fmt.Errorf("范围查询至少填写上界或下界")
		}
	case OpExists, OpMissing:
		return nil
	default:
		if strings.TrimSpace(cl.Value) == "" {
			return fmt.Errorf("请填写 %s 的查询值", field)
		}
	}
	return nil
}
