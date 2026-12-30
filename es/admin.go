// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// validateIndexName checks elasticsearch index naming rules. Delete allows
// the colon that legacy ES 5 / 6 clusters still permit in existing names.
func validateIndexName(name string, allowColon bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("请填写索引名称")
	}
	if name != strings.ToLower(name) {
		return errors.New("索引名称必须为小写")
	}
	badChars := []string{"\\", "/", "*", "?", "\"", "<", ">", "|", " ", ",", "#"}
	if !allowColon {
		badChars = append(badChars, ":")
	}
	for _, bad := range badChars {
		if strings.Contains(name, bad) {
			return fmt.Errorf("索引名称不能包含字符 %q", bad)
		}
	}
	if strings.HasPrefix(name, "-") || strings.HasPrefix(name, "_") || strings.HasPrefix(name, "+") {
		return errors.New("索引名称不能以 -、_ 或 + 开头")
	}
	if name == "." || name == ".." {
		return errors.New("索引名称无效")
	}
	return nil
}

// ValidateIndexName checks the basic Elasticsearch index naming rules that
// can be verified without contacting the cluster.
func ValidateIndexName(name string) error { return validateIndexName(name, false) }

func indexURL(name string) string {
	return "/" + url.PathEscape(strings.TrimSpace(name))
}

// CreateIndex creates an index with the given shard and replica counts.
func CreateIndex(ctx context.Context, c *Client, name string, shards, replicas int) error {
	name = strings.TrimSpace(name)
	if err := ValidateIndexName(name); err != nil {
		return err
	}
	if shards < 1 {
		return errors.New("主分片数需为大于 0 的整数")
	}
	if replicas < 0 {
		return errors.New("副本数不能为负数")
	}
	body := map[string]any{
		"settings": map[string]any{
			"number_of_shards":   shards,
			"number_of_replicas": replicas,
		},
	}
	_, err := c.JSON(ctx, "PUT", indexURL(name), body, nil)
	return err
}

// DeleteIndex deletes an index and all of its documents.
func DeleteIndex(ctx context.Context, c *Client, name string) error {
	name = strings.TrimSpace(name)
	if err := validateIndexName(name, true); err != nil {
		return err
	}
	_, err := c.JSON(ctx, "DELETE", indexURL(name), nil, nil)
	return err
}

// RefreshIndex calls POST {index}/_refresh.
func RefreshIndex(ctx context.Context, c *Client, name string) error {
	_, err := c.JSON(ctx, "POST", indexURL(name)+"/_refresh", nil, nil)
	return err
}

// FlushIndex calls POST {index}/_flush.
func FlushIndex(ctx context.Context, c *Client, name string) error {
	_, err := c.JSON(ctx, "POST", indexURL(name)+"/_flush", nil, nil)
	return err
}

// ForceMergeOptions controls POST {index}/_forcemerge.
type ForceMergeOptions struct {
	MaxSegments       int
	OnlyExpungeDelete bool
	Flush             bool
}

// ForceMergeIndex calls POST {index}/_forcemerge (es-head's "Optimize").
func ForceMergeIndex(ctx context.Context, c *Client, name string, opt ForceMergeOptions) error {
	q := url.Values{}
	if opt.MaxSegments > 0 {
		q.Set("max_num_segments", strconv.Itoa(opt.MaxSegments))
	}
	if opt.OnlyExpungeDelete {
		q.Set("only_expunge_deletes", "true")
	}
	if opt.Flush {
		q.Set("flush", "true")
	}
	path := indexURL(name) + "/_forcemerge"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	_, err := c.JSON(ctx, "POST", path, nil, nil)
	return err
}

// OpenIndex calls POST {index}/_open.
func OpenIndex(ctx context.Context, c *Client, name string) error {
	_, err := c.JSON(ctx, "POST", indexURL(name)+"/_open", nil, nil)
	return err
}

// CloseIndex calls POST {index}/_close.
func CloseIndex(ctx context.Context, c *Client, name string) error {
	_, err := c.JSON(ctx, "POST", indexURL(name)+"/_close", nil, nil)
	return err
}

// AddAlias points an alias at an index via POST _aliases.
func AddAlias(ctx context.Context, c *Client, index, alias string) error {
	index, alias = strings.TrimSpace(index), strings.TrimSpace(alias)
	if index == "" || alias == "" {
		return errors.New("索引与别名都不能为空")
	}
	body := map[string]any{
		"actions": []any{map[string]any{"add": map[string]any{"index": index, "alias": alias}}},
	}
	_, err := c.JSON(ctx, "POST", "/_aliases", body, nil)
	return err
}

// RemoveAlias removes an alias from an index via POST _aliases.
func RemoveAlias(ctx context.Context, c *Client, index, alias string) error {
	index, alias = strings.TrimSpace(index), strings.TrimSpace(alias)
	if index == "" || alias == "" {
		return errors.New("索引与别名都不能为空")
	}
	body := map[string]any{
		"actions": []any{map[string]any{"remove": map[string]any{"index": index, "alias": alias}}},
	}
	_, err := c.JSON(ctx, "POST", "/_aliases", body, nil)
	return err
}

// AnalyzeToken is one token from POST {index}/_analyze.
type AnalyzeToken struct {
	Token       string `json:"token"`
	StartOffset int    `json:"start_offset"`
	EndOffset   int    `json:"end_offset"`
	Type        string `json:"type"`
	Position    int    `json:"position"`
}

// AnalyzeText calls POST {index}/_analyze and returns the produced tokens.
func AnalyzeText(ctx context.Context, c *Client, index, analyzer, text string) ([]AnalyzeToken, error) {
	index = strings.TrimSpace(index)
	if index == "" {
		return nil, errors.New("请选择要测试的索引")
	}
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("请填写要分词的文本")
	}
	body := map[string]any{"text": text}
	if a := strings.TrimSpace(analyzer); a != "" {
		body["analyzer"] = a
	}
	var out struct {
		Tokens []AnalyzeToken `json:"tokens"`
	}
	if _, err := c.JSON(ctx, "POST", indexURL(index)+"/_analyze", body, &out); err != nil {
		return nil, err
	}
	return out.Tokens, nil
}

// DeleteDocument deletes one document by index, optional type and id.
func DeleteDocument(ctx context.Context, c *Client, index, typ, id string) error {
	index, id = strings.TrimSpace(index), strings.TrimSpace(id)
	if index == "" || id == "" {
		return errors.New("索引与文档 _id 不能为空")
	}
	path := indexURL(index)
	if typ = strings.TrimSpace(typ); typ != "" {
		path += "/" + url.PathEscape(typ)
	}
	path += "/" + url.PathEscape(id)
	_, err := c.JSON(ctx, "DELETE", path, nil, nil)
	return err
}
