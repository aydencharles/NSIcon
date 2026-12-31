package main

import (
	_ "github.com/egoist/mygo/locales/zh-Hans" // Native menus and controls.
	s "github.com/egoist/mygo/style"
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

// Store the event, not rendered text. A language change also translates
// the last status and nested errors without repeating the operation.
type notice struct {
	key   string
	value any
}

func (d *desktop) notify(key string, value any) {
	d.status.Set(&notice{key: key, value: value})
}

func (d *desktop) statusText() string {
	msg := d.status.Get()
	if msg == nil {
		return ""
	}
	l := locale(d.window)
	if code, ok := msg.value.(string); ok && msg.key == "gui.syncing" {
		return l.T(msg.key, localStore(l, code).String())
	}
	if msg.key == "gui.syncFailed" {
		if failure, ok := msg.value.(*problem.Error); ok && failure.Code == problem.RegionSync && len(failure.Args) > 0 {
			if code, ok := failure.Args[0].(string); ok {
				return l.T("stores.failed", localStore(l, code).place)
			}
		}
		return l.T("stores.saveFailed")
	}
	if msg.value == nil {
		return l.T(msg.key)
	}
	if err, ok := msg.value.(error); ok {
		return l.T(msg.key, l.Error(err))
	}
	return l.T(msg.key, msg.value)
}

func (d *desktop) statusDetail() string {
	if msg := d.status.Get(); msg != nil && msg.key == "gui.syncFailed" {
		if err, ok := msg.value.(error); ok {
			return locale(d.window).Error(err)
		}
	}
	return d.statusText()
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

type languageChoice struct {
	selected string
	change   func(string)
}

func (d *desktop) languagePicker() {
	tag := d.language.selected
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
	ui.Text(tr("gui.language")).Style(muted)
	ui.SelectNamed(selected, []string{"", "en", simplified}, name).
		Label(tr("gui.language")).Style(s.Width(s.Fill), s.Height(32), s.FontSize(13), s.Radius(controlRadius), s.MarginBottom(10)).
		OnChange(func() {
			if d.language.change != nil {
				d.language.change(selected.Peek())
			}
		})
}
