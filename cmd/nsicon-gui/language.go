package main

import (
	_ "github.com/egoist/mygo/locales/zh-Hans" // Native menus and controls.
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/i18n"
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
		return l.Region(key)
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
	if msg.value == nil {
		return l.T(msg.key)
	}
	if err, ok := msg.value.(error); ok {
		return l.T(msg.key, l.Error(err))
	}
	return l.T(msg.key, msg.value)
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
