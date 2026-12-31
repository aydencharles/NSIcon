package main

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"

	"nsicon/internal/catalog"
)

func wordmark() {
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Image(mark).Style(s.Width(41), s.Height(41))
		ui.Text("NSIcon").Style(s.FontWeight(s.Bold), s.FontSize(25))
	})
}

func guideRow(glyph *line.Icon, title, detail string) {
	ui.Row().Style(row, s.Gap(15)).Children(func() {
		iconTile(glyph, 46)
		ui.Column().Style(stretch, s.Gap(4)).Children(func() {
			ui.Text(tr(title)).Style(s.FontSize(16), s.FontWeight(s.Semibold))
			ui.Text(tr(detail)).Style(s.FontSize(14), s.TextColor(secondary))
		})
	})
}

func storeCard(name storeName, checked func() bool, toggle func()) {
	ui.ButtonBase().Role(ui.RoleCheckBox).Checked(checked).Label(name.String()).OnClick(toggle).
		Style(clickable, s.Height(59), s.MinWidth(0), s.PaddingX(13), s.Gap(6), s.Radius(11), s.BorderWidth(1),
			s.Justify(s.Start), s.Dynamic(func() s.Attr {
				if checked() {
					return s.Of(s.Background(tint), s.BorderColor(red))
				}
				return s.Of(s.Background(paper), s.BorderColor(border), s.Hover(s.Background(soft)))
			})).Children(func() {
		ui.Column().Style(stretch, s.Gap(3)).Children(func() {
			ui.Text(name.place).Style(s.TextColor(ink), s.FontWeight(s.Semibold), s.FontSize(15), s.SingleLine(true))
			ui.Text(name.language).Style(muted, s.FontWeight(s.Regular))
		})
		selectionMark(checked)
	})
}

func navItem(scope *ui.Signal[string], key string, glyph *line.Icon, detail func() string) {
	window := ui.Current()
	name := func() string { return scopeName(window, key) }
	label := func() string {
		if key == allIcons || key == downloaded {
			return name()
		}
		return key
	}
	navigationButton(label, name, glyph, func() bool { return scope.Get() == key }, func() { scope.Set(key) }, sidebarSlide, detail)
}

func navigationButton(label, name func() string, glyph *line.Icon, selected func() bool, click func(), slide s.Attr, detail func() string) {
	button := ui.ButtonBase().Label(label).OnClick(click).Style(
		clickable, s.Height(39), s.Radius(controlRadius), s.PaddingX(10), s.Gap(7), s.Justify(s.Start), s.FontSize(14),
		s.Dynamic(func() s.Attr {
			if selected() {
				return s.Of(s.TextColor(red), s.FontWeight(s.Semibold))
			}
			return s.Of(s.TextColor(ink), s.Hover(s.Background(soft)))
		}),
	)
	button.Children(func() {
		ui.Show(selected, func() { selectionBackground(slide) })
		buttonIcon(button, glyph, 20, func(bool) s.Color {
			if selected() {
				return red
			}
			return ink
		})
		ui.Text(name).Style(stretch, s.SingleLine(true), s.Shrink(1)).Tooltip(name)
		if detail == nil {
			return
		}
		ui.Text(detail).ContentTransition(countMotion).Style(controlMotion, s.FontWeight(s.Regular), s.FontSize(13), s.TextColor(func() s.Color {
			if selected() {
				return red
			}
			return secondary
		}))
	})
}

func gameCard(e catalog.Entry, saved bool, disabled func() bool, art, copyID func(), save func(ui.Point)) {
	ui.Column().Style(s.MinWidth(0), s.Gap(7), springPose, s.Hover(s.Y(-3))).Children(func() {
		art()
		ui.Text(e.Name).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.SingleLine(true), s.MarginTop(7)).Tooltip(e.Name)
		ui.ButtonBase().Label(tr("gui.copy", e.ID)).Tooltip(tr("gui.copyHint")).Style(clickable, s.Justify(s.Start), s.TextColor(secondary), s.Hover(s.TextColor(red))).OnClick(copyID).Children(func() {
			ui.Text(e.ID).Style(s.SingleLine(true), s.FontSize(12), s.Font("Menlo"), s.FontWeight(s.Regular))
		})
		ui.Row().Style(row, s.PaddingRight(5), s.MarginTop(2)).Children(func() {
			badge(e.Region)
			ui.Box().Style(stretch)
			var button ui.Element
			click := func() { save(button.Bounds().Center()) }
			if saved {
				button = circleButton(tr("gui.saved", e.ID), tr("gui.reveal"), checkIcon, true, click)
			} else {
				button = circleButton(tr("gui.download", e.ID), tr("gui.original"), downIcon, false, click).Disabled(disabled)
			}
		})
	})
}

func pagination(current, pages int, goTo func(int)) {
	base := s.Of(clickable, s.Height(32), s.MinWidth(32), s.Radius(7), s.PaddingX(7), s.FontSize(14), s.Hover(s.Background(soft)))
	ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
		pageArrow(tr("gui.previous"), leftIcon, current <= 1, base, func() { goTo(current - 1) })
		for _, n := range pageNumbers(current, pages) {
			if n == 0 {
				ui.Text("…").Style(s.PaddingX(7), s.TextColor(secondary))
				continue
			}
			style := base
			if n == current {
				style = s.Of(base, s.TextColor(red), s.FontWeight(s.Bold))
			}
			text := strconv.Itoa(n)
			ui.ButtonBase().Style(style).Label(tr("gui.page", text)).OnClick(func() { goTo(n) }).Children(func() {
				if n == current {
					selectionBackground(pageSlide)
				}
				ui.Text(text)
			})
		}
		pageArrow(tr("gui.next"), rightIcon, current >= pages, base, func() { goTo(current + 1) })
	})
}

func settingRow(title, hint string, control func()) {
	ui.Row().Style(row, s.Gap(16)).Children(func() {
		ui.Column().Style(stretch, s.Gap(5)).Children(func() {
			settingTitle(title)
			if hint != "" {
				ui.Text(tr(hint)).Style(s.FontSize(14), s.TextColor(secondary))
			}
		})
		control()
	})
}
