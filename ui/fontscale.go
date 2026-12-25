// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"math"
	"sync/atomic"
)

// fontScaleBits holds the active interface text multiplier as float32 bits.
// Zero means the design size (1). Every explicit font size goes through fs so
// the 字体大小 setting scales all text without changing the layout engine's
// positions.
var fontScaleBits atomic.Uint32

// curFontScale returns the active text multiplier.
func curFontScale() float32 {
	bits := fontScaleBits.Load()
	if bits == 0 {
		return 1
	}
	return math.Float32frombits(bits)
}

// fs scales a design font size by the active text multiplier.
func fs(base float32) float32 {
	if scale := curFontScale(); scale != 1 {
		return base * scale
	}
	return base
}

// setFontScale applies the text multiplier and recomputes the shared style
// bundles. It is safe to call before the view is built; unchanged values are
// a no-op so Root can call it on every frame.
func setFontScale(v float64) {
	if v < 0.8 {
		v = 0.8
	}
	if v > 1.4 {
		v = 1.4
	}
	bits := math.Float32bits(float32(v))
	if fontScaleBits.Load() == bits {
		return
	}
	fontScaleBits.Store(bits)
	rebuildStyles()
}
