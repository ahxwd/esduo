// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// Highlight safety caps, guarding against pathological inputs: a multi-
// megabyte response body or a keyword matching tens of thousands of times
// would build huge span lists and stall the UI. Beyond the caps the text
// renders plain, exactly as it did before the highlight feature.
const (
	highlightMaxTextLen = 512 << 10 // skip highlighting above 512 KiB of text
	highlightMaxMatches = 4000      // and above 4000 matches in one text
)

// highlightMarkStyle is the look of a matched keyword run: a warning-toned
// background that hugs the glyphs, like a text marker.
var highlightMarkStyle = s.Of(s.Background(s.Palette.Warning))

// foldLower returns the lowercased form of v plus whether the lowercasing
// kept the byte length; when it did not (rare multi-byte special cases) the
// caller falls back to case-sensitive matching to stay rune-safe.
func foldLower(v string) (string, bool) {
	lower := strings.ToLower(v)
	return lower, len(lower) == len(v)
}

// highlightSpans splits text into runs, marking case-insensitive matches of
// keyword with a highlight background. Without a keyword, or beyond the
// safety caps, it returns a single plain run.
func highlightSpans(text, keyword string) []ui.Span {
	if text == "" {
		return []ui.Span{{Text: ""}}
	}
	kw := ""
	if lower, ok := foldLower(keyword); ok && strings.TrimSpace(lower) != "" {
		kw = lower
	} else if strings.TrimSpace(keyword) == "" {
		return []ui.Span{{Text: text}}
	}
	if len(text) > highlightMaxTextLen {
		return []ui.Span{{Text: text}}
	}
	lower, runeSafe := foldLower(text)
	if !runeSafe {
		lower = text
	}
	var out []ui.Span
	start := 0
	for matches := 0; ; matches++ {
		i := strings.Index(lower[start:], kw)
		if i < 0 || matches >= highlightMaxMatches {
			break
		}
		i += start
		if i > start {
			out = append(out, ui.Span{Text: text[start:i]})
		}
		out = append(out, ui.Span{Text: text[i : i+len(kw)], Style: highlightMarkStyle})
		start = i + len(kw)
	}
	if start < len(text) {
		out = append(out, ui.Span{Text: text[start:]})
	}
	if len(out) == 0 {
		out = append(out, ui.Span{Text: text})
	}
	return out
}

// keywordCount counts case-insensitive occurrences of keyword in text,
// respecting the same safety caps as highlightSpans.
func keywordCount(text, keyword string) int {
	kw := ""
	if lower, ok := foldLower(keyword); ok && strings.TrimSpace(lower) != "" {
		kw = lower
	} else if strings.TrimSpace(keyword) == "" {
		return 0
	}
	if len(text) > highlightMaxTextLen {
		return 0
	}
	lower, runeSafe := foldLower(text)
	if !runeSafe {
		lower = text
	}
	n := 0
	for start := 0; n < highlightMaxMatches; {
		i := strings.Index(lower[start:], kw)
		if i < 0 {
			break
		}
		n++
		start += i + len(kw)
	}
	return n
}

// containsKeyword reports whether v contains keyword case-insensitively.
func containsKeyword(v, keyword string) bool {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return true
	}
	lower, runeSafe := foldLower(v)
	if !runeSafe {
		lower = v
	}
	kwl, _ := foldLower(kw)
	return strings.Contains(lower, kwl)
}

// hitMatches reports whether a hit matches the keyword in its index, id or
// _source; an empty keyword matches everything.
func hitMatches(h es.Hit, keyword string) bool {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return true
	}
	return containsKeyword(h.Index, kw) ||
		containsKeyword(h.ID, kw) ||
		containsKeyword(h.SourceText(), kw)
}

// cellText renders one table cell with keyword highlighting: matches get the
// marker background through a RichText of spans; without a keyword (or when
// the value does not match) it renders a plain text. Both keep the tooltip.
func cellText(val string, filter *ui.Signal[string], attrs ...s.Attr) {
	kw := ""
	if filter != nil {
		// The table cells are rebuilt whenever the filtered row memo updates,
		// so reading the current keyword once here is intentional.
		kw = strings.TrimSpace(filter.Peek())
	}
	if kw == "" || !containsKeyword(val, kw) {
		ui.Text(val).Style(attrs...).Tooltip(val)
		return
	}
	ui.RichText(func() {
		ui.Spans(highlightSpans(val, kw))
	}).Style(attrs...).Tooltip(val)
}

// renderHighlightedText renders a large text block (response bodies, raw
// JSON) with keyword highlighting; without a keyword, or beyond the caps,
// it renders plain. The result stays selectable for copying.
func renderHighlightedText(text string, filter *ui.Signal[string]) {
	ui.Dynamic(func() {
		kw := ""
		if filter != nil {
			kw = strings.TrimSpace(filter.Get())
		}
		if kw == "" || len(text) > highlightMaxTextLen {
			ui.Text(text).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true))
			return
		}
		ui.RichText(func() {
			ui.Spans(highlightSpans(text, kw))
		}).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true))
	})
}
