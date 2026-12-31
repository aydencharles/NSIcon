package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func appearanceCard(mode mygo.ThemeSource, selected func() bool, choose func()) {
	label := tr("settings." + string(mode))
	button := ui.ButtonBase().Role(ui.RoleRadio).Checked(selected).Label(label).OnClick(choose).
		Style(clickable, s.Width(0), stretch, s.Pressed(s.Scale(0.97)))
	button.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Center)).Children(func() {
			ui.Column().Style(controlMotion, s.Width(s.Fill), s.Height(94), s.Radius(12), s.Overflow(s.Clip),
				s.BorderWidth(2), s.BorderColor(func() s.Color {
					if selected() {
						return red
					}
					return stroke
				})).Children(func() {
				appearancePreview(mode)
			})
			ui.Text(label).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(ink))
		})
		ui.Show(selected, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(-5), s.Right(-5), s.Width(23), s.Height(23), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Background(brand), s.BorderColor(paper), s.BorderWidth(2)).Children(func() {
				standaloneIcon(checkIcon, 14, white)
			})
		})
	})
}

// Fixed colors let the three previews show their own appearance in either theme.
func appearancePreview(mode mygo.ThemeSource) {
	side, bar, leftLine := s.Hex("#f5f4f5"), s.Hex("#ecebed"), s.Hex("#ceccd0")
	body, bodyBar, rightLine := white, bar, s.Hex("#dedde0")
	if mode == mygo.ThemeDark {
		side, bar, leftLine = s.Hex("#373739"), s.Hex("#303033"), s.Hex("#68686b")
	}
	if mode != mygo.ThemeLight {
		body, bodyBar, rightLine = s.Hex("#242427"), s.Hex("#303033"), s.Hex("#535357")
	}
	ui.Row().Style(s.Height(18), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Width(60), s.Height(s.Fill), s.Background(bar), s.Align(s.Center), s.PaddingLeft(9), s.Gap(4)).Children(func() {
			for _, c := range []string{"#ff5f56", "#ffbd2e", "#27c940"} {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Hex(c)))
			}
		})
		ui.Box().Style(stretch, s.Background(bodyBar))
	})
	ui.Row().Style(stretch, s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Width(60), s.Background(side), s.Gap(8), s.Padding(12, 7)).Children(func() {
			for i := range 3 {
				color := leftLine
				if i == 1 {
					color = s.Hex("#ed8487")
				}
				ui.Row().Style(s.Gap(4)).Children(func() {
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(2), s.Background(color))
					ui.Box().Style(s.Width(30), s.Height(8), s.Radius(3), s.Background(color))
				})
			}
		})
		ui.Column().Style(stretch, s.Background(body), s.Gap(8), s.Padding(12, 10)).Children(func() {
			for _, w := range []float32{55, 44, 32} {
				ui.Box().Style(s.Width(w), s.Height(8), s.Radius(3), s.Background(rightLine))
			}
		})
	})
}
