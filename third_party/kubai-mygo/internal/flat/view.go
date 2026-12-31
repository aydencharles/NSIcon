package flat

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type color = style.Color

var defaultBlue = style.Hex("#5A76F2")

func rgb(c color) (int, int, int) { return int(c.R), int(c.G), int(c.B) }

func hex(c color) string { r, g, b := rgb(c); return fmt.Sprintf("#%02X%02X%02X", r, g, b) }

type Options struct {
	Size float32
	// Color is a line icon's lines (black by default) or a two-tone icon's accent (#5A76F2 by default).
	Color style.Color
	// Light is the light tone: a two-tone icon's body, and the light parts of a LineDuo line icon. By default it is mixed from Color.
	Light style.Color
	// FillColor is the tone a SolidTint line icon fills its areas with. By default it is mixed from Color.
	FillColor style.Color
	// BadgeColor is the corner badge (a plus, a check, a slash...). By default it takes Color.
	BadgeColor style.Color
	// SemanticBadge inks a line icon's corner badge in its own meaning's color, green for add and red for remove, over BadgeColor.
	SemanticBadge bool
	// Variant is how a line icon is drawn: Outline by default.
	Variant Variant
	// StrokeWidth is a line icon's stroke width: any width above 0, 2 by default.
	StrokeWidth float64
	// Fill is the same as Variant: Fill, kept for older code.
	Fill           bool
	Hovered, Still bool
	// Hover drives the motion from a parent control. Ink follows a changing foreground.
	Hover ui.Reader[bool]
	Ink   ui.Reader[style.Color]
	Label string
}

func (ic *Icon) SVG(o Options, hovered bool) *ui.SVG {
	var p Player
	p.Set(ic, o.variant(), o.StrokeWidth, hovered, true, time.Time{})
	svg, _ := p.Frame(time.Time{}, ic.paint(o))
	return ui.MustParseSVG(svg)
}

// View mounts one retained player per instance. Keep the upstream call
// signature; MyGo 1.0 obtains the owner from the current component.
func (ic *Icon) View(_ *ui.Context, o Options) ui.Element {
	size := o.Size
	if size <= 0 {
		size = 24
	}
	box := ui.Box().Style(style.Width(size), style.Height(size))
	if o.Label != "" {
		box.Label(o.Label)
	}
	if o.Hover != nil || o.Ink != nil {
		ui.Effect(func() {
			if o.Hover != nil {
				o.Hovered = o.Hover.Get()
			}
			if o.Ink != nil {
				o.Color = o.Ink.Get()
			}
			box.Repaint()
		})
	}
	var player Player
	var last *ui.SVG
	var lastPaint Paint
	var wasOn, reduced, moving bool
	return box.Draw(func(pt *ui.Painter, r ui.Rect) {
		now := pt.Now()
		on := o.Hovered || (!o.Still && pt.Hovered())
		still := pt.ReduceMotion()
		opts := o
		theme := pt.Theme()
		opts.Color = theme.Resolve(o.Color)
		opts.Light = theme.Resolve(o.Light)
		opts.FillColor = theme.Resolve(o.FillColor)
		opts.BadgeColor = theme.Resolve(o.BadgeColor)
		paint := ic.paint(opts)
		// Resting poses need no per-frame SVG parsing during parent transitions.
		if last == nil || moving || on != wasOn || reduced != still || paint != lastPaint {
			player.Set(ic, o.variant(), o.StrokeWidth, on, still, now)
			svg, more := player.Frame(now, paint)
			last = ui.MustParseSVG(svg)
			lastPaint, wasOn, reduced, moving = paint, on, still, more
		}
		if moving {
			pt.AnimationFrame()
		}
		pt.Image(last, r, ui.Contain)
	})
}
