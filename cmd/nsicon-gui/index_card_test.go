package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/i18n"
	"nsicon/internal/library"
)

func TestRelativeUpdate(t *testing.T) {
	for _, tc := range []struct {
		age    time.Duration
		en, zh string
	}{
		{-time.Minute, "Just updated", "刚刚更新"},
		{time.Minute, "1 min ago", "1 分钟前更新"},
		{59 * time.Minute, "59 min ago", "59 分钟前更新"},
		{time.Hour, "1 hr ago", "1 小时前更新"},
		{48 * time.Hour, "2 d ago", "2 天前更新"},
	} {
		if en, zh := relativeUpdate(i18n.English, tc.age), relativeUpdate(i18n.Chinese, tc.age); en != tc.en || zh != tc.zh {
			t.Errorf("%s: %q, %q", tc.age, en, zh)
		}
	}
}

func indexResponse(e catalog.Entry) []byte {
	return []byte(fmt.Sprintf(`{"1":{"id":%q,"name":%q,"iconUrl":%q}}`, e.ID, e.Name, e.IconURL))
}

func TestIndexCard(t *testing.T) {
	responses := controlledDownloads(t)
	lib := library.New(t.TempDir())
	now := time.Now()
	e := catalog.Entry{ID: "01007EF00011E000", Region: "HK.zh", Name: "Original", IconURL: "https://img-eshop.cdn.nintendo.net/i/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.jpg"}
	db := &catalog.Catalog{Updated: now.Add(-5 * time.Minute), Regions: []string{"HK.zh", "US.en"}, Entries: []catalog.Entry{e}}
	tt := ui.NewTesterWith(func() {
		view(lib, db, nil, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, desktopOptions{})
	}, 930, 590, ui.TesterOptions{Now: now})
	defer tt.Close()
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if !tt.HasText("5 min ago") {
		t.Fatal(tt.Texts())
	}
	tt.Advance(time.Minute)
	if !tt.HasText("6 min ago") {
		t.Fatal("relative time did not update")
	}
	clickGuide(t, tt, "Catalog synced")
	if !tt.HasText(db.Updated.Local().Format(i18n.English.T("gui.updated"))) || !tt.HasText("Total titles") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "Manage regions")
	if !tt.Checked("Hong Kong · Traditional Chinese") || !tt.Checked("United States · English") {
		t.Fatal(tt.Texts())
	}
	// Failure must preserve the modified region order, not just the previous catalog.
	clickGuide(t, tt, "Japan · Japanese")
	clickGuide(t, tt, "Start sync")
	clickGuide(t, tt, "Continue in background")
	awaitGuide(t, tt, "Hong Kong  ·  1 / 3")
	if tt.HasText("Syncing Hong Kong") || tt.HasExactText("Working") || !tt.HasExactText("1 icon") {
		t.Fatal("unexpected gallery footer during sync", tt.Texts())
	}
	responses <- indexResponse(e)
	awaitGuide(t, tt, "United States  ·  2 / 3")
	tt.SetLocale(simplified)
	tt.Advance(time.Second)
	if !tt.HasText("美国  ·  2 / 3") {
		t.Fatal(tt.Texts())
	}
	responses <- []byte("{}")
	awaitGuide(t, tt, "旧索引仍可用")
	if !tt.HasExactText("Original") {
		t.Fatal("failed sync replaced a usable catalog")
	}
	if !tt.HasText("美国同步失败") || !tt.HasExactText("重试") {
		t.Fatal("missing sync error dialog", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if !tt.HasText("Couldn’t sync United States") || !tt.HasExactText("Try again") {
		t.Fatal("sync error did not follow locale", tt.Texts())
	}
	tt.SetLocale(simplified)
	tt.Advance(time.Second)
	clickGuide(t, tt, "重试")
	awaitGuide(t, tt, "中国香港  ·  1 / 3")
	e.Name = "Updated"
	responses <- indexResponse(e)
	responses <- indexResponse(e)
	awaitGuide(t, tt, "日本  ·  3 / 3")
	responses <- indexResponse(e)
	awaitGuide(t, tt, "刚刚更新")
	if tt.HasText("索引同步完成") || tt.HasText("美国同步失败") || tt.HasExactText("重试") {
		t.Fatal("unexpected message after successful sync", tt.Texts())
	}
	clickGuide(t, tt, "索引已同步")
	if !tt.HasExactText("1") || !tt.HasExactText("3") || !tt.HasText("日本 · 日语") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "重新同步")
	awaitGuide(t, tt, "中国香港  ·  1 / 3")
	responses <- []byte("{}")
	awaitGuide(t, tt, "旧索引仍可用")
	clickGuide(t, tt, "取消")
	if tt.HasText("中国香港同步失败") || tt.HasExactText("重试") || !tt.HasText("旧索引仍可用") {
		t.Fatal("dismissing the dialog should leave only the sidebar warning", tt.Texts())
	}
	saved, err := lib.Load()
	if err != nil || len(saved.Entries) != 3 || saved.Entries[0].Name != "Updated" {
		t.Fatal("last good catalog not retained", err)
	}
}

