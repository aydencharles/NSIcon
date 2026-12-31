package main

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"

	"nsicon/internal/i18n"
)

// An attempt is separate from the last good catalog. A failed refresh keeps
// both the old catalog and the exact region order needed for a retry.
type syncAttempt struct {
	regions []string
	current int
	err     error
}

type indexPhase int

const (
	indexEmpty indexPhase = iota
	indexUpdating
	indexReady
	indexFailed
)

func (d *desktop) indexPhase() indexPhase {
	if a := d.attempt.Get(); a != nil {
		if a.err != nil {
			return indexFailed
		}
		return indexUpdating
	}
	if len(d.db.Get().Entries) > 0 {
		return indexReady
	}
	return indexEmpty
}

func relativeUpdate(l i18n.Locale, age time.Duration) string {
	switch {
	case age < time.Minute:
		return l.T("index.now")
	case age < time.Hour:
		return l.T("index.minutes", int(age/time.Minute))
	case age < 24*time.Hour:
		return l.T("index.hours", int(age/time.Hour))
	default:
		return l.T("index.days", int(age/(24*time.Hour)))
	}
}

// Refresh relative times on the UI clock, without running a frame loop at rest.
func minuteClock(window *ui.Context) *ui.Signal[time.Time] {
	now := ui.NewSignal(window.Now())
	var tick, cancel func()
	tick = func() {
		now.Set(window.Now())
		cancel = window.After(time.Minute, tick)
	}
	cancel = window.After(time.Minute, tick)
	ui.OnCleanup(func() { cancel() })
	return now
}

func (d *desktop) indexCard() {
	phase := ui.NewMemo(d.indexPhase)
	details := ui.NewSignal(false)
	clock := minuteClock(d.window)
	title := func() string {
		key := [...]string{"gui.unsynced", "index.updating", "gui.synced", "index.failed"}[phase.Get()]
		return locale(d.window).T(key)
	}
	subtitle := func() string {
		l := locale(d.window)
		switch phase.Get() {
		case indexUpdating:
			a := d.attempt.Get()
			return l.T("index.progress", localStore(l, a.regions[a.current]).place, a.current+1, len(a.regions))
		case indexReady:
			updated := d.db.Get().Updated
			if updated.IsZero() {
				return l.Icons(d.total.Get())
			}
			return relativeUpdate(l, clock.Get().Sub(updated))
		case indexFailed:
			if len(d.db.Get().Entries) > 0 {
				return l.T("index.retained")
			}
			return l.T("index.retry")
		default:
			return l.T("index.choose")
		}
	}
	click := func() {
		switch phase.Peek() {
		case indexEmpty:
			d.openSetup(false)
		case indexReady:
			details.Set(true)
		case indexFailed:
			d.sync(d.attempt.Peek().regions, nil)
		}
	}
	hint := func() string {
		l := locale(d.window)
		switch phase.Get() {
		case indexReady:
			return l.T("index.details")
		case indexFailed:
			return l.T("index.retry") + " · " + l.Error(d.attempt.Get().err)
		default:
			return subtitle()
		}
	}
	button := ui.ButtonBase().Label(title).Tooltip(hint).OnClick(click).
		Disabled(func() bool { return phase.Get() != indexReady && d.syncBlocked() }).
		Style(controlMotion, s.Height(64), s.MarginX(-11), s.Gap(7), s.PaddingX(8), s.Radius(13), s.BorderWidth(1),
			s.BorderColor(border), s.Background(s.LightDark(white, s.Hex("#2e2e32"))), s.TextColor(ink),
			s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(stroke), s.Scale(1.012)), s.Pressed(s.Scale(.974)),
			s.Disabled(s.Opacity(1), s.Cursor(s.CursorDefault)))
	button.Children(func() {
		ui.Dynamic(func() { indexStatusTile(phase.Get()) })
		ui.Column().Style(stretch, s.Gap(5)).Children(func() {
			ui.Text(title).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.SingleLine(true)).ContentTransition(fadeText)
			caption := s.Of(muted, s.FontSize(12), s.FontWeight(s.Regular))
			ui.Dynamic(func() {
				if phase.Get() != indexUpdating {
					ui.Text(subtitle).Style(caption).ContentTransition(fadeText)
					return
				}
				// A long region name may truncate, but the step count must stay visible.
				ui.Row().Label(subtitle).Style(s.Align(s.Center), s.Gap(5)).Children(func() {
					ui.Text(func() string {
						a := d.attempt.Get()
						return localStore(locale(d.window), a.regions[a.current]).place
					}).Style(caption, s.Shrink(1), s.MinWidth(0)).ContentTransition(fadeText)
					ui.Text(func() string {
						a := d.attempt.Get()
						return locale(d.window).T("index.step", a.current+1, len(a.regions))
					}).Style(caption, s.NoShrink(true)).ContentTransition(countMotion)
				})
			})
		})
		ui.Dynamic(func() {
			switch phase.Get() {
			case indexUpdating:
				return
			case indexFailed:
				standaloneIcon(retryIcon, 16, secondary)
			default:
				standaloneIcon(rightIcon, 15, secondary)
			}
		})
	})
	d.indexDetails(details)
}

