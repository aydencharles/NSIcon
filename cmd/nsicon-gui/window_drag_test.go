package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestContentWindowDrag(t *testing.T) {
	tt := settingsView(t, desktopOptions{})
	center := func(label string) ui.Point {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		return r.Center()
	}
	drag := func(area string, p ui.Point) {
		t.Helper()
		before := tt.WindowDrags()
		tt.Drag(p, ui.Point{X: p.X + 20, Y: p.Y + 12})
		if tt.WindowDrags() != before+1 {
			t.Errorf("%s did not start a window drag at %v", area, p)
		}
	}
	checkControls := func(labels ...string) {
		t.Helper()
		for _, label := range labels {
			if tt.DragRegionAt(center(label)) {
				t.Errorf("%s should handle its own input", label)
			}
		}
	}

	drag("toolbar padding", ui.Point{X: 600, Y: 20})
	drag("side margin", ui.Point{X: railWidth + 10, Y: 245})
	drag("gallery", ui.Point{X: 500, Y: 115})
	drag("cover", ui.Point{X: 290, Y: 180})
	drag("footer", ui.Point{X: 500, Y: 560})
	checkControls("Search", "Sync catalog", "Open folder", "Next page", "Copy 0100000000000000", "Download 0100000000000000")
	before := center("Game 00")
	tt.Scroll(ui.Point{X: 300, Y: 215}, 0, 50)
	tt.Advance(time.Second)
	if center("Game 00").Y >= before.Y {
		t.Error("gallery did not scroll")
	}

	clickGuide(t, tt, "Downloaded")
	drag("empty state", ui.Point{X: 500, Y: 200})
	clickGuide(t, tt, "Settings")
	drag("settings pane", ui.Point{X: 500, Y: 110})
	checkControls("Close settings", "Dark", "System default")
}
