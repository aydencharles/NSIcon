package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
)

// Selection outlives a page, filter or region switch. The slice keeps the
// order in which icons were chosen, including different regional editions.
type batchSelection struct {
	active *ui.Signal[bool]
	items  *ui.Signal[[]catalog.Entry]
}

func newBatchSelection() *batchSelection {
	return &batchSelection{
		active: ui.NewSignal(false),
		items:  ui.NewSignalFunc([]catalog.Entry(nil), slices.Equal[[]catalog.Entry]),
	}
}

func (b *batchSelection) close() {
	b.active.Set(false)
	b.items.Set(nil)
}

func (b *batchSelection) remove(keys map[string]bool) {
	if len(b.items.Peek()) > 0 {
		b.items.Set(slices.DeleteFunc(slices.Clone(b.items.Peek()), func(e catalog.Entry) bool {
			return keys[iconKey(e)]
		}))
	}
}

func (b *batchSelection) toggle(entries []catalog.Entry) {
	items := slices.Clone(b.items.Peek())
	before := len(items)
	for _, e := range entries {
		if !slices.Contains(items, e) {
			items = append(items, e)
		}
	}
	if len(items) > before {
		b.items.Set(items)
		return
	}
	// Deselecting a fully selected page keeps picks on other pages.
	b.items.Set(slices.DeleteFunc(items, func(e catalog.Entry) bool { return slices.Contains(entries, e) }))
}

func (d *desktop) batchActions() {
	b := d.batch
	ui.Shortcut(0, ui.KeyEscape, b.close)
	actionButton(tr("gui.cancel"), nil, false, b.close)
	var submit ui.Element
	submit = actionButton(tr("batch.download"), centerIcon, true, func() {
		from := submit.Bounds().Center()
		added := d.enqueueMany(b.items.Peek())
		if len(added) > 0 {
			d.flyDownload(added[0], from, len(added))
			b.close()
		}
	}).Disabled(func() bool { return len(b.items.Get()) == 0 || d.busy.Get() })
}

func (d *desktop) batchBar(page []catalog.Entry) {
	b := d.batch
	ui.Show(b.active, func() {
		available := ui.NewMemoFunc(func() []catalog.Entry {
			var entries []catalog.Entry
			for _, e := range page {
				if !d.saved.Get().has(e) && !d.center.pending(e) {
					entries = append(entries, e)
				}
			}
			return entries
		}, slices.Equal[[]catalog.Entry])
		all := ui.NewMemo(func() bool {
			entries := available.Get()
			for _, e := range entries {
				if !slices.Contains(b.items.Get(), e) {
					return false
				}
			}
			return len(entries) > 0
		})
		ui.Row().Style(row, galleryMotion, s.Height(48), s.PaddingTop(8), s.NoShrink(true)).Children(func() {
			label := tr("batch.page")
			ui.ButtonBase().Role(ui.RoleCheckBox).Label(label).Checked(all.Get).
				Disabled(func() bool { return len(available.Get()) == 0 }).
				Style(clickable, s.Gap(8), s.Height(32), s.TextColor(ink), s.FontSize(14)).
				OnClick(func() { b.toggle(available.Peek()) }).Children(func() {
				selectionMark(all.Get)
				ui.Text(label)
			})
			ui.Box().Style(stretch)
			ui.Text(func() string {
				l := locale(d.window)
				return l.T("batch.count", l.Number(len(b.items.Get())))
			}).Style(s.FontWeight(s.Medium), s.FontSize(14), s.TextColor(secondary)).ContentTransition(countMotion)
			clear := tr("batch.clear")
			ui.ButtonBase().Label(clear).Disabled(func() bool { return len(b.items.Get()) == 0 }).
				Style(clickable, s.Height(32), s.TextColor(red), s.FontSize(14)).
				OnClick(func() { b.items.Set(nil) }).Children(func() { ui.Text(clear) })
		})
	})
}

func (d *desktop) batchCard(e catalog.Entry, saved bool) {
	b := d.batch
	checked := func() bool { return slices.Contains(b.items.Get(), e) }
	disabled := func() bool { return saved || d.center.pending(e) }
	hint := func() string {
		l := locale(d.window)
		switch {
		case saved:
			return l.T("gui.downloaded")
		case d.center.pending(e):
			return l.T("batch.pending")
		default:
			return e.Name
		}
	}
	ui.ButtonBase().Role(ui.RoleCheckBox).Label(tr("batch.item", e.Name, e.Region)).Tooltip(hint).Checked(checked).
		Disabled(disabled).OnClick(func() { b.toggle([]catalog.Entry{e}) }).
		Style(clickable, s.MinWidth(0), s.Hover(s.Y(-3)), s.Pressed(s.Scale(.97)), s.TextColor(ink)).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
				ui.Box().Style(cover).Children(func() {
					d.draw(d.lib, e, saved)
					batchMark(checked, saved, func() bool { return d.center.pending(e) })
				})
				gameTitle(e.Name)
				ui.Text(e.ID).Style(idStyle, s.TextColor(secondary))
				ui.Row().Style(row, s.Height(25), s.MarginTop(2)).Children(func() { badge(e.Region) })
			})
		})
}

func batchMark(checked func() bool, saved bool, pending func() bool) {
	ui.Box().Style(controlMotion, s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Radius(artRadius), s.BorderWidth(3), s.BorderColor(func() s.Color {
			if checked() {
				return brand
			}
			return s.RGBA(0, 0, 0, 0)
		}))
	ui.Box().Style(s.Position(s.Absolute), s.Top(7), s.Right(7), s.Padding(2), s.Radius(14), s.Background(paper), tileMotion).Children(func() {
		ui.Dynamic(func() {
			switch {
			case saved:
				standaloneIcon(checkIcon, 21, success)
			case pending():
				standaloneIcon(centerIcon, 21, secondary)
			default:
				selectionMark(checked)
			}
		})
	})
}
