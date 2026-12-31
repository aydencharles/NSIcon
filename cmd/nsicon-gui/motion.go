package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Each identity is shared by precisely one pair of outgoing/incoming highlights.
type sidebarSelection struct{}
type pageSelection struct{}
type settingsSelection struct{}

var (
	easeOut       = ui.CubicBezier(0.22, 1, 0.36, 1)
	easeIn        = ui.CubicBezier(0.4, 0, 0.8, 0.45)
	quick         = ui.Animation{Duration: 160 * time.Millisecond, Ease: easeOut}
	settle        = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.09}}
	controlMotion = ui.Animate(&ui.Transition{Animation: quick, Colors: true, Pose: true, Opacity: true})
	springPose    = ui.Animate(&ui.Transition{Animation: settle, Pose: true})
	sidebarSlide  = ui.Animate(&ui.Transition{Animation: settle, Match: sidebarSelection{}})
	settingsSlide = ui.Animate(&ui.Transition{Animation: settle, Match: settingsSelection{}})
	pageSlide     = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: easeOut}, Match: pageSelection{}})
	fadeText      = ui.ContentTransition{Animation: quick}
	countMotion   = ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: 225 * time.Millisecond, Ease: easeOut}}
	galleryMotion = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 235 * time.Millisecond, Ease: easeOut}, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0.25), s.Y(9)),
	)
	dialogMotion = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 355 * time.Millisecond, Bounce: 0.065}},
			Pose: true, Opacity: true, ExitDuration: 155 * time.Millisecond, ExitEase: easeIn}),
		s.Enter(s.Scale(0.945), s.Y(16), s.Opacity(0)),
		s.Exit(s.Scale(0.973), s.Y(8), s.Opacity(0)),
	)
)

// Match uses the actual laid-out bounds, so the highlight crosses section
// headers and follows the scroll view without calculating row offsets.
func selectionBackground(transition s.Attr) {
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Background(s.LightDark(s.RGBA(235, 24, 35, 0.11), s.RGBA(255, 70, 75, 0.19))),
		s.Radius(controlRadius), transition).HitTest(func(_, _ float32, _ ui.Rect) bool { return false })
}
