package main

import "github.com/egoist/mygo"

// The title bar every app shares (go-mygo-starter/specification/title-bar-requirements.md).
const (
	headerHeight = 52 // H
	headerGap    = 12 // G, between the window controls and the content
	// closeButtonHeight is AppKit's close button frame, measured on macOS 15.
	closeButtonHeight = 16
)

// trafficLights centers the macOS window controls in the header.
var trafficLights = &mygo.Point{X: 20, Y: (headerHeight - closeButtonHeight) / 2}

// headerInset is the room kept on one side of the header: the window
// controls plus G where they are, nothing where they are not (full screen),
// since Kizuna's toolbar sections pad their own content.
func headerInset(controls float32) float32 {
	if controls > 0 {
		return controls + headerGap
	}
	return 0
}
