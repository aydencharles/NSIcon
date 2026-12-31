// Package i18n renders messages for the CLI and desktop app. A Locale is a
// per-request value. Translations are embedded and read-only after startup.
package i18n

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"nsicon/internal/problem"
)

type Locale string

const (
	English Locale = "en"
	Chinese Locale = "zh-CN"
)

//go:embed en.json
var en []byte

//go:embed zh-CN.json
var zh []byte

var catalogs = map[Locale]map[string]string{
	English: decode(en),
	Chinese: decode(zh),
}

func decode(data []byte) map[string]string {
	var messages map[string]string
	if err := json.Unmarshal(data, &messages); err != nil {
		panic(err)
	}
	return messages
}

// Parse accepts BCP 47 and common POSIX spellings. The two catalogs provide
// one translation per language, regardless of the selected eShop region.
func Parse(tag string) (Locale, bool) {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if i := strings.IndexAny(tag, ".@"); i >= 0 {
		tag = tag[:i]
	}
	tag = strings.ReplaceAll(tag, "_", "-")
	base, _, _ := strings.Cut(tag, "-")
	switch base {
	case "zh":
		return Chinese, true
	case "en":
		return English, true
	default:
		return English, false
	}
}

func Match(tag string) Locale {
	l, _ := Parse(tag)
	return l
}

func Environment() Locale {
	for _, name := range []string{"NSICON_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if tag := strings.TrimSpace(os.Getenv(name)); tag != "" {
			return Match(tag)
		}
	}
	return English
}

func (l Locale) lookup(key string) string {
	if s := catalogs[l][key]; s != "" {
		return s
	}
	return catalogs[English][key]
}

func (l Locale) T(key string, args ...any) string {
	message := l.lookup(key)
	if message == "" {
		return key
	}
	if len(args) == 0 {
		return message
	}
	return fmt.Sprintf(message, args...)
}

// Error renders nested domain errors without losing the original diagnostic
// from a filesystem, codec or network operation.
func (l Locale) Error(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(*problem.Error); ok {
		args := e.Args
		if e.Cause != nil {
			args = append(slices.Clone(args), l.Error(e.Cause))
		}
		key := "error." + string(e.Code)
		if l.lookup(key) != "" {
			return l.T(key, args...)
		}
	}
	switch err {
	case context.Canceled:
		return l.T("app.cancelled")
	case context.DeadlineExceeded:
		return l.T("app.timeout")
	}
	return err.Error()
}

func (l Locale) Region(code string) string {
	if name := l.lookup("region." + code); name != "" {
		return name
	}
	return code
}

func (l Locale) Number(n int) string {
	text := strconv.Itoa(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

func (l Locale) Icons(total int) string {
	if total == 1 {
		return l.T("gui.icon", l.Number(total))
	}
	return l.T("gui.icons", l.Number(total))
}
