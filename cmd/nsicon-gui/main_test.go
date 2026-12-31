package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func TestLibraryView(t *testing.T) {
	c := &catalog.Catalog{Regions: []string{"HK.zh"}}
	for i := 0; i < 11; i++ {
		c.Entries = append(c.Entries, catalog.Entry{ID: fmt.Sprintf("0100%09X000", i), Name: fmt.Sprintf("Game %02d", i), Region: "HK.zh"})
	}
	lib := library.New(t.TempDir())
	tt := ui.NewTester(func() {
		view(lib, c, nil, func(_ *library.Library, _ catalog.Entry, _ bool) {
			ui.Box().Style(cover, s.Background(s.Palette.Surface))
		}, languageChoice{})
	}, 1050, 760)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v %q", label, err, tt.Texts())
		}
	}
	check := func(label string) {
		t.Helper()
		if !tt.HasText(label) {
			t.Fatalf("missing %s: %q", label, tt.Texts())
		}
	}
	check("共 11 个图标")
	header, _ := tt.Find("搜索")
	click("已下载")
	check("尚未下载图标")
	if box, ok := tt.Find("搜索"); !ok || box.Y != header.Y {
		t.Fatalf("search moved on empty page: %v -> %v", header, box)
	}
	click("全部图标")
	click("第 2 页")
	check("Game 10")
	if box, ok := tt.Find("搜索"); !ok || box.Y != header.Y {
		t.Fatalf("search moved on last page: %v -> %v", header, box)
	}
	click("上一页")
	click("下一页")
	check("Game 10")
	click("搜索")
	tt.Type("game 04")
	check("Game 04")
	check("共 1 个图标")
	click("同步索引")
	check("开始同步")
	click("取消")
	if tt.HasText("开始同步") {
		t.Fatal("dialog still open")
	}
}

func TestRegionAndSavedVariants(t *testing.T) {
	lib := library.New(t.TempDir())
	id := "01007EF00011E000"
	db := &catalog.Catalog{Regions: []string{"HK.zh", "US.en"}, Entries: []catalog.Entry{
		{ID: id, Region: "HK.zh", Name: "港版"},
		{ID: id, Region: "US.en", Name: "English"},
		{ID: "0100000000010000", Region: "US.en", Name: "Not downloaded"},
	}}
	for _, entry := range db.Entries[:2] {
		path := lib.Path(entry)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("stub"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, languageChoice{})
	}, 930, 590)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	check := func(label string, want bool) {
		t.Helper()
		if tt.HasText(label) != want {
			t.Fatalf("%q expected %v: %q", label, want, tt.Texts())
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	check("港版", true)
	check("English", false)
	click("US.en")
	check("English", true)
	check("港版", false)
	tt.SetDark(true)
	click("已下载")
	check("共 2 个图标", true)
	check("English", true)
	check("港版", true)
	check("Not downloaded", false)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("eng")
	check("共 1 个图标", true)
	check("港版", false)
	click("同步索引")
	click("美国 · 英语")
	click("中国香港 · 繁体中文")
	check("请至少选择一个地区。", true)
	click("搜索地区或语言")
	tt.Type("日本")
	check("日本", true)
	check("韩国", false)
	click("日本 · 日语")
	check("请至少选择一个地区。", false)
	check("开始同步", true)
	click("取消")
}

func TestPagination(t *testing.T) {
	tests := []struct {
		page, total int
		want        []int
	}{
		{1, 1, []int{1}},
		{2, 3, []int{1, 2, 3}},
		{1, 2201, []int{1, 2, 3, 0, 2201}},
		{27, 2201, []int{1, 0, 26, 27, 28, 0, 2201}},
		{2201, 2201, []int{1, 0, 2199, 2200, 2201}},
	}
	for _, tc := range tests {
		if got := pageNumbers(tc.page, tc.total); !slices.Equal(got, tc.want) {
			t.Errorf("page %d/%d: %v", tc.page, tc.total, got)
		}
	}
}

// A second process could save an icon after the GUI loaded. Reusing the
// valid file exercises the asynchronous save completion without a network.
func TestDownloadAction(t *testing.T) {
	lib := library.New(t.TempDir())
	e := catalog.Entry{ID: "01007EF00011E000", Region: "HK.zh", Name: "Game", IconURL: "https://img-eshop.cdn.nintendo.net/i/" + strings.Repeat("a", 64) + ".jpg"}
	db := &catalog.Catalog{Regions: []string{e.Region}, Entries: []catalog.Entry{e}}
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, languageChoice{})
	}, 1200, 800)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	path := lib.Path(e)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("下载 " + e.ID); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
		tt.Frame()
		if _, ok := tt.Find("已保存 " + e.ID); ok {
			if err := tt.Click("已下载"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText(e.Name) {
				t.Fatal(tt.Texts())
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("missing completion: %q", tt.Texts())
}
