package main

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
)

type downloadFlight struct {
	entry catalog.Entry
	from  ui.Point
	count int
}

func (d *desktop) flyDownload(e catalog.Entry, source ui.Point, count int) {
	if d.window.Preferences().ReduceMotion {
		return
	}
	c := d.center
	c.flights.Set(append(slices.Clone(c.flights.Peek()), &downloadFlight{e, source, count}))
}

// Keep the animation above the grid and independent of the button's lifetime.
// A cache hit can replace that button before the first frame arrives.
func (d *desktop) downloadFlights() {
	c := d.center
	ui.Overlay(func() {
		ui.For(c.flights.Get, func(f *downloadFlight) *downloadFlight { return f }, func(f *downloadFlight) {
			tl := ui.NewTimeline(ui.TimelineOptions{})
			progress := tl.Tween(ui.Tween{To: 1, Duration: 560 * time.Millisecond, Ease: ui.CubicBezier(.3, .02, .38, 1)})
			ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(48), s.Height(48),
				s.Radius(17), s.Padding(2), s.Background(brand), s.Dynamic(func() s.Attr {
					t := progress.Get()
					end := c.target.Bounds().Center()
					arc := 4 * t * (1 - t)
					x := f.from.X + (end.X-f.from.X)*t
					y := f.from.Y + (end.Y-f.from.Y)*t - arc*min(135, f.from.Y*.55)
					return s.Of(s.X(x-24), s.Y(y-24), s.Scale(.78+.46*arc-.48*t), s.Opacity(min(1, (1-t)*9)))
				})).Children(func() {
				d.draw(d.lib, f.entry, false)
				ui.Box().Style(s.Position(s.Absolute), s.Bottom(-3), s.Right(-3), s.MinWidth(21), s.PaddingX(3), s.Height(21), s.Radius(11), s.Background(brand), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					if f.count > 1 {
						ui.Text(locale(d.window).Number(f.count)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(white))
					} else {
						standaloneIcon(downIcon, 15, white)
					}
				})
			})
			ui.Effect(func() {
				if !tl.Settled() {
					return
				}
				c.flights.Set(slices.DeleteFunc(slices.Clone(c.flights.Peek()), func(item *downloadFlight) bool { return item == f }))
				c.pulse.Play([]ui.Keyframe{{Value: 1}, {At: 90 * time.Millisecond, Value: 1.4, Ease: easeOut}, {At: 290 * time.Millisecond, Value: 1, Ease: easeOut}})
			})
		})
	})
}
