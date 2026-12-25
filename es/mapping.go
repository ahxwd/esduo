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
	"strings"
)

// FieldInfo is one mapped field of an index.
type FieldInfo struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Searchable bool   `json:"searchable"`
}

// GetFields calls GET {index}/_mapping and flattens every properties tree
// (including multi-fields under "fields") into a sorted field list. Both the
// typeless ES 7+ mapping and pre-7 typed mappings are supported.
func GetFields(ctx context.Context, c *Client, index string) ([]FieldInfo, error) {
	index = strings.TrimLeft(strings.TrimSpace(index), "/")
	if index == "" {
		return nil, fmt.Errorf("索引不能为空")
	}
	resp, err := c.JSON(ctx, "GET", "/"+index+"/_mapping", nil, nil)
	if err != nil {
		return nil, err
	}
	fields := ParseMappingFields(resp.Body)
	return fields, nil
}

// ParseMappingFields extracts fields from a raw _mapping response.
func ParseMappingFields(raw []byte) []FieldInfo {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return nil
	}
	found := map[string]FieldInfo{}
	for _, indexVal := range root {
		indexMap, ok := indexVal.(map[string]any)
		if !ok {
			continue
		}
		mappings, ok := indexMap["mappings"].(map[string]any)
		if !ok {
			continue
		}
		collectMappingNode("", mappings, found)
	}
	out := make([]FieldInfo, 0, len(found))
	for _, f := range found {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func collectMappingNode(prefix string, node map[string]any, out map[string]FieldInfo) {
	if props, ok := node["properties"].(map[string]any); ok {
		walkProperties(prefix, props, out)
		return
	}
	// Pre-7 typed mapping: { "typeName": { "properties": {...} } } — typing
	// "_doc" or any other type name is simply skipped as a path segment.
	for key, val := range node {
		if key == "properties" || key == "dynamic" || key == "_meta" || key == "_source" || key == "dynamic_templates" {
			continue
		}
		child, ok := val.(map[string]any)
		if !ok {
			continue
		}
		if props, hasProps := child["properties"].(map[string]any); hasProps {
			walkProperties(prefix, props, out)
			continue
		}
		// Multi-type mapping or nested type object.
		if _, hasType := child["type"].(string); hasType {
			continue
		}
		collectMappingNode(prefix, child, out)
	}
}

func walkProperties(prefix string, props map[string]any, out map[string]FieldInfo) {
	for name, val := range props {
		spec, ok := val.(map[string]any)
		if !ok {
			continue
		}
		full := name
		if prefix != "" {
			full = prefix + "." + name
		}
		typ, _ := spec["type"].(string)
		if typ == "nested" || typ == "object" || typ == "" {
			if sub, ok := spec["properties"].(map[string]any); ok {
				walkProperties(full, sub, out)
			}
			if typ == "nested" {
				if _, exists := out[full]; !exists {
					out[full] = FieldInfo{Name: full, Type: "nested"}
				}
			}
			continue
		}
		searchable := true
		if iv, ok := spec["index"].(bool); ok && !iv {
			searchable = false
		}
		if existing, ok := out[full]; !ok || existing.Type == "" {
			out[full] = FieldInfo{Name: full, Type: typ, Searchable: searchable}
		}
		if subFields, ok := spec["fields"].(map[string]any); ok {
			for subName, subVal := range subFields {
				subSpec, ok := subVal.(map[string]any)
				if !ok {
					continue
				}
				subType, _ := subSpec["type"].(string)
				if subType == "" {
					subType = typ
				}
				subFull := full + "." + subName
				out[subFull] = FieldInfo{Name: subFull, Type: subType, Searchable: true}
			}
		}
	}
}
