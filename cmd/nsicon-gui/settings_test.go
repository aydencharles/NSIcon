package main

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func settingsView(t *testing.T, options desktopOptions) *ui.Tester {
	t.Helper()
	lib := library.New(t.TempDir())
	db := &catalog.Catalog{Regions: []string{"HK.zh"}}
	for n := range 12 {
		db.Entries = append(db.Entries, catalog.Entry{ID: fmt.Sprintf("0100%09X000", n), Region: "HK.zh", Name: fmt.Sprintf("Game %02d", n)})
	}
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, options)
	}, 930, 590)
	tt.SetLocale("en")
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	return tt
}

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "NSIcon", "preferences.json")
	var theme mygo.ThemeSource
	tt := settingsView(t, desktopOptions{
		prefs:    loadPreferences(path),
		save:     func(p preferences) error { return savePreferences(path, p) },
		setTheme: func(source mygo.ThemeSource) { theme = source },
	})
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Advance(time.Second)
	if !tt.Checked("System") {
		t.Fatal("missing default appearance", tt.Texts())
	}
	clickGuide(t, tt, "Dark")
	clickGuide(t, tt, "Reduce motion")
	motion, _ := tt.AccessByRole(ui.RoleSwitch, "Reduce motion")
	if theme != mygo.ThemeDark || !tt.Checked("Dark") || !motion.Checked {
		t.Fatal("general settings not applied", theme, tt.Checked("Dark"), motion.Checked, loadPreferences(path))
	}
	clickGuide(t, tt, "Icon library")
	clickGuide(t, tt, "Icons per page")
	clickGuide(t, tt, "20 icons")
	clickGuide(t, tt, "Close settings")
	if !tt.HasText("Game 11") {
		t.Fatal("page size not applied")
	}
	want := preferences{Theme: mygo.ThemeDark, PageSize: 20, ReduceMotion: true}
	if got := loadPreferences(path); got != want {
		t.Fatalf("read back %+v, want %+v", got, want)
	}
	restarted := settingsView(t, desktopOptions{prefs: loadPreferences(path)})
	clickGuide(t, restarted, "Settings")
	motion, _ = restarted.AccessByRole(ui.RoleSwitch, "Reduce motion")
	if !motion.Checked || !restarted.Checked("Dark") {
		t.Fatal("preferences not restored")
	}
	clickGuide(t, restarted, "Icon library")
	clickGuide(t, restarted, "Manage regions")
	if !restarted.HasText("Start sync") || restarted.HasText("Icons per page") {
		t.Fatal("failed to open region picker")
	}
	clickGuide(t, restarted, "Cancel")
	clickGuide(t, restarted, "Settings")
	clickGuide(t, restarted, "About")
	clickGuide(t, restarted, "View guide")
	if !restarted.HasText("Welcome to NSIcon") {
		t.Fatal("failed to open guide")
	}
}

func TestSettingsFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	for _, data := range []string{"broken", `{"theme":"invalid","pageSize":-1}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if got := loadPreferences(path); got.PageSize != pageSize || got.Theme != mygo.ThemeSystem {
			t.Fatal(got)
		}
	}
	tt := settingsView(t, desktopOptions{save: func(preferences) error { return errors.New("disk full") }})
	clickGuide(t, tt, "Settings")
	clickGuide(t, tt, "Light")
	if !tt.Checked("Light") || !tt.HasText("Changes apply for now. Couldn’t save preferences.") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("Close settings"); ok {
		t.Fatal("settings still interactive")
	}
}

func TestSettingsPreview(t *testing.T) {
	dir := os.Getenv("NSICON_SETTINGS_PREVIEW")
	if dir == "" {
		t.Skip("set NSICON_SETTINGS_PREVIEW to render the settings dialog")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	tt := settingsView(t, desktopOptions{language: simplified})
	capture := func(name string) {
		t.Helper()
		tt.Advance(time.Second)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	tt.SetLocale(simplified)
	clickGuide(t, tt, "设置")
	capture("settings")
	clickGuide(t, tt, "图标库")
	capture("library-settings")
	tt.SetLocale("en")
	clickGuide(t, tt, "About")
	capture("about-en")
	clickGuide(t, tt, "General")
	clickGuide(t, tt, "Dark")
	tt.SetDark(true)
	capture("settings-en-dark")
}
