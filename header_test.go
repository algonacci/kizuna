package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TB-001
func TestTrafficLightsCenteredInHeader(t *testing.T) {
	if got := 2*trafficLights.Y + closeButtonHeight; got != headerHeight {
		t.Fatalf("traffic lights take a %d px title bar, header is %d", got, headerHeight)
	}
}

// TB-002, TB-003, T3: the repository selector keeps G from the zoom
// button, still ends on the sidebar's edge, and is centered in the header
// in a window and in full screen alike.
func TestRepositorySelectorClearsWindowControls(t *testing.T) {
	a, _ := appFixture(t)
	a.repo = &repository{Path: "/fixture", Trees: []worktree{{Path: "/fixture", Branch: "main", Main: true}}}
	a.selected = "/fixture"
	for _, w := range []float32{760, 1180} {
		tt := ui.NewTester(a.view, int(w), 600)
		pane := min(320, (w-72)/3)
		for _, bar := range []ui.TitleBar{{}, {Height: headerHeight, Left: 74, Bottom: 34}} {
			tt.SetTitleBar(bar)
			tt.Frame()
			b, ok := tt.Find("Repository selector")
			if !ok {
				t.Fatal("no repository selector")
			}
			if bar.Left > 0 && b.X < bar.Left+headerGap {
				t.Errorf("width %v: selector at x=%v, inside the window controls + G (%v)", w, b.X, bar.Left+headerGap)
			}
			if d := b.X + b.W - pane; d < -1 || d > 1 {
				t.Errorf("width %v, inset %v: selector ends at %v, sidebar at %v", w, bar.Left, b.X+b.W, pane)
			}
			if mid := b.Y + b.H/2; mid < headerHeight/2-1 || mid > headerHeight/2+1 {
				t.Errorf("width %v, inset %v: selector centered at %v", w, bar.Left, mid)
			}
		}
	}
}
