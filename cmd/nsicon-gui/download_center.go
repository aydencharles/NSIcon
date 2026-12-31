package main

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// This entry stays outside the scrolling region list so every flight has a visible target.
func (d *desktop) downloadButton() {
	c := d.center
	button := ui.ButtonBase().Label(tr("downloads.title")).OnClick(func() { c.open.Set(true) }).
		Style(clickable, s.Height(39), s.MarginX(-10), s.Padding(0, 4, 0, 10), s.Gap(5), s.Justify(s.Start),
			s.Radius(controlRadius), s.TextColor(ink), s.Hover(s.Background(soft)))
	button.Children(func() {
		c.target = ui.Box().Style(s.Width(20), s.Height(20), s.Scale(c.pulse.Get))
		c.target.Children(func() {
			buttonIcon(button, centerIcon, 20, func(hover bool) s.Color {
				if hover || c.counts.Get().pending > 0 {
					return red
				}
				return ink
			})
		})
		ui.Text(tr("downloads.title")).Style(stretch, s.SingleLine(true), s.FontSize(14), s.FontWeight(s.Medium))
		ui.Dynamic(func() {
			n := c.counts.Get()
			switch {
			case n.pending > 0:
				count := strconv.Itoa(n.pending)
				if n.pending > 99 {
					count = "99+"
				}
				ui.Text(count).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(white), s.Background(brand), s.Padding(2, 7), s.Radius(10))
			case n.failures > 0:
				dot(red)
			case n.done > 0:
				standaloneIcon(checkIcon, 17, success)
			}
		})
	})
}

func (d *desktop) downloadDialog() {
	c := d.center
	ui.Dialog(c.open, func(panel ui.Element) {
		panel.Label(tr("downloads.title")).Style(dialogMotion, s.Width(606), s.Height(466), s.Padding(25, 26), s.Gap(16), s.Background(paper), s.TextColor(ink), s.Radius(20))
		ui.Row().DragWindow().Style(row).Children(func() {
			iconTile(centerIcon, 44)
			ui.Column().Style(stretch, s.Gap(3)).Children(func() {
				ui.Text(tr("downloads.title")).Style(heading, s.FontSize(24))
				ui.Text(func() string {
					l := locale(d.window)
					n := c.counts.Get()
					if len(c.jobs.Get()) == 0 {
						return l.T("downloads.session")
					}
					summary := l.T("downloads.summary", n.pending, n.done, n.failures)
					if n.canceled > 0 {
						summary += "   ·   " + l.T("downloads.canceledCount", n.canceled)
					}
					return summary
				}).Style(muted)
			})
			closeButton(tr("downloads.close"), func() { c.open.Set(false) })
		})
		divider()
		empty := ui.NewMemo(func() bool { return len(c.jobs.Get()) == 0 })
		ui.Dynamic(func() {
			if empty.Get() {
				ui.Column().Style(stretch, s.Align(s.Center), s.Justify(s.Center), s.Gap(11)).Children(func() {
					standaloneIcon(centerIcon, 38, secondary)
					ui.Text(tr("downloads.empty")).Style(s.FontSize(18), s.FontWeight(s.Semibold))
					ui.Text(tr("downloads.hint")).Style(s.TextColor(secondary))
				})
				return
			}
			// Mount only visible thumbnails, even for multi-page batches.
			ui.List(c.ordered, func(job *downloadJob) *downloadJob { return job }, func(job *downloadJob, _ ui.ListRow) {
				d.downloadRow(job)
			}).RowHeight(70).RowStyle(s.Padding(0)).Style(stretch)
		})
		divider()
		ui.Row().Style(row).Children(func() {
			actionButton(tr("downloads.clear"), nil, false, c.clearFinished).Disabled(func() bool {
				n := c.counts.Get()
				return len(c.jobs.Get()) == n.pending+n.failures
			})
			ui.Box().Style(stretch)
			actionButton(tr("gui.folder"), folderIcon, true, d.openFolder)
		})
	})
}

// Keep the active queue in FIFO order, then show the newest history first.
func (c *downloadCenter) ordered() []*downloadJob {
	var pending, history []*downloadJob
	for _, job := range c.jobs.Get() {
		switch job.phase.Get() {
		case queued, transferring:
			pending = append(pending, job)
		default:
			history = append(history, job)
		}
	}
	slices.Reverse(history)
	return append(pending, history...)
}

func (d *desktop) downloadRow(job *downloadJob) {
	e := job.entry
	ui.Row().Style(row, s.Width(s.Fill), s.Padding(10, 8, 10, 0), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(50), s.Height(50)).Children(func() {
			saved := ui.NewMemo(func() bool { return job.phase.Get() == completed })
			ui.Dynamic(func() { d.draw(d.lib, e, saved.Get()) })
		})
		ui.Column().Style(stretch, s.Gap(5)).Children(func() {
			ui.Text(e.Name).Style(s.FontWeight(s.Semibold), s.FontSize(15), s.SingleLine(true)).Tooltip(e.Name)
			ui.Text(func() string { return localStore(locale(d.window), e.Region).String() }).Style(muted)
		})
		ui.Dynamic(func() {
			phase := job.phase.Get()
			status, action, color, click := "downloads.queued", "gui.cancel", secondary, job.stop
			switch phase {
			case transferring:
				ui.Spinner().Style(s.Width(15), s.Height(15), s.TextColor(red))
				status, color = "downloads.active", red
			case completed:
				status, action, color = "downloads.done", "downloads.reveal", success
				click = func() { mygo.Shell.ShowItemInFolder(d.lib.Path(e)) }
			case failed, canceled:
				action = "downloads.retry"
				click = func() { d.enqueue(e) }
				if phase == failed {
					status, color = "downloads.failed", red
				} else {
					status = "downloads.canceled"
				}
			}
			info := ui.Text(tr(status)).Style(s.TextColor(color), s.FontSize(14))
			if phase == failed {
				info.Tooltip(func() string { return locale(d.window).Error(job.err) })
			}
			button := actionButton(tr(action), nil, false, click).Style(s.Height(33), s.MinWidth(78), s.FontSize(14))
			if phase == failed || phase == canceled {
				button.Disabled(d.busy)
			}
			if phase == failed {
				closeButton(tr("downloads.dismiss"), func() { d.center.remove(job) })
			}
		})
	})
}
