package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/ui"
)

// The fleet list's order box: a sixth stacked box under the filters
// (the chrome's blank band above the news), "N selected" over two
// buttons, Navigate... (N: the starmap pick, the selection sent as a
// convoy, navClick's path) and Stop (X: cancelOrders), dim with nothing
// selected.

const (
	actNone = iota
	actNavigate
	actStop
	actLeave
)

// fleetActBox is the order box: box 4 moved one pitch (39 original px)
// down, clear of newsBox.
func fleetActBox() rect {
	b := mapStack[4]
	d := 39 * zoom
	return rect{b.X0, b.Y0 + d, b.X1, b.Y1 + d}
}

// fleetActAt is the order button under (x, y): line 1's halves, or
// Leave orbit on the line under them when that control is shown.
func fleetActAt(x, y float64) int {
	b := fleetActBox()
	if !b.has(x, y) {
		return actNone
	}
	y0 := float64(b.Y0 + padY)
	if y >= y0+2*filterLineH && y < y0+3*filterLineH {
		return actLeave
	}
	if y < y0+filterLineH {
		return actNone
	}
	if x < float64(b.X0+b.X1)/2 {
		return actNavigate
	}
	return actStop
}

// pressAct runs order button t; with nothing selected it only tells.
func (s *fleetScreen) pressAct(a *app, t int) {
	s.prune(a.e)
	if t != actNone && len(s.selectedShips()) == 0 {
		a.toastFor("select ships first (click, Ctrl/Shift+click, Ctrl+A)", true)
		return
	}
	switch t {
	case actNavigate:
		a.uiClick()
		s.failNav(a)
	case actStop:
		s.cancelOrders(a)
	case actLeave:
		if !slicesContainsOrbit(s.selectedShips()) {
			return
		}
		a.uiClick()
		s.doLeaveOrbit(a)
	}
}

// drawActs writes the order box.
func (s *fleetScreen) drawActs(frame *ebiten.Image) {
	b := fleetActBox()
	n := len(s.selectedShips())
	x0, y0 := float64(b.X0+padX), float64(b.Y0+padY)
	head := "nothing selected"
	switch n {
	case 0:
	case 1:
		head = "1 ship selected"
	default:
		head = fmt.Sprintf("%d ships selected", n)
	}
	ui.Print(frame, head, smallFace, x0, y0, textColour)
	col := func(t int) color.RGBA {
		switch {
		case n == 0:
			return dim(textColour, 0.45)
		case s.actHover == t:
			return yellow
		}
		return lighten(textColour, 0.4)
	}
	ui.Print(frame, "[Navigate...] N", bigFace, x0, y0+filterLineH+2, col(actNavigate))
	ui.Print(frame, "[Stop] X", bigFace, float64(b.X0+b.X1)/2+float64(padX), y0+filterLineH+2, col(actStop))
	if slicesContainsOrbit(s.selectedShips()) {
		ui.Print(frame, "[Leave orbit] L", bigFace, x0, y0+2*filterLineH+2, col(actLeave))
	}
}
