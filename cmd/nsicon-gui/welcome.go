package main

import (
	"os"
	"path/filepath"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Remember presentation per library, including dismissal via Escape.
// A damaged catalog is an existing installation, not a new one.
func firstVisit(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "catalog.json")); !os.IsNotExist(err) {
		return false
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return true
	}
	f, err := os.OpenFile(filepath.Join(dir, ".welcome-seen"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return !os.IsExist(err)
	}
	f.Close()
	return true
}

type guideStep int

const (
	intro guideStep = iota
	chooseRegions
	syncing
	ready
)

func (d *desktop) openSetup(guided bool) {
	d.guided = guided
	d.modal.Set(true)
}

func (d *desktop) syncDialog() {
	ui.Dialog(d.modal, func(panel ui.Element) {
		guided := d.guided
		start, label := chooseRegions, "gui.syncDialog"
		if guided {
			start, label = intro, "welcome.title"
		}
		step := ui.NewSignal(start)
		// Wait until the picker opens to read the active language.
		var selected *ui.Signal[[]string]
		closeGuide := func() { d.modal.Set(false) }
		failed := ui.NewSignal(false)
		submit := func() {
			if d.busy.Peek() || len(selected.Peek()) == 0 {
				return
			}
			failed.Set(false)
			step.Set(syncing)
			d.sync(selected.Peek(), func(err error) {
				if !d.modal.Peek() {
					return
				}
				if err != nil {
					failed.Set(true)
					step.Set(chooseRegions)
				} else if guided {
					step.Set(ready)
				} else {
					closeGuide()
				}
			})
		}
		panel.Label(tr(label)).Style(dialogMotion, s.Width(524), s.Padding(25, 32, 26), s.Radius(20), s.Background(paper), s.TextColor(ink))
		ui.Dynamic(func() {
			current := step.Get()
			if current == chooseRegions && selected == nil {
				selected = ui.NewSignalFunc(initialStores(locale(d.window), d.db.Peek().Regions), slices.Equal[[]string])
			}
			ui.Column().Style(s.Gap(22), galleryMotion).Children(func() {
				switch current {
				case intro:
					welcomeIntro(closeGuide, func() { step.Set(chooseRegions) })
				case chooseRegions:
					back := closeGuide
					if guided {
						back = func() { step.Set(intro) }
					}
					d.storePicker(selected, failed, guided, submit, back)
				case syncing:
					ui.Column().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
						ui.Spinner().Label(tr("gui.busy")).Style(s.Width(36), s.Height(36), s.TextColor(red))
						ui.Text(d.syncProgress).Style(heading, s.FontSize(23)).ContentTransition(fadeText)
						ui.Text(tr("welcome.wait")).Style(s.TextColor(secondary), s.FontSize(15))
					})
					actionButton(tr("welcome.background"), nil, false, closeGuide)
				case ready:
					ui.Column().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
						standaloneIcon(checkIcon, 48, success)
						ui.Text(tr("welcome.ready")).Style(heading, s.FontSize(25))
						ui.Text(tr("welcome.findHint")).Style(s.FontSize(15), s.TextColor(secondary))
					})
					actionButton(tr("welcome.browse"), nil, true, closeGuide).AutoFocus()
				}
			})
		})
	})
}

func welcomeIntro(later, next func()) {
	ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Image(mark).Style(s.Width(86), s.Height(86))
		ui.Text(tr("welcome.title")).Style(heading, s.FontSize(30))
		ui.Text(tr("welcome.intro")).Style(s.FontSize(16), s.TextColor(secondary))
	})
	ui.Column().Style(s.Gap(17), s.PaddingX(8)).Children(func() {
		guideRow(globeIcon, "welcome.choose", "welcome.chooseHint")
		guideRow(refreshIcon, "gui.sync", "welcome.syncHint")
		guideRow(searchIcon, "welcome.find", "welcome.findHint")
	})
	ui.Row().Style(row, s.MarginTop(4), s.Gap(16)).Children(func() {
		actionButton(tr("welcome.later"), nil, false, later).Style(s.Width(182), s.Height(43))
		actionButtonWithIcon(tr("welcome.choose"), nextIcon, true, true, next).Style(stretch, s.Height(43)).AutoFocus()
	})
}
