package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
	"nsicon/internal/problem"
)

func TestLiveLanguage(t *testing.T) {
	lib := library.New(t.TempDir())
	db := &catalog.Catalog{Regions: []string{"HK.zh", "US.en"}}
	for i := 0; i < 12; i++ {
		db.Entries = append(db.Entries, catalog.Entry{ID: fmt.Sprintf("0100%09X000", i), Name: fmt.Sprintf("Game %02d", i), Region: "US.en"})
	}
	db.Entries = append(db.Entries, catalog.Entry{ID: "01007EF00011E000", Region: "US.en", Name: "Other"})
	choice := "en"
	builds := 0
	tt := ui.NewTester(func() {
		builds++
		status := &notice{key: "gui.syncFailed", value: problem.RegionSync.Wrap(problem.NoEntries.New(), "US.en")}
		view(lib, db, status, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, desktopOptions{language: choice, setLanguage: func(tag string) { choice = tag }})
	}, 930, 590)
	defer tt.Close()
	tt.SetLocale("en")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v, %q", label, err, tt.Texts())
		}
	}
	contains := func(text string) {
		t.Helper()
		if !strings.Contains(strings.Join(tt.Texts(), "|"), text) {
			t.Fatalf("missing %q in %q", text, tt.Texts())
		}
	}
	click("US.en")
	click("Search")
	tt.Type("game")
	click("Page 2")
	contains("Game 11")
	contains("12 icons")
	click("Settings")
	click("Language")
	click("简体中文")
	if choice != simplified {
		t.Fatalf("selected %q", choice)
	}
	tt.SetLocale(choice)
	tt.Advance(time.Second)
	click("关闭设置")
	contains("共 12 个图标")
	contains("Game 11")
	contains("美国同步失败")
	if tt.HasText("Other") || tt.HasText("All icons") || builds != 1 {
		t.Fatalf("view lost state %d: %q", builds, tt.Texts())
	}
	click("同步索引")
	click("美国 · 英语")
	contains("已选 1")
	tt.SetLocale("en")
	contains("Selected (1)")
	if tt.Checked("United States · English") || !tt.Checked("Hong Kong · Traditional Chinese") {
		t.Fatal("selection changed with language")
	}
	click("Cancel")
	click("Previous page")
	contains("Game 00")
	click("Downloaded")
	contains("No matching icons")
	click("Settings")
	click("Language")
	click("System default")
	if choice != "" {
		t.Fatalf("cannot return to system language: %q", choice)
	}
}
