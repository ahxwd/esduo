// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package i18n

import (
	"regexp"
	"testing"
)

func TestNormalizeAndSet(t *testing.T) {
	cases := map[string]string{
		"": LanguageChinese, "zh-CN": LanguageChinese, "zh": LanguageChinese,
		"en": LanguageEnglish, "en-US": LanguageEnglish, " English ": LanguageEnglish, "fr-FR": LanguageChinese,
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
	Set(LanguageEnglish)
	t.Cleanup(func() { Set(LanguageChinese) })
	if got := T("新建连接"); got != "New Connection" {
		t.Errorf("T(新建连接) = %q", got)
	}
	Set(LanguageChinese)
	if got := T("未收录的字符串"); got != "未收录的字符串" {
		t.Errorf("missing key = %q", got)
	}
}

func TestCatalogVerbsMatchSource(t *testing.T) {
	verb := regexp.MustCompile(`%[-+#0-9.]*[a-zA-Z%]`)
	for zh, en := range Catalog {
		if en == "" {
			t.Errorf("empty translation for %q", zh)
			continue
		}
		want := verb.FindAllString(zh, -1)
		got := verb.FindAllString(en, -1)
		if len(want) != len(got) {
			t.Errorf("format verbs differ for %q -> %q: %v vs %v", zh, en, want, got)
		}
	}
}
