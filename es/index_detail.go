// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// IndexSetting is one flattened index setting key/value pair.
type IndexSetting struct {
	Key   string
	Value string
}

// IndexDetail is the index metadata shown by the index detail dialog: the
// flattened settings from GET {index}/_settings plus the frequently used
// attributes pulled out for quick reading.
type IndexDetail struct {
	Name   string
	Fields map[string]string
	List   []IndexSetting

	UUID             string
	ProvidedName     string
	CreationDate     string
	VersionCreated   string
	RefreshInterval  string
	NumberOfShards   string
	NumberOfReplicas string
	StoreType        string
	Codec            string

	RawSettings string
}

// FetchIndexDetail calls GET /{index}/_settings?flat_settings=true.
func FetchIndexDetail(ctx context.Context, c *Client, name string) (*IndexDetail, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("索引名称不能为空")
	}
	resp, err := c.JSON(ctx, "GET", "/"+url.PathEscape(name)+"/_settings?flat_settings=true", nil, nil)
	if err != nil {
		return nil, err
	}
	return ParseIndexDetail(name, resp.Body)
}

// ParseIndexDetail parses a _settings response. It accepts both the flat
// form (flat_settings=true) and the nested form returned by older clusters
// or by requests without the flat_settings flag.
func ParseIndexDetail(name string, raw []byte) (*IndexDetail, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, errors.New("索引设置响应为空")
	}
	var outer map[string]json.RawMessage
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&outer); err != nil {
		return nil, fmt.Errorf("解析索引设置失败：%w", err)
	}
	if len(outer) == 0 {
		return nil, fmt.Errorf("索引设置响应中没有索引 %s", name)
	}
	entryRaw, ok := outer[name]
	if !ok {
		keys := make([]string, 0, len(outer))
		for k := range outer {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		entryRaw = outer[keys[0]]
	}
	var entry struct {
		Settings map[string]any `json:"settings"`
	}
	dec = json.NewDecoder(strings.NewReader(string(entryRaw)))
	dec.UseNumber()
	if err := dec.Decode(&entry); err != nil {
		return nil, fmt.Errorf("解析索引设置失败：%w", err)
	}

	fields := map[string]string{}
	for k, v := range entry.Settings {
		flattenSettingValue(k, v, fields)
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	list := make([]IndexSetting, 0, len(keys))
	for _, k := range keys {
		list = append(list, IndexSetting{Key: k, Value: fields[k]})
	}

	detail := &IndexDetail{
		Name:             name,
		Fields:           fields,
		List:             list,
		UUID:             pickSetting(fields, "index.uuid", "uuid"),
		ProvidedName:     pickSetting(fields, "index.provided_name", "provided_name"),
		CreationDate:     pickSetting(fields, "index.creation_date", "creation_date"),
		VersionCreated:   pickSetting(fields, "index.version.created", "version.created"),
		RefreshInterval:  pickSetting(fields, "index.refresh_interval", "refresh_interval"),
		NumberOfShards:   pickSetting(fields, "index.number_of_shards", "number_of_shards"),
		NumberOfReplicas: pickSetting(fields, "index.number_of_replicas", "number_of_replicas"),
		StoreType:        pickSetting(fields, "index.store.type", "store.type"),
		Codec:            pickSetting(fields, "index.codec", "codec"),
	}
	if pretty, ok := PrettyJSON(raw); ok {
		detail.RawSettings = pretty
	} else {
		detail.RawSettings = trimmed
	}
	return detail, nil
}

func flattenSettingValue(prefix string, v any, out map[string]string) {
	switch t := v.(type) {
	case nil:
		return
	case map[string]any:
		if len(t) == 0 {
			if prefix != "" {
				out[prefix] = "{}"
			}
			return
		}
		for k, child := range t {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			flattenSettingValue(key, child, out)
		}
	case []any:
		if b, err := json.Marshal(t); err == nil {
			out[prefix] = string(b)
		}
	default:
		out[prefix] = fmt.Sprint(t)
	}
}

func pickSetting(settings map[string]string, keys ...string) string {
	for _, k := range keys {
		if v, ok := settings[k]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
