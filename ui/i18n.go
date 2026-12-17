package uiapp

import "mygo-esduo/i18n"

// tr translates a UI string using the active language.
func tr(s string) string { return i18n.T(s) }

// trf translates a format string before formatting.
func trf(format string, args ...any) string { return i18n.Tf(format, args...) }
