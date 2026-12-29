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

// FetchIndexDetail loads GET {index}/_settings for the index detail dialog.
// onDone runs on the UI goroutine.
func (s *AppState) FetchIndexDetail(c *ui.Context, profileID, index string, onDone func(*es.IndexDetail, error)) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		if onDone != nil {
			onDone(nil, errors.New(tr("连接未就绪")))
		}
		return
	}
	s.Debugf("indices", tr("获取索引详情 %s"), index)
	RunAsync(c, 20*time.Second, func(ctx context.Context) (*es.IndexDetail, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.FetchIndexDetail(ctx, client, index)
	}, func(detail *es.IndexDetail, err error) {
		if onDone == nil {
			return
		}
		if err != nil {
			msg := es.FriendlyError(err)
			s.Debugf("indices", tr("获取索引详情失败 %s：%s"), index, msg)
			onDone(nil, errors.New(msg))
			return
		}
		onDone(detail, nil)
	})
}
