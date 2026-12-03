package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/rewk/aiscendancy/ui"
)

// The Controls tab: a scrollable list of rebindable actions. Click a
// row, then press a key to bind it; Esc cancels the listen. A conflict
// in the same context swaps the two keys. Defaults restores the
// left-hand cluster. 1–9 stay reserved for fleet groups.

const (
	ctrlRowH    = 36
	ctrlListTop = 80
)

// The Defaults button, left of Cancel; applyLayout keeps it with the box.
var setReset = rect{setBox.X0 + 24, setBox.Y1 - 28 - setBtnH, setBox.X0 + 24 + setBtnW, setBox.Y1 - 28}

func init() { layoutSetButtons() }

func layoutSetButtons() {
	y0, y1 := setBox.Y1-28-setBtnH, setBox.Y1-28
	setReset = rect{setBox.X0 + 24, y0, setBox.X0 + 24 + setBtnW, y1}
	setCancel = rect{setBox.X0 + setW/2 - setBtnW/2, y0, setBox.X0 + setW/2 + setBtnW/2, y1}
	setDone = rect{setBox.X1 - 24 - setBtnW, y0, setBox.X1 - 24, y1}
}

func ctrlList() rect {
	return rect{setBox.X0 + 24, setBox.Y0 + ctrlListTop, setBox.X1 - 24, setReset.Y0 - 12}
}

func ctrlVisible() int {
	r := ctrlList()
	n := (r.Y1 - r.Y0) / ctrlRowH
	if n < 1 {
		return 1
	}
	return n
}

type ctrlRow struct {
	head string
	id   bindID
}

func ctrlRows() []ctrlRow {
	return []ctrlRow{
		{head: "Views"},
		{id: bindPlanets}, {id: bindShips}, {id: bindResearch}, {id: bindSpecies}, {id: bindGalaxy},
		{head: "Global"},
		{id: bindEndDay}, {id: bindBack}, {id: bindLog}, {id: bindStats}, {id: bindHelp},
		{id: bindSettings}, {id: bindMusic}, {id: bindQuickSave}, {id: bindQuickLoad},
		{id: bindFullscreen}, {id: bindScreenshot},
		{head: "System and map"},
		{id: bindNavigate}, {id: bindCancelOrder}, {id: bindLeaveOrbit}, {id: bindAuto}, {id: bindFire}, {id: bindAutoAttack},
		{id: bindShields}, {id: bindGrid}, {id: bindElevation}, {id: bindResetCam}, {id: bindLanes},
		{head: "Research"},
		{id: bindQueue}, {id: bindQueueLeft}, {id: bindQueueRight}, {id: bindTreeTable}, {id: bindResCurrent},
	}
}

func ctrlClamp(off int) int {
	n, vis := len(ctrlRows()), ctrlVisible()
	max := n - vis
	if max < 0 {
		max = 0
	}
	if off < 0 {
		return 0
	}
	if off > max {
		return max
	}
	return off
}

func (p *settingsPanel) ctrlScroll(d int) {
	p.keyOff = ctrlClamp(p.keyOff + d)
}

func (a *app) controlsListen() {
	p := a.setUp
	if p == nil || p.listen == bindNone {
		return
	}
	if keyJustPressed(ebiten.KeyEscape) {
		p.listen = bindNone
		a.uiCancel()
		return
	}
	for _, k := range justPressedKeys() {
		if k == ebiten.KeyEscape || modifierKey(k) {
			continue
		}
		swapped, err := a.setBind(p.listen, k)
		p.listen = bindNone
		if err != nil {
			a.toastFor(err.Error(), true)
			a.uiCancel()
			return
		}
		a.uiClick()
		if swapped != bindNone {
			a.toastFor("swapped with "+bindMeta[swapped].label, false)
		}
		return
	}
}

func (a *app) controlsInput(press bool, x, y, wy float64) {
	p := a.setUp
	if p == nil {
		return
	}
	if wy != 0 {
		p.ctrlScroll(notch(wy, 3))
	}
	if press && setReset.has(x, y) {
		a.uiClick()
		a.resetBinds()
		p.listen = bindNone
		a.toastFor("keys reset to defaults", false)
		return
	}
	if !press {
		return
	}
	list := ctrlList()
	if !list.has(x, y) {
		p.listen = bindNone
		return
	}
	vis := ctrlVisible()
	rows := ctrlRows()
	row := p.keyOff + int(y-float64(list.Y0))/ctrlRowH
	if row < p.keyOff || row >= p.keyOff+vis || row >= len(rows) {
		return
	}
	if rows[row].head != "" {
		return
	}
	a.uiClick()
	p.listen = rows[row].id
}

func (a *app) drawControls(frame *ebiten.Image, mx, my float64) {
	p := a.setUp
	if p == nil {
		return
	}
	list := ctrlList()
	fillRectWith(frame, list, color.RGBA{0, 0, 0, 80})
	vector.StrokeRect(frame, float32(list.X0), float32(list.Y0), float32(list.X1-list.X0), float32(list.Y1-list.Y0), 1, btnDark, false)
	rows := ctrlRows()
	vis := ctrlVisible()
	p.keyOff = ctrlClamp(p.keyOff)
	km := a.keymap()
	mid := func(r rect) float64 { return float64(r.Y0+r.Y1)/2 - bigFace.Size*1.25/2 }
	for i := 0; i < vis && p.keyOff+i < len(rows); i++ {
		row := rows[p.keyOff+i]
		y0 := list.Y0 + i*ctrlRowH
		r := rect{list.X0, y0, list.X1, y0 + ctrlRowH}
		if row.head != "" {
			ui.Print(frame, row.head, bigFace, float64(r.X0+12), mid(r), footColour)
			continue
		}
		hot := r.has(mx, my) || p.listen == row.id
		if hot {
			fillRectWith(frame, r, color.RGBA{40, 40, 20, 160})
		}
		ui.Print(frame, bindMeta[row.id].label, bigFace, float64(r.X0+12), mid(r), textColour)
		val := keyLabel(km[row.id])
		col := textColour
		if km.conflict(row.id) {
			col = color.RGBA{220, 80, 80, 255}
		}
		if p.listen == row.id {
			val = "press a key…"
			col = yellow
		}
		ui.Print(frame, val, bigFace, float64(r.X1-16)-ui.Width(val, bigFace), mid(r), col)
	}
	note := "1–9 are fleet groups and stay reserved. Click a line, then press a key."
	ui.Print(frame, note, smallFace, float64(list.X0), float64(list.Y1+2), dim(textColour, 0.7))
	drawButton(frame, setReset, "Defaults", setReset.has(mx, my))
}
