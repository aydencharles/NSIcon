package i18n

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"nsicon/internal/problem"
)

func TestCatalogs(t *testing.T) {
	verbs := regexp.MustCompile("%[a-zA-Z%]")
	for lang, catalog := range catalogs {
		if len(catalog) != len(catalogs[English]) {
			t.Errorf("%s key count differs from English", lang)
		}
		for key, source := range catalogs[English] {
			translated := catalog[key]
			if strings.TrimSpace(translated) == "" {
				t.Errorf("%s missing %s", lang, key)
			}
			if !slices.Equal(verbs.FindAllString(source, -1), verbs.FindAllString(translated, -1)) {
				t.Errorf("%s placeholders do not match for %s", lang, key)
			}
		}
	}
}

func TestLanguageSelection(t *testing.T) {
	for tag, want := range map[string]Locale{"en-GB": English, "EN_US.UTF-8": English, "zh": Chinese, "zh_CN.UTF-8": Chinese, "zh-Hans-CN": Chinese} {
		if got, ok := Parse(tag); !ok || got != want {
			t.Errorf("Parse(%q) = %s, %t", tag, got, ok)
		}
	}
	if _, ok := Parse("de"); ok || Match("de") != English {
		t.Fatal("unsupported locale did not fall back")
	}
	if Locale("de").T("gui.all") != "All icons" || Chinese.Region("FR.fr") != "FR.fr" {
		t.Fatal("missing fallback")
	}
	t.Setenv("NSICON_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "zh_CN.UTF-8")
	if Environment() != Chinese {
		t.Fatal("LANG ignored")
	}
	t.Setenv("LC_MESSAGES", "en_US")
	if Environment() != English {
		t.Fatal("LC_MESSAGES ignored")
	}
	t.Setenv("LC_ALL", "zh-Hans")
	if Environment() != Chinese {
		t.Fatal("LC_ALL ignored")
	}
	t.Setenv("NSICON_LANG", "en")
	if Environment() != English {
		t.Fatal("NSICON_LANG ignored")
	}
}

func TestRenderNestedError(t *testing.T) {
	err := problem.RegionSync.Wrap(problem.InvalidJPEG.Wrap(context.DeadlineExceeded), "US.en")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("lost underlying error")
	}
	for _, tc := range []struct {
		lang Locale
		want string
	}{
		{English, "US.en: Invalid JPEG: Operation timed out"},
		{Chinese, "US.en：无效 JPEG：操作超时"},
	} {
		t.Run(string(tc.lang), func(t *testing.T) {
			t.Parallel()
			if got := tc.lang.Error(err); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCounts(t *testing.T) {
	if English.Icons(1) != "1 icon" || English.Icons(0) != "0 icons" || Chinese.Icons(12345) != "共 12,345 个图标" {
		t.Fatal("incorrect singular, plural or grouping")
	}
}
