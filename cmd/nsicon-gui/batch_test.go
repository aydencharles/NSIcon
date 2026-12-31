package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func TestBatchSelection(t *testing.T) {
	tt := settingsView(t, desktopOptions{})
	click := func(label string) { t.Helper(); clickGuide(t, tt, label) }
	click("Select")
	click("Select Game 00 (HK.zh)")
	click("Page 2")
	click("Select page")
	if !tt.HasExactText("3 selected") || !tt.Checked("Select Game 11 (HK.zh)") {
		t.Fatal(tt.Texts())
	}
	click("Select page")
	click("Page 1")
	if !tt.HasExactText("1 selected") || !tt.Checked("Select Game 00 (HK.zh)") {
		t.Fatal("deselecting a page removed unrelated picks", tt.Texts())
	}
	click("Search")
	tt.Type("Game 02")
	click("Select page")
	tt.SetLocale(simplified)
	tt.Advance(time.Second)
	if !tt.HasText("已选 2 个") || !tt.Checked("全选本页") || !tt.Checked("选择 Game 02（HK.zh）") {
		t.Fatal("selection changed with language or filter", tt.Texts())
	}
	click("清空选择")
	if tt.Checked("全选本页") || !tt.HasText("已选 0 个") {
		t.Fatal(tt.Texts())
	}
	click("全选本页")
	click("取消")
	click("多选")
	if !tt.HasText("已选 0 个") || tt.Checked("全选本页") {
		t.Fatal("cancel did not discard picks")
	}
	click("全选本页")
	click("下载中心")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.HasText("已选 1 个") {
		t.Fatal("closing the download center lost picks", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.HasExactText("多选") || tt.HasText("全选本页") {
		t.Fatal("Escape did not leave selection mode", tt.Texts())
	}
}

func TestBatchDownload(t *testing.T) {
	responses := controlledDownloads(t)
	lib := library.New(t.TempDir())
	db := &catalog.Catalog{Regions: []string{"HK.zh", "US.en"}}
	for i := range 11 {
		db.Entries = append(db.Entries, catalog.Entry{Region: "HK.zh", ID: fmt.Sprintf("0100%09X000", i), Name: fmt.Sprintf("Game %02d", i),
			IconURL: "https://img-eshop.cdn.nintendo.net/i/" + strings.Repeat("a", 64) + ".jpg"})
	}
	us := db.Entries[2]
	us.Region = "US.en"
	db.Entries = append(db.Entries, us)
	var data bytes.Buffer
	if err := jpeg.Encode(&data, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	original := lib.Path(db.Entries[0])
	if err := os.MkdirAll(filepath.Dir(original), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(original, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, e catalog.Entry, _ bool) { ui.Box().Label("art " + e.Name).Style(cover) }, desktopOptions{})
	}, 930, 710)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Advance(time.Second)
	click := func(label string) { t.Helper(); clickGuide(t, tt, label) }
	click("Download " + db.Entries[1].ID)
	click("Select")
	click("Select page")
	if !tt.HasText("8 selected") || tt.Checked("Select Game 00 (HK.zh)") || tt.Checked("Select Game 01 (HK.zh)") {
		t.Fatal("saved and pending icons must be skipped", tt.Texts())
	}
	click("Clear selection")
	click("Select Game 02 (HK.zh)")
	click("Page 2")
	click("Select page")
	click("US.en")
	click("Select page")
	if !tt.HasText("3 selected") {
		t.Fatal("lost regional variant or previous page", tt.Texts())
	}
	click("Download selected")
	if tt.HasText("Clear selection") || tt.HasText("Downloading") {
		t.Fatal("batch did not return to browsing", tt.Texts())
	}
	click("Download center")
	if !tt.HasText("Pending 4") {
		t.Fatal(tt.Texts())
	}
	responses <- data.Bytes()
	responses <- []byte("bad JPEG")
	responses <- data.Bytes()
	responses <- data.Bytes()
	awaitGuide(t, tt, "Completed 3")
	if !tt.HasText("Failed 1") {
		t.Fatal(tt.Texts())
	}
	for _, e := range []catalog.Entry{db.Entries[1], db.Entries[10], us} {
		if _, err := os.Stat(lib.Path(e)); err != nil {
			t.Fatal(err)
		}
	}
	if raw, err := os.ReadFile(original); err != nil || string(raw) != "original" {
		t.Fatal("overwrote existing icon")
	}
	click("Close download center")
	click("HK.zh")
	click("Select")
	click("Select Game 02 (HK.zh)")
	click("Download center")
	click("Try again")
	click("Close download center")
	if !tt.HasText("0 selected") {
		t.Fatal("retry left a queued item selected", tt.Texts())
	}
	responses <- data.Bytes()
	click("Cancel")
	awaitGuide(t, tt, "Saved "+us.ID)
}

func TestLargeBatch(t *testing.T) {
	controlledDownloads(t)
	lib := library.New(t.TempDir())
	db := &catalog.Catalog{Regions: []string{"US.en"}}
	for i := range 100 {
		db.Entries = append(db.Entries, catalog.Entry{Region: "US.en", ID: fmt.Sprintf("0100%09X000", i), Name: fmt.Sprintf("Game %02d", i),
			IconURL: "https://img-eshop.cdn.nintendo.net/i/" + strings.Repeat("b", 64) + ".jpg"})
	}
	draws := 0
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, _ catalog.Entry, _ bool) {
			draws++
			ui.Box().Style(cover)
		}, desktopOptions{prefs: preferences{PageSize: 50, ReduceMotion: true}})
	}, 930, 590)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Advance(time.Second)
	click := func(label string) { t.Helper(); clickGuide(t, tt, label) }
	click("Select")
	click("Select page")
	click("Page 2")
	click("Select page")
	if !tt.HasText("100 selected") {
		t.Fatal("missing multi-page selection")
	}
	draws = 0
	click("Download selected")
	if draws != 50 || !tt.HasExactText("99+") {
		t.Fatalf("expected only the gallery to be drawn with reduced motion, got %d covers", draws)
	}
	draws = 0
	click("Download center")
	if !tt.HasText("Pending 100") || draws == 0 || draws >= 100 {
		t.Fatalf("download center drew %d rows", draws)
	}
}