func indexStatusTile(phase indexPhase) {
	glyph, fg, bg := indexAddIcon, red, tint
	switch phase {
	case indexUpdating:
		glyph = refreshIcon
		fg, bg = s.LightDark(s.Hex("#2765bf"), s.Hex("#87b9ff")), s.LightDark(s.Hex("#e8f1ff"), s.Hex("#233452"))
	case indexReady:
		glyph = indexReadyIcon
		fg, bg = s.LightDark(s.Hex("#128450"), s.Hex("#60dea2")), s.LightDark(s.Hex("#e3f6ec"), s.Hex("#203e32"))
	case indexFailed:
		glyph = warningIcon
		fg, bg = s.LightDark(s.Hex("#b25809"), s.Hex("#ffb860")), s.LightDark(s.Hex("#fff1da"), s.Hex("#48321f"))
	}
	coloredTile(34, bg, func() {
		if phase == indexUpdating {
			glyph.View(ui.Current(), line.Options{Size: 20, Color: fg, Still: true}).Style(syncSpin())
		} else {
			standaloneIcon(glyph, 20, fg)
		}
	}).Style(indexTileMotion)
}

func (d *desktop) indexDetails(open *ui.Signal[bool]) {
	ui.Dialog(open, func(panel ui.Element) {
		db := d.db.Peek()
		panel.Label(tr("index.details")).Style(dialogMotion, s.Width(468), s.Padding(24, 26), s.Gap(17), s.Radius(20), s.Background(paper), s.TextColor(ink))
		ui.Row().DragWindow().Style(row).Children(func() {
			indexStatusTile(indexReady)
			ui.Text(tr("index.details")).Style(heading, stretch, s.FontSize(23))
			closeButton(tr("index.close"), func() { open.Set(false) })
		})
		divider()
		settingRow("index.last", "", func() {
			ui.Text(func() string {
				l := locale(d.window)
				if db.Updated.IsZero() {
					return l.T("index.unknown")
				}
				return db.Updated.Local().Format(l.T("gui.updated"))
			}).Style(s.TextColor(secondary))
		})
		settingRow("index.games", "", func() {
			ui.Text(func() string { return locale(d.window).Number(d.total.Get()) }).Style(s.FontWeight(s.Semibold))
		})
		settingRow("settings.regions", "", func() { badge(strconv.Itoa(len(db.Regions))) })
		ui.ScrollView().Style(s.Height(float32(min(4, len(db.Regions)) * 36))).Children(func() {
			for i, code := range db.Regions {
				ui.Row().Style(row, s.Height(36), s.PaddingRight(10)).Children(func() {
					standaloneIcon(globeIcon, 17, secondary)
					ui.Text(func() string { return localStore(locale(d.window), code).String() }).Style(stretch, s.SingleLine(true))
					if i == 0 {
						ui.Text(tr("index.preferred")).Style(muted, s.TextColor(red))
					}
				})
			}
		})
		divider()
		ui.Row().Style(row).Children(func() {
			actionButton(tr("settings.manage"), nil, false, func() {
				open.Set(false)
				d.openSetup(false)
			}).Style(stretch).Disabled(d.syncBlocked)
			actionButton(tr("index.again"), refreshIcon, true, func() {
				open.Set(false)
				d.sync(db.Regions, nil)
			}).Style(stretch).Disabled(d.syncBlocked)
		})
	})
}

func (d *desktop) indexErrorDialog(loadErr error) {
	ui.Dialog(d.indexAlert, func(panel ui.Element) {
		closeDialog := func() { d.indexAlert.Set(false) }
		title, action := "gui.loadFailed", "welcome.choose"
		message := tr("index.rebuild")
		detail := loadErr
		icon := globeIcon
		recoverIndex := func() { d.openSetup(false) }
		if a := d.attempt.Peek(); a != nil && a.err != nil {
			title, action = "index.failed", "stores.retry"
			message = func() string { return syncFailure(locale(d.window), a.err) }
			detail = a.err
			icon = retryIcon
			recoverIndex = func() { d.sync(a.regions, nil) }
		}

		panel.Label(tr(title)).Style(dialogMotion, s.Width(440), s.Padding(24, 26), s.Gap(18), s.Radius(20), s.Background(paper), s.TextColor(ink))
		ui.Row().DragWindow().Style(row).Children(func() {
			indexStatusTile(indexFailed)
			ui.Text(tr(title)).Style(heading, stretch, s.FontSize(23))
		})
		ui.Text(message).Style(s.FontSize(15), s.TextColor(secondary)).
			Tooltip(func() string { return locale(d.window).Error(detail) })
		ui.Row().Style(row).Children(func() {
			actionButton(tr("gui.cancel"), nil, false, closeDialog).Style(stretch)
			actionButton(tr(action), icon, true, func() {
				closeDialog()
				recoverIndex()
			}).Style(stretch).Disabled(d.syncBlocked).AutoFocus()
		})
	})
}
