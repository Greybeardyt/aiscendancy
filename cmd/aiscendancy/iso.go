package main

import (
	"math"

	"github.com/rewk/aiscendancy/game"
)

// The planetary display's chrome, measured on 17np frame 0: each rect is
// the largest solid run of one colour (black for panels 1-3, (12,32,48)
// for 4-5, transparent for the big area) with a clean 1 px ring. Panels
// 1-3 match planind/planres/planpro's 108x100 canvas, the big area 17np
// frame 4 (626x358).
var (
	panels = [5]rect{
		orig(7, 7, 115, 107),
		orig(123, 7, 231, 107),
		orig(239, 7, 347, 107),
		orig(355, 7, 455, 107),
		orig(463, 7, 633, 107),
	}
	planetArea = orig(7, 115, 633, 473)
)

// A planitem tile is 68x52 original px, the square's diamond in its
// bottom 34 rows, origin at the diamond's top vertex. Native px.
const (
	halfW = 34 * zoom // diamond half-width
	halfH = 17 * zoom // diamond half-height
)

// gridCentre is G, cell (5,5)'s diamond centre: orig (410,297) on a 4:3
// canvas, measured on DOSBox captures (34x17 steps centred there). In
// widescreen it shifts right by half the extra width so the globe stays
// in the same place relative to the grown view. Native px.
func gridCentre() (float64, float64) {
	gx, gy := float64(zoom*410), float64(zoom*297)
	if pad := screenW - baseW; pad > 0 {
		gx += float64(pad) / 2
	}
	return gx, gy
}

// grid maps a planet's cells to the screen and back.
type grid struct {
	gx, gy float64 // G
	cells  map[game.Cell]bool
}

func newGrid(size int) *grid {
	g := &grid{cells: map[game.Cell]bool{}}
	g.gx, g.gy = gridCentre()
	for _, c := range game.Layout(size) {
		g.cells[c] = true
	}
	return g
}

// Centre is the screen centre of cell c's diamond: x grows with i-j, y with
// i+j, cell (5,5) at G.
func (g *grid) Centre(c game.Cell) (float64, float64) {
	gx, gy := gridCentre()
	return gx + float64((c.I-c.J)*halfW), gy + float64((c.I+c.J-2*game.Centre)*halfH)
}

// CellAt inverts Centre: with u = dx/halfW, v = dy/halfH from G, i =
// 5+(u+v)/2, j = 5+(v-u)/2; the diamond |u|+|v| <= 1 is the unit square
// around the cell, so rounding both picks it.
func (g *grid) CellAt(x, y float64) (game.Cell, bool) {
	gx, gy := gridCentre()
	u, v := (x-gx)/halfW, (y-gy)/halfH
	c := game.Cell{
		I: int(math.Floor(game.Centre + (u+v)/2 + 0.5)),
		J: int(math.Floor(game.Centre + (v-u)/2 + 0.5)),
	}
	return c, g.cells[c]
}

// The ten orbit slots: a flat 2x5 grid of 70x70 cells at the big area's
// left, origins orig (14+70c, 119+70r), measured on a full colony's
// capture (planitem frames 22-30 are 70x70 centred at (35,35)). Slot k is
// column k%2, row k/2 (row-major assumed). Native px.
const (
	slotSize = 70 * zoom
	slotHalf = slotSize / 2
	slotX0   = 14 * zoom
	slotY0   = 119 * zoom
)

// slotCentre is orbit slot k's cell centre.
func slotCentre(k int) (float64, float64) {
	return float64(slotX0 + slotHalf + slotSize*(k%2)), float64(slotY0 + slotHalf + slotSize*(k/2))
}

// inSlotCell reports whether (x,y) lies in the slotSize cell centred on (cx,cy).
func inSlotCell(x, y, cx, cy float64) bool {
	return math.Abs(x-cx) < slotHalf && math.Abs(y-cy) < slotHalf
}

// inDiamond reports whether (x,y) lies in the halfW x halfH diamond centred on (cx,cy).
func inDiamond(x, y, cx, cy float64) bool {
	return math.Abs(x-cx)/halfW+math.Abs(y-cy)/halfH <= 1
}

// SlotAt finds the orbit slot whose cell holds (x,y).
func SlotAt(x, y float64) (int, bool) {
	for k := 0; k < game.OrbitSlots; k++ {
		if cx, cy := slotCentre(k); inSlotCell(x, y, cx, cy) {
			return k, true
		}
	}
	return 0, false
}

// planetInfo is the extra facts box in the top row, empty in 4:3.
var planetInfo rect

// planetChromeSplit is the left edge of the project panel in the 17np
// frame (original x 463, native): the left chrome stays, the project
// panel and right border move with the widescreen pad.
const planetChromeSplit = 463 * zoom

// applyPlanetLayout sets the colony screen's rects for the current
// width. 4:3 (pad 0) is the original; widescreen grows the view, shifts
// the project panel to the right edge, and opens planetInfo in the gap.
func applyPlanetLayout(pad int) {
	panels = [5]rect{
		orig(7, 7, 115, 107),
		orig(123, 7, 231, 107),
		orig(239, 7, 347, 107),
		orig(355, 7, 455, 107),
		orig(463, 7, 633, 107),
	}
	planetArea = orig(7, 115, 633, 473)
	planetInfo = rect{}
	projColX1 = 1258
	dlgBox = orig(152, 120, 488, 376)
	dlgBar = orig(160, 120+217, 480, 120+248)
	pickFull = rect{8, 8, 1272, 952}
	if pad > 0 {
		planetArea = growRight(planetArea, pad)
		panels[4] = shiftX(panels[4], pad)
		gap := 8 * zoom
		planetInfo = rect{panels[3].X1 + gap, panels[3].Y0, panels[4].X0 - gap, panels[3].Y1}
		projColX1 = screenW - (baseW - 1258)
		dlgBox = shiftX(orig(152, 120, 488, 376), pad/2)
		dlgBar = shiftX(orig(160, 120+217, 480, 120+248), pad/2)
		pickFull = rect{8, 8, screenW - 8, screenH - 8}
	}
	queueX0 = projColX1 - queueIconW
	queueY1 = planetArea.Y1 - 12*zoom - 4
	queueRows = (queueY1 - queueY0 + queueGap) / (queueH + queueGap)
	cancelRect = rect{panels[4].X0 + 4, panels[4].Y0 + 4, panels[4].X0 + 26, panels[4].Y0 + 26}
}
