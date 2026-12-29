// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	processSampleInterval = 2 * time.Second
	processSampleTimeout  = 2 * time.Second
	// Throttling thresholds: write the status bar signals only when the CPU
	// changed noticeably, memory moved by at least 256 KiB, or 10 seconds
	// passed, so a steady idle process does not trigger reactive updates.
	processCPUEmitDelta   = 0.5
	processMemEmitDelta   = 256 << 10
	processEmitMaxPeriod  = 10 * time.Second
	memoryReleaseCooldown = 500 * time.Millisecond
)

// ProcessMonitorInit ensures the process monitor signals exist on a zero-value
// state.
func (s *AppState) ProcessMonitorInit() {
	if s == nil {
		return
	}
	if s.ProcessCPU == nil {
		s.ProcessCPU = ui.NewSignal(0.0)
	}
	if s.ProcessMem == nil {
		s.ProcessMem = ui.NewSignal(int64(0))
	}
	if s.MemoryReleaseBusy == nil {
		s.MemoryReleaseBusy = ui.NewSignal(false)
	}
	if s.MemoryReleaseNote == nil {
		s.MemoryReleaseNote = ui.NewSignal("")
	}
	if s.processSampler == nil {
		s.processSampler = NewProcessSampler()
	}
}

// StartProcessMonitor starts a low-frequency UI timer that samples the
// process CPU / memory in a goroutine (with a timeout) and posts the result
// back to the UI thread. Call it once from the root view.
func (s *AppState) StartProcessMonitor(c *ui.Context) {
	if s == nil || c == nil {
		return
	}
	s.ProcessMonitorInit()
	var tick func()
	tick = func() {
		c.After(processSampleInterval, func() {
			s.sampleProcessAsync(c)
			tick()
		})
	}
	c.After(300*time.Millisecond, func() {
		s.sampleProcessAsync(c)
		tick()
	})
}

func (s *AppState) sampleProcessAsync(c *ui.Context) {
	if s == nil || c == nil {
		return
	}
	sampler := s.processSampler
	if sampler == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), processSampleTimeout)
		defer cancel()
		res := make(chan ProcessStats, 1)
		go func() { res <- sampler.Sample(time.Now()) }()
		select {
		case stats := <-res:
			if !stats.OK {
				return
			}
			c.Post(func() { s.applyProcessStats(stats) })
		case <-ctx.Done():
		}
	}()
}

// applyProcessStats throttles the signal writes so the status bar refreshes
// without re-rendering the rest of the workspace.
func (s *AppState) applyProcessStats(stats ProcessStats) {
	if s == nil || s.ProcessCPU == nil || s.ProcessMem == nil {
		return
	}
	now := stats.SampledAt
	if now.IsZero() {
		now = time.Now()
	}
	if !s.procLastEmitAt.IsZero() &&
		math.Abs(stats.CPUPercent-s.procLastCPU) < processCPUEmitDelta &&
		absInt64(stats.MemoryBytes-s.procLastMem) < processMemEmitDelta &&
		now.Sub(s.procLastEmitAt) < processEmitMaxPeriod {
		return
	}
	s.ProcessCPU.Set(stats.CPUPercent)
	s.ProcessMem.Set(stats.MemoryBytes)
	s.procLastCPU = stats.CPUPercent
	s.procLastMem = stats.MemoryBytes
	s.procLastEmitAt = now
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func formatStateBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	val := float64(n)
	idx := -1
	for val >= unit && idx < len(units)-1 {
		val /= unit
		idx++
	}
	return fmt.Sprintf("%.1f %s", val, units[idx])
}

// ReleaseMemory is the one-click "release memory" action: it runs
// debug.FreeOSMemory asynchronously and reports the before / after process
// memory difference. Re-entry is prevented while a release is running and
// clicks within the cooldown window are ignored.
func (s *AppState) ReleaseMemory(c *ui.Context) {
	if s == nil || c == nil {
		return
	}
	s.ProcessMonitorInit()
	if s.MemoryReleaseBusy.Peek() {
		return
	}
	now := time.Now()
	if !s.memoryReleaseAt.IsZero() && now.Sub(s.memoryReleaseAt) < memoryReleaseCooldown {
		return
	}
	s.memoryReleaseAt = now
	s.MemoryReleaseBusy.Set(true)
	s.MemoryReleaseNote.Set(tr("正在释放内存…"))

	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		done := make(chan struct{})
		go func() {
			defer close(done)
			debug.FreeOSMemory()
		}()
		timedOut := false
		select {
		case <-done:
		case <-ctx.Done():
			timedOut = true
		}
		var after runtime.MemStats
		runtime.ReadMemStats(&after)
		freed := int64(before.Sys) - int64(after.Sys)
		if freed < 0 {
			freed = 0
		}
		note := fmt.Sprintf(tr("已释放 %s · 进程内存 %s → %s"),
			formatStateBytes(freed), formatStateBytes(int64(before.Sys)), formatStateBytes(int64(after.Sys)))
		if timedOut {
			note += tr(" · 内存回收仍在后台进行")
		}
		c.Post(func() {
			s.MemoryReleaseBusy.Set(false)
			s.MemoryReleaseNote.Set(note)
			if c != nil {
				c.AddToast(ui.Toast{Title: tr("已释放内存"), Description: note})
			}
		})
	}()
}
