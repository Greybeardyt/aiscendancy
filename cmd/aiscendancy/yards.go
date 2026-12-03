package main

import (
	"errors"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// The colony screen's Shipyards box (game/yards.go): one row per Shipyard
// in orbit, the ships in progress first (name, days left: a click asks
// to cancel), then the free yards (a click opens the ship designer, its
// Build starting the ship there), then the yard the main project holds
// with a structure. It stands right of the orbit column, above the
// status line; only on the player's colony with a Shipyard.

// Box geometry, native px.
const (
	yardBoxW    = 330
	yardTitleH  = 30
	yardRowH    = 26
	yardPadX    = 10
	yardPadBot  = 8
	yardMaxRows = 6
	yardAllW    = 88
	yardAllHit  = -2 // yardAt: the Build all button, not a row
)

// yardRow is one line: a ship in progress (pj), a free yard, or the yard
// the main project's structure keeps (busy).
type yardRow struct {
	pj   *game.Project
	free bool
	busy *game.Project
}

// yardRows are c's rows, nil without a Shipyard (or a colony).
func yardRows(c *game.Colony) []yardRow {
	if c == nil || c.Shipyards() == 0 {
		return nil
	}
	n := c.Shipyards()
	var rows []yardRow
	for _, pj := range c.ShipProjects() {
		rows = append(rows, yardRow{pj: pj})
	}
	for range c.FreeYards() {
		rows = append(rows, yardRow{free: true})
	}
	if len(rows) < n && c.Running() && c.Project.Item != game.Ship {
		rows = append(rows, yardRow{busy: c.Project})
	}
	return rows[:min(len(rows), yardMaxRows)]
}

// yardBox is the box for n rows.
func yardBox(n int) rect {
	x0 := slotX0 + 2*slotSize + 4*zoom
	y1 := planetArea.Y1 - 12*zoom - 10
	return rect{x0, y1 - yardTitleH - n*yardRowH - yardPadBot, x0 + yardBoxW, y1}
}

// yardRowRect is row k's band in box b.
func yardRowRect(b rect, k int) rect {
	y0 := b.Y0 + yardTitleH + k*yardRowH
	return rect{b.X0 + 4, y0, b.X1 - 4, y0 + yardRowH}
}

// yardAllRect is the Build all button on b's title row, right-aligned,
// so the box grows no taller (it already kisses the globe at 4:3).
func yardAllRect(b rect) rect {
	x1 := b.X1 - 6
	y0 := b.Y0 + 5
	return rect{x1 - yardAllW, y0, x1, y0 + yardTitleH - 8}
}

// yardAllErr is why Build all cannot start a ship now, nil when at least
// one free yard can take one (the same refusal as a free row).
func yardAllErr(e *game.Empire, c *game.Colony) error {
	if c == nil || c.FreeYards() == 0 {
		if c != nil && c.Running() && c.Project.Item != game.Ship {
			return fmt.Errorf("the main project builds %s first", projectName(c.Project))
		}
		return errors.New("no free yard")
	}
	return yardFreeErr(e, c)
}

// yardAt is the row under (x,y), −1 none; inBox: inside the box at all.
func (s *planetScreen) yardAt(x, y float64) (k int, inBox bool) {
	rows := yardRows(s.col)
	if len(rows) == 0 || s.veiled {
		return -1, false
	}
	b := yardBox(len(rows))
	if !b.has(x, y) {
		return -1, false
	}
	if yardAllRect(b).has(x, y) {
		return yardAllHit, true
	}
	for k := range rows {
		if yardRowRect(b, k).has(x, y) {
			return k, true
		}
	}
	return -1, true
}

// yardShipName is a ship in progress's name: its own, else its class.
func yardShipName(pj *game.Project) string {
	if pj.ShipName != "" {
		return pj.ShipName
	}
	return projectName(pj)
}

// yardFreeErr is why a free yard cannot take a ship now (the fleet cap,
// workers, research), nil when it can.
func yardFreeErr(e *game.Empire, c *game.Colony) error {
	var err error = errors.New("no free orbit slot")
	for slot := range game.OrbitSlots {
		if err = e.CanStartShip(c, slot); err == nil {
			return nil
		}
	}
	return err
}

// drawYards paints the box, the hovered row lit, and the yard ships
// rising in their orbit slots.
func (s *planetScreen) drawYards(a *app, sc *ebiten.Image) {
	if s.col == nil {
		return
	}
	for _, pj := range s.col.Yards {
		if pj.Slot < 0 || pj.Slot >= game.OrbitSlots || s.orbitVeiled {
			continue
		}
		x, y := slotCentre(pj.Slot)
		drawProjectPicOf(a, sc, s.col, pj, x, y, slotSize-4*zoom, slotSize-4*zoom)
		strokeSquare(sc, x, y, yellow, zoom)
	}
	rows := yardRows(s.col)
	if len(rows) == 0 || s.veiled {
		return
	}
	b := yardBox(len(rows))
	fillRectWith(sc, b, color.RGBA{8, 24, 36, 225})
	strokeRect(sc, b, color.RGBA{70, 140, 150, 255})
	if s.yardOn >= 0 && s.yardOn < len(rows) {
		fillRectWith(sc, yardRowRect(b, s.yardOn), color.RGBA{30, 80, 90, 200})
	}
	all := yardAllRect(b)
	if s.yardOn == yardAllHit {
		fillRectWith(sc, all, recentArmedWash)
		strokeRect(sc, all, recentArmedColour)
	} else {
		strokeRect(sc, all, color.RGBA{70, 140, 150, 180})
	}
}

// yardText writes the box's title and rows.
func (s *planetScreen) yardText(a *app, frame *ebiten.Image) {
	rows := yardRows(s.col)
	if len(rows) == 0 || s.veiled {
		return
	}
	c := s.col
	b := yardBox(len(rows))
	x := float64(b.X0 + yardPadX)
	w := float64(b.X1-b.X0) - 2*yardPadX
	all := yardAllRect(b)
	title := fmt.Sprintf("SHIPYARDS  %d of %d building", len(c.ShipProjects()), c.Shipyards())
	tw := float64(all.X0-b.X0-yardPadX) - 8
	ui.Print(frame, fitWidth(title, tw, smallFace), smallFace, x, float64(b.Y0+8), footColour)
	allCol := color.RGBA{120, 220, 140, 255}
	switch {
	case yardAllErr(a.e, c) != nil:
		allCol = dim(textColour, 0.55)
	case s.yardOn == yardAllHit:
		allCol = recentArmedColour
	}
	label := "Build all"
	ui.Print(frame, label, smallFace, float64(all.X0+all.X1)/2-ui.Width(label, smallFace)/2, float64(all.Y0+2), allCol)
	freeErr := yardFreeErr(a.e, c)
	for k, r := range rows {
		rr := yardRowRect(b, k)
		y := float64(rr.Y0 + 4)
		num := fmt.Sprintf("%d", k+1)
		ui.Print(frame, num, smallFace, x, y, dim(textColour, 0.7))
		lx := x + 22
		col := textColour
		if k == s.yardOn {
			col = yellow
		}
		switch {
		case r.pj != nil:
			days := shipDays(c, r.pj)
			dw := ui.Width(days, smallFace)
			ui.Print(frame, days, smallFace, float64(rr.X1-yardPadX)-dw, y, col)
			ui.Print(frame, fitWidth(yardShipName(r.pj), float64(rr.X1-yardPadX)-dw-lx-12, smallFace), smallFace, lx, y, col)
		case r.free && freeErr == nil:
			if k != s.yardOn {
				col = color.RGBA{120, 220, 140, 255}
			}
			ui.Print(frame, "free - click: Build Ship", smallFace, lx, y, col)
		case r.free:
			ui.Print(frame, fitWidth("free - "+freeErr.Error(), w-22, smallFace), smallFace, lx, y, dim(textColour, 0.6))
		case r.busy != nil:
			ui.Print(frame, fitWidth("main slot: "+projectName(r.busy), w-22, smallFace), smallFace, lx, y, dim(textColour, 0.6))
		}
	}
}

// yardLine is the status line over row k.
func (s *planetScreen) yardLine(a *app, k int) string {
	rows := yardRows(s.col)
	if k < 0 || k >= len(rows) {
		return ""
	}
	switch r := rows[k]; {
	case r.pj != nil:
		return fmt.Sprintf("%s: %d of %d industry, %s (click: cancel it)", yardShipName(r.pj), r.pj.Progress, r.pj.Cost(), shipDays(s.col, r.pj))
	case r.free:
		if err := yardFreeErr(a.e, s.col); err != nil {
			return "free yard - " + err.Error()
		}
		return "free yard: click to design and build a ship here (each yard gets the colony's full industry)"
	case r.busy != nil:
		return fmt.Sprintf("the main project builds %s: this yard takes ships once it is done", projectName(r.busy))
	}
	return ""
}

// yardAllLine is the status line over the Build all button.
func (s *planetScreen) yardAllLine(a *app) string {
	if err := yardAllErr(a.e, s.col); err != nil {
		return "Build all - " + err.Error()
	}
	n := s.col.FreeYards()
	if n == 1 {
		return "Build all: click to design a ship and start it in the free yard"
	}
	return fmt.Sprintf("Build all: click to design a ship and start it in all %d free yards", n)
}

// clickYardAll opens the designer so Build fills every free yard.
func (s *planetScreen) clickYardAll(a *app) (screen, error) {
	if err := yardAllErr(a.e, s.col); err != nil {
		return nil, err
	}
	a.uiClick()
	return newDesignScreenForAll(s.col, freshTemplate()), nil
}

// clickYard acts on row k: a ship asks to cancel, a free yard opens the
// designer, the main project's yard says why not.
func (s *planetScreen) clickYard(a *app, k int) (screen, error) {
	rows := yardRows(s.col)
	if k < 0 || k >= len(rows) {
		return nil, nil
	}
	switch r := rows[k]; {
	case r.pj != nil && r.pj == s.col.Project:
		s.askCancel()
	case r.pj != nil:
		s.askCancelYard(r.pj)
	case r.free:
		if err := yardFreeErr(a.e, s.col); err != nil {
			return nil, err
		}
		a.uiClick()
		return newDesignScreenFor(s.col, freshTemplate()), nil
	case r.busy != nil:
		return nil, fmt.Errorf("the main project builds %s first", projectName(r.busy))
	}
	return nil, nil
}

// yardInSlot is the yard ship rising in orbit slot k, nil none.
func (s *planetScreen) yardInSlot(k int) *game.Project {
	if s.col == nil {
		return nil
	}
	for _, pj := range s.col.Yards {
		if pj.Slot == k {
			return pj
		}
	}
	return nil
}

// askCancelYard puts up the cancel question for the yard ship pj.
func (s *planetScreen) askCancelYard(pj *game.Project) {
	left := "no industry: it never ends"
	if d, ok := s.col.ShipDaysLeft(pj); ok {
		left = fmt.Sprintf("%d days left (%d of %d industry done)", d, pj.Progress, pj.Cost())
	} else if s.col.ShipBlockaded() {
		left = fmt.Sprintf("blockaded (%d of %d industry done)", pj.Progress, pj.Cost())
	}
	where := fmt.Sprintf("Building %s in orbit slot %d", yardShipName(pj), pj.Slot)
	s.confirm = &prompt{[]string{where, left, "Cancel it? Its industry is lost."}, "Yes, cancel", "No (Esc)"}
	s.doomed, s.projAsk, s.refitAsk, s.scrapAsk = pj, false, nil, nil
}
