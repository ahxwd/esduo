// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// ExplainShardAllocation asks the cluster to explain why a shard cannot be
// allocated (or, for a started shard, whether it can remain / move) via
// POST _cluster/allocation/explain. onDone runs on the UI goroutine.
func (s *AppState) ExplainShardAllocation(c *ui.Context, profileID string, ref es.ShardRef, onDone func(*es.AllocationExplanation, error)) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		if onDone != nil {
			onDone(nil, errors.New(tr("连接未就绪")))
		}
		return
	}
	s.Debugf("shards", tr("获取分片分配诊断 %s[%d]（primary=%v）"), ref.Index, ref.Shard, ref.Primary)
	RunAsync(c, 20*time.Second, func(ctx context.Context) (*es.AllocationExplanation, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.ExplainAllocation(ctx, client, ref)
	}, func(exp *es.AllocationExplanation, err error) {
		if onDone == nil {
			return
		}
		if err != nil {
			msg := es.FriendlyError(err)
			s.Debugf("shards", tr("分片分配诊断失败 %s[%d]：%s"), ref.Index, ref.Shard, msg)
			onDone(nil, errors.New(msg))
			return
		}
		onDone(exp, nil)
	})
}
