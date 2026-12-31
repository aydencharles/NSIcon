package main

import (
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

var settingSelect = s.Of(s.Width(182), s.Height(35), s.FontSize(14), s.Radius(controlRadius))

func (d *desktop) settingsButton() {
	open := func() { d.settingsOpen.Set(true) }
	ui.Shortcut(ui.Cmd, ui.KeyComma, open)
	button := ui.ButtonBase().Label(tr("settings.title")).OnClick(open).Style(clickable,
		s.Height(39), s.MarginBottom(7), s.MarginX(-10), s.PaddingX(10), s.Radius(controlRadius),
		s.Justify(s.Start), s.Gap(7), s.TextColor(ink), s.Hover(s.Background(soft)))
	button.Children(func() {
		buttonIcon(button, settingsIcon, 20, func(hover bool) s.Color {
			if hover {
				return red
			}
			return ink
		})
		ui.Text(tr("settings.title")).Style(s.FontSize(15), s.FontWeight(s.Medium))
	})
	divider()
}

func (d *desktop) settingsDialog() {
	ui.Dialog(d.settingsOpen, func(panel ui.Element) {
		panel.Label(tr("settings.title")).Style(dialogMotion, s.Width(724), s.Height(450), s.Padding(0),
			s.Background(paper), s.TextColor(ink), s.Radius(20), s.Overflow(s.Clip))
		active := ui.NewSignal("settings.general")
		ui.Row().Style(s.Height(s.Fill), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(184), s.Height(s.Fill), s.Background(rail), s.Padding(26, 12), s.Gap(5)).Children(func() {
				ui.Text(tr("settings.title")).Style(heading, s.FontSize(24), s.Margin(0, 11, 18))
				for _, item := range []struct {
					key  string
					icon *line.Icon
				}{
					{"settings.general", generalIcon}, {"settings.library", gridIcon}, {"settings.about", infoIcon},
				} {
					name := tr(item.key)
					navigationButton(name, name, item.icon, func() bool { return active.Get() == item.key }, func() { active.Set(item.key) }, settingsSlide, nil)
				}
				ui.Box().Style(stretch)
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.PaddingLeft(9)).Children(func() {
					ui.Image(mark).Style(s.Width(34), s.Height(34))
					ui.Text("NSIcon").Style(s.FontSize(19), s.FontWeight(s.Bold))
				})
			})
			ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(border))
			ui.Column().DragWindow().Style(stretch, s.Height(s.Fill), s.Padding(23, 28, 20), s.Gap(24)).Children(func() {
				ui.Row().Style(row).Children(func() {
					ui.Text(func() string { return locale(d.window).T(active.Get()) }).Style(heading, stretch, s.FontSize(26)).ContentTransition(fadeText)
					closeButton(tr("settings.close"), func() { d.settingsOpen.Set(false) })
				})
				ui.Dynamic(func() {
					tab := active.Get()
					ui.Column().Style(stretch, s.Gap(24), galleryMotion).Children(func() {
						switch tab {
						case "settings.general":
							d.generalSettings()
						case "settings.library":
							d.librarySettings()
						case "settings.about":
							d.aboutSettings()
						}
					})
				})
				ui.Show(func() bool { return d.settingsErr.Get() != nil }, func() {
					ui.Text(tr("settings.unsaved")).Style(muted, s.TextColor(red), s.MarginTop(-14)).Tooltip(func() string { return locale(d.window).Error(d.settingsErr.Get()) })
				})
			})
		})
	})
}

func (d *desktop) generalSettings() {
	settingRow("gui.language", "", d.languagePicker)
	divider()
	ui.Column().Style(s.Gap(13)).Children(func() {
		settingTitle("settings.appearance")
		theme := ui.NewSignal(d.options.prefs.Theme)
		ui.Row().Role(ui.RoleRadioGroup).Label(tr("settings.appearance")).Style(s.Gap(18)).Children(func() {
			for _, mode := range []mygo.ThemeSource{mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark} {
				appearanceCard(mode, func() bool { return theme.Get() == mode }, func() {
					theme.Set(mode)
					p := d.options.prefs
					p.Theme = mode
					d.updatePreferences(p)
				})
			}
		})
	})
	divider()
	settingRow("settings.motion", "settings.motionHint", func() {
		reduce := ui.NewSignal(d.options.prefs.ReduceMotion)
		ui.Switch(reduce, "").Label(tr("settings.motion")).OnChange(func() {
			p := d.options.prefs
			p.ReduceMotion = reduce.Peek()
			d.updatePreferences(p)
		})
	})
}

func (d *desktop) librarySettings() {
	settingRow("settings.pageSize", "", func() {
		size := ui.NewSignal(strconv.Itoa(d.options.prefs.PageSize))
		ui.SelectNamed(size, []string{"10", "20", "50"}, func(n string) string { return locale(d.window).T("settings.count", n) }).
			Label(tr("settings.pageSize")).Style(settingSelect).OnChange(func() {
			p := d.options.prefs
			p.PageSize, _ = strconv.Atoi(size.Peek())
			d.updatePreferences(p)
		})
	})
	divider()
	settingRow("settings.regions", "settings.regionHint", func() {
		actionButton(tr("settings.manage"), nil, false, func() {
			d.settingsOpen.Set(false)
			d.openSetup(false)
		}).Disabled(d.syncBlocked)
	})
	divider()
	ui.Column().Style(s.Gap(10)).Children(func() {
		settingTitle("settings.downloads")
		path := filepath.Join(d.lib.Dir, "icons")
		ui.Text(path).Style(muted).Tooltip(path)
		ui.Row().Children(func() { actionButton(tr("settings.reveal"), nil, false, d.openFolder) })
	})
}

func (d *desktop) aboutSettings() {
	ui.Row().Style(row).Children(func() {
		ui.Image(mark).Style(s.Width(68), s.Height(68))
		ui.Column().Style(stretch, s.Gap(4)).Children(func() {
			ui.Text("NSIcon").Style(heading, s.FontSize(23))
			ui.Text(tr("settings.description")).Style(s.TextColor(secondary), s.FontSize(14))
		})
	})
	divider()
	settingRow("settings.guide", "settings.guideHint", func() {
		actionButton(tr("settings.showGuide"), nil, false, func() {
			d.settingsOpen.Set(false)
			d.openSetup(true)
		}).Disabled(d.syncBlocked)
	})
	divider()
	settingRow("settings.project", "settings.projectHint", func() {
		actionButton(tr("settings.github"), nil, false, func() {
			if err := mygo.Shell.OpenExternal("https://github.com/aydencharles/NSIcon"); err != nil {
				d.notify("settings.githubFailed", err)
			}
		})
	})
}
