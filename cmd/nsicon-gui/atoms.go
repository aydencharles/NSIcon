package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

func divider() { ui.Box().Style(s.Height(1), s.Background(border), s.NoShrink(true)) }

func badge(text string) {
	ui.Text(text).Style(s.FontSize(12), s.TextColor(secondary), s.Padding(2, 8), s.Radius(10), s.Background(soft))
}

func dot(color s.Color) {
	ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(color))
}

func iconTile(glyph *line.Icon, size float32) {
	coloredTile(size, tint, func() {
		standaloneIcon(glyph, size*0.56, red)
	})
}

func coloredTile(size float32, background s.Color, contents func()) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(11), s.Background(background), s.Align(s.Center), s.Justify(s.Center)).Children(contents)
}

func actionButton(label func() string, glyph *line.Icon, primary bool, click func()) ui.Element {
	return actionButtonWithIcon(label, glyph, primary, false, click)
}

func actionButtonWithIcon(label func() string, glyph *line.Icon, primary, trailing bool, click func()) ui.Element {
	look := s.Of(s.Background(paper), s.BorderWidth(1), s.BorderColor(stroke), s.TextColor(ink), s.Hover(s.Background(soft)))
	if primary {
		look = s.Of(s.Background(brand), s.TextColor(white), s.Hover(s.Background(s.Hex("#c81a26"))))
	}
	button := ui.ButtonBase().Label(label).Style(clickable, s.Pressed(s.Scale(0.965)), look, s.Gap(6), s.PaddingX(12), s.Radius(controlRadius), s.Height(controlHeight), s.FontSize(15), s.FontWeight(s.Medium)).OnClick(click)
	button.Children(func() {
		icon := func() {
			buttonIcon(button, glyph, 20, func(bool) s.Color {
				if primary {
					return white
				}
				return ink
			})
		}
		if glyph != nil && !trailing {
			icon()
		}
		showLabel := func() { ui.Text(label).Style(s.NoWrap(true)) }
		if glyph != nil && !primary {
			// Compact secondary toolbar actions to the icon at narrow widths.
			size := ui.Current().Size()
			button.Tooltip(label)
			ui.Show(func() bool { return size.Get().Width >= 1020 }, showLabel)
		} else {
			showLabel()
		}
		if glyph != nil && trailing {
			icon()
		}
	})
	return button
}

func selectionMark(checked func() bool) {
	ui.Box().Style(controlMotion, s.Width(21), s.Height(21), s.Radius(11), s.BorderWidth(1.5),
		s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			if checked() {
				return s.Of(s.Background(brand), s.BorderColor(brand))
			}
			return s.Of(s.Background(paper), s.BorderColor(stroke))
		})).Children(func() {
		ui.Show(checked, func() { standaloneIcon(checkIcon, 15, white) })
	})
}

func searchInput(value *ui.Signal[string]) {
	input := ui.SearchField(value).Label(tr("gui.search")).Placeholder(tr("gui.searchHint")).Style(inputStyle, s.Width(s.Fill))
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { input.Focus() })
}

func circleButton(label, hint func() string, glyph *line.Icon, checked bool, click func()) ui.Element {
	style := s.Of(s.TextColor(secondary), s.BorderColor(secondary), s.BorderWidth(1.5), s.Hover(s.TextColor(red), s.BorderColor(red), s.Background(tint)))
	if checked {
		style = s.Of(s.Background(success), s.TextColor(white), s.Hover(s.Opacity(0.8)))
	}
	button := ui.ButtonBase().Label(label).Tooltip(hint).Style(clickable, style,
		s.Hover(s.Scale(1.08)), s.Pressed(s.Scale(0.9)), s.Width(25), s.Height(25), s.Radius(13)).OnClick(click)
	return button.Children(func() {
		buttonIcon(button, glyph, 16, func(hover bool) s.Color {
			if checked {
				return white
			}
			if hover {
				return red
			}
			return secondary
		})
	})
}

func pageArrow(label func() string, glyph *line.Icon, disabled bool, base s.Attr, click func()) {
	button := ui.ButtonBase().Style(base).Label(label).Disabled(disabled).OnClick(click)
	button.Children(func() {
		buttonIcon(button, glyph, 16, func(bool) s.Color { return ink })
	})
}

func settingTitle(key string) {
	ui.Text(tr(key)).Style(s.FontWeight(s.Semibold), s.FontSize(16))
}

func closeButton(label func() string, click func()) {
	button := ui.ButtonBase().Label(label).Tooltip(label).Style(clickable, s.Width(31), s.Height(31), s.Radius(16), s.Hover(s.Background(soft))).OnClick(click)
	button.Children(func() {
		buttonIcon(button, closeIcon, 20, func(hover bool) s.Color {
			if hover {
				return ink
			}
			return secondary
		})
	})
}
