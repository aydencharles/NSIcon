package main

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *desktop) storePicker(selected *ui.Signal[[]string], failed *ui.Signal[bool], guided bool, submit, back func()) {
	title, hint, cancel := "gui.sync", "gui.replace", "gui.cancel"
	if guided {
		title, cancel = "welcome.choose", "welcome.back"
		if len(d.db.Peek().Entries) == 0 {
			hint = "stores.hint"
		}
	}
	query := ui.NewSignal("")
	onlySelected := ui.NewSignal(false)
	// Keep positions stable while a card is toggled.
	options := storeOptions(selected.Peek())
	ui.Column().Style(s.Gap(13)).Children(func() {
		ui.Row().Style(row).Children(func() {
			iconTile(globeIcon, 44)
			ui.Column().Style(stretch, s.Gap(3)).Children(func() {
				ui.Text(tr(title)).Style(heading, s.FontSize(24))
				ui.Text(tr(hint)).Style(s.TextColor(secondary), s.FontSize(14))
			})
		})
		ui.Row().Style(row).Children(func() {
			ui.Box().Style(stretch).Children(func() {
				ui.SearchField(query).Label(tr("stores.search")).Placeholder(tr("stores.search")).Style(inputStyle, s.Width(s.Fill))
			})
			filterLabel := func() string {
				l := locale(d.window)
				if onlySelected.Get() {
					return l.T("stores.all")
				}
				return l.T("stores.selected", len(selected.Get()))
			}
			actionButton(filterLabel, nil, false, func() {
				query.Set("")
				onlySelected.Set(!onlySelected.Peek())
			}).Style(s.MinWidth(108)).Disabled(func() bool { return !onlySelected.Get() && len(selected.Get()) == 0 })
		})
		storeGrid(options, selected, query, onlySelected, func(code string) {
			next := toggleStore(selected.Peek(), code)
			if len(next) == 0 {
				onlySelected.Set(false)
			}
			selected.Set(next)
			failed.Set(false)
		})
		preferredStore(selected)
		ui.Show(failed, func() {
			err := d.attempt.Peek().err
			ui.Text(func() string { return syncFailure(locale(d.window), err) }).Style(s.TextColor(red), s.FontSize(14)).
				Tooltip(func() string { return locale(d.window).Error(err) })
		})
		divider()
		ui.Row().Style(row).Children(func() {
			actionButton(tr(cancel), nil, false, back).Style(s.Width(160), s.Height(43))
			label := func() string {
				if failed.Get() {
					return locale(d.window).T("stores.retry")
				}
				return locale(d.window).T("gui.start")
			}
			actionButton(label, refreshIcon, true, submit).Style(stretch, s.Height(43)).Disabled(func() bool { return len(selected.Get()) == 0 })
		})
	})
}

func storeGrid(options []string, selected *ui.Signal[[]string], query *ui.Signal[string], onlySelected *ui.Signal[bool], toggle func(string)) {
	window := ui.Current()
	ui.Dynamic(func() {
		l := locale(window)
		needle := strings.ToLower(strings.TrimSpace(query.Get()))
		codes := options
		if onlySelected.Get() {
			codes = selected.Get()
		}
		ui.ScrollView().Style(s.Height(193), s.NoShrink(true)).Children(func() {
			ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8), s.PaddingRight(8)).Children(func() {
				found := false
				for _, code := range codes {
					name := localStore(l, code)
					if !strings.Contains(strings.ToLower(name.String()), needle) {
						continue
					}
					found = true
					storeCard(name, func() bool { return slices.Contains(selected.Get(), code) }, func() { toggle(code) })
				}
				if !found {
					ui.Text(tr("stores.noMatches")).Style(s.TextColor(secondary))
				}
			})
		})
	})
}

func preferredStore(selected *ui.Signal[[]string]) {
	window := ui.Current()
	ui.Row().Style(row, s.Height(36)).Children(func() {
		ui.Dynamic(func() {
			codes := selected.Get()
			if len(codes) == 0 {
				ui.Text(tr("stores.required")).Style(s.TextColor(red))
				return
			}
			ui.Text(tr("stores.prefer")).Style(stretch, s.FontWeight(s.Medium))
			first := ui.NewSignal(codes[0])
			ui.SelectNamed(first, codes, func(code string) string { return localStore(locale(window), code).String() }).
				Label(tr("stores.prefer")).Style(s.Width(290), s.Height(34), s.FontSize(14), s.Radius(controlRadius)).
				Disabled(len(codes) == 1).OnChange(func() { selected.Set(preferStore(selected.Peek(), first.Peek())) })
		})
	})
}
