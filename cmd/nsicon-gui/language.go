package main

import (
	_ "github.com/egoist/mygo/locales/zh-Hans" // Native menus and controls.
	"github.com/egoist/mygo/ui"

	"nsicon/internal/i18n"
	"nsicon/internal/problem"
)

// Read the window locale inside bindings. MyGo can then update labels in
// place without remounting the view and losing focus, page or active work.
func tr(key string, args ...any) func() string {
	window := ui.Current()
	return func() string { return locale(window).T(key, args...) }
}

func locale(window *ui.Context) i18n.Locale { return i18n.Match(window.Locale()) }

func scopeName(window *ui.Context, key string) string {
	l := locale(window)
	switch key {
	case allIcons:
		return l.T("gui.all")
	case downloaded:
		return l.T("gui.downloaded")
	default:
		return localStore(l, key).place
	}
}

func (d *desktop) showError(key string, err error) {
	l := locale(d.window)
	d.window.AddToast(ui.Toast{Title: l.T(key, l.Error(err)), Type: "error"})
}

func (d *desktop) syncProgress() string {
	a := d.attempt.Get()
	if a == nil || a.err != nil {
		return ""
	}
	l := locale(d.window)
	return l.T("gui.syncing", localStore(l, a.regions[a.current]).String())
}

func syncFailure(l i18n.Locale, err error) string {
	if failure, ok := err.(*problem.Error); ok && failure.Code == problem.RegionSync && len(failure.Args) > 0 {
		if code, ok := failure.Args[0].(string); ok {
			return l.T("stores.failed", localStore(l, code).place)
		}
	}
	return l.T("stores.saveFailed")
}

// MyGo names Simplified Chinese by script. Keep platform-specific tags
// out of the shared catalogs and keep the system preference distinct.
const simplified = "zh-Hans"

func platformTag(l i18n.Locale) string {
	if l == i18n.Chinese {
		return simplified
	}
	return "en"
}

func (d *desktop) languagePicker() {
	tag := d.options.language
	if tag != "" {
		tag = platformTag(i18n.Match(tag))
	}
	selected := ui.NewSignal(tag)
	name := func(tag string) string {
		switch tag {
		case "en":
			return locale(d.window).T("gui.english")
		case simplified:
			return locale(d.window).T("gui.chinese")
		default:
			return locale(d.window).T("gui.system")
		}
	}

	ui.SelectNamed(selected, []string{"", "en", simplified}, name).
		Label(tr("gui.language")).Style(settingSelect).
		OnChange(func() {
			d.options.language = selected.Peek()
			if d.options.setLanguage != nil {
				d.options.setLanguage(selected.Peek())
			}
		})
}