func TestIndexFirstSync(t *testing.T) {
	responses := controlledDownloads(t)
	tt := emptyView(library.New(t.TempDir()))
	defer tt.Close()
	tt.SetLocale("en")
	tt.Advance(time.Second)
	clickGuide(t, tt, "Not now")
	clickGuide(t, tt, "Not synced")
	if !tt.HasText("Start sync") {
		t.Fatal("missing region picker")
	}
	clickGuide(t, tt, "Start sync")
	clickGuide(t, tt, "Continue in background")
	if tt.HasText("Syncing United States") || tt.HasExactText("Working") {
		t.Fatal("background progress leaked into empty gallery", tt.Texts())
	}
	responses <- []byte("{}")
	awaitGuide(t, tt, "Click to retry")
	clickGuide(t, tt, "Cancel")
	clickGuide(t, tt, "Sync failed")
	awaitGuide(t, tt, "United States  ·  1 / 1")
	responses <- []byte("{}")
	awaitGuide(t, tt, "Try again")
	if tt.HasText("Using old catalog") {
		t.Fatal("no previous catalog exists")
	}
}

func TestIndexTileMotion(t *testing.T) {
	phase := ui.NewSignal(indexUpdating)
	tt := ui.NewTester(func() { ui.Dynamic(func() { indexStatusTile(phase.Get()) }) }, 34, 34)
	defer tt.Close()
	frame := func(d time.Duration) []byte { tt.Advance(d); return tt.Image().Pix }
	if bytes.Equal(frame(time.Second), frame(140*time.Millisecond)) {
		t.Fatal("sync glyph did not turn")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if !bytes.Equal(frame(time.Second), frame(140*time.Millisecond)) {
		t.Fatal("sync glyph ignored reduced motion")
	}
	tt.SetPreferences(ui.Preferences{})
	phase.Set(indexReady)
	tt.Frame()
	if bytes.Equal(frame(40*time.Millisecond), frame(time.Second)) {
		t.Fatal("ready tile skipped spring transition")
	}
}

// Render the real sidebar against a temporary catalog. Each title request
// waits for a test response, so the demo never changes the user's data.
func TestIndexMotionPreview(t *testing.T) {
	dir := os.Getenv("NSICON_INDEX_PREVIEW")
	if dir == "" {
		t.Skip("set NSICON_INDEX_PREVIEW to record the sync card")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	source := library.New("../../data")
	db, err := source.Load()
	if err != nil {
		t.Fatal(err)
	}
	db.Entries = scanSaved(source, db).entries
	if len(db.Regions) < 2 || len(db.Entries) == 0 {
		t.Fatal("preview needs saved icons and at least two regions")
	}
	db.Regions = db.Regions[:min(3, len(db.Regions))]
	art := map[string]catalog.Entry{}
	for _, e := range db.Entries {
		art[e.ID] = e
	}
	lib := library.New(t.TempDir())
	responses := controlledDownloads(t)
	const w, h = 930, 700
	tt := ui.NewTesterWith(func() {
		view(lib, db, nil, func(_ *library.Library, e catalog.Entry, _ bool) { preview(source, art[e.ID], true) }, desktopOptions{})
	}, w, h, ui.TesterOptions{Now: time.Now()})
	defer tt.Close()
	lang := i18n.Chinese
	if tag := os.Getenv("NSICON_PREVIEW_LANG"); tag != "" {
		lang = i18n.Match(tag)
	}
	tt.SetLocale(platformTag(lang))
	for range 15 {
		tt.Frame()
		time.Sleep(8 * time.Millisecond)
	}
	tt.Advance(time.Second)
	// Use the same local cover set in all regions, as a new catalog deduplicates by Title ID.
	body := []byte("{")
	for i, e := range db.Entries {
		if i != 0 {
			body = append(body, ',')
		}
		body = append(body, fmt.Sprintf(`"%d":{"id":%q,"name":%q,"iconUrl":%q}`, i, e.ID, e.Name, e.IconURL)...)
	}
	body = append(body, '}')
	encodePreview(t, tt, filepath.Join(dir, "index.mp4"), w, h, 410, func(i int) error {
		tt.Frame()
		switch i {
		case 10, 334:
			return tt.Click(lang.T("gui.synced"))
		case 70:
			return tt.Click(lang.T("index.again"))
		case 112:
			responses <- body
		case 155:
			responses <- []byte("{}")
		case 205:
			return tt.Click(lang.T("stores.retry"))
		case 248:
			responses <- body
		case 277:
			for range len(db.Regions) - 2 {
				responses <- body
			}
		case 305:
			responses <- body
		case 138, 185, 328:
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("window-%d.png", i)))
			if err != nil {
				return err
			}
			defer f.Close()
			if err := png.Encode(f, tt.Image()); err != nil {
				return err
			}
			f, err = os.Create(filepath.Join(dir, fmt.Sprintf("state-%d.png", i)))
			if err != nil {
				return err
			}
			defer f.Close()
			return png.Encode(f, tt.Image().SubImage(image.Rect(0, h-200, 212, h)))
		}
		return nil
	})
}
