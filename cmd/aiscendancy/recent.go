package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// The recent buildings bar (greybord): a 2-wide grid of small icons on
// the colony screen's right, under the project buttons, of the surface
// buildings the player last started or queued (most recent first, a
// building once, recentMax at most; the colonies' running and queued
// surface buildings fill the rest). A click arms one: the placement mode
// (placing.go) with it, so each click on an accepting square starts or
// queues it, the mode staying; the armed icon, a right click or Esc end
// it. An icon whose building no free square accepts is faded, its click
// says why. Kept across colonies and games in the config
// ("recent-builds"). The queue stack below gives up rows to it.

const (
	recentMax          = 8
	recentCols         = 2
	recentW, recentH   = 35, 30
	recentGap          = 2
	recentTop          = 6 // below the last project button
	recentQueueClear   = 6 // above the queue stack's top row
	recentTipPad       = 4
	recentConfigKey    = "recent-builds"
	recentConfigSep    = ","
	recentMinQueueRows = 1
)

// recentArmedColour is the armed icon's frame: a soft sky blue, not the
// running project's yellow; recentArmedWash its faint fill (premultiplied).
var (
	recentArmedColour = color.RGBA{130, 200, 255, 255}
	recentArmedWash   = color.RGBA{18, 28, 36, 36}
)

// recentButton is one icon: its building, the colony's verdict (nil: a
// free square accepts it), its cell.
type recentButton struct {
	item game.Item
	err  error
	r    rect
}

// noteBuilt puts it first in the player's recent list (a surface
// building but the Colony Base), deduped, capped; written to the config.
func (a *app) noteBuilt(it game.Item) {
	if !it.Surface() || it == game.ColonyBase {
		return
	}
	if len(a.recent) > 0 && a.recent[0] == it {
		return
	}
	a.recent = pushRecent(a.recent, it)
	if a.configPath != "" {
		_ = writeConfig(a.configPath, map[string]any{recentConfigKey: formatRecent(a.recent)})
	}
}

// pushRecent is list with it first, its old place dropped, cut to
// recentMax.
func pushRecent(list []game.Item, it game.Item) []game.Item {
	out := append(make([]game.Item, 0, recentMax), it)
	for _, x := range list {
		if x != it && len(out) < recentMax {
			out = append(out, x)
		}
	}
	return out
}

// formatRecent and parseRecent are the config's form: item names, comma
// separated; unknown names (and non-surface items) are dropped.
func formatRecent(list []game.Item) string {
	names := make([]string, len(list))
	for i, it := range list {
		names[i] = it.String()
	}
	return strings.Join(names, recentConfigSep)
}

func parseRecent(s string) []game.Item {
	var out []game.Item
	for _, n := range strings.Split(s, recentConfigSep) {
		n = strings.TrimSpace(n)
		for it := game.Item(0); it < game.NumItems; it++ {
			if it.String() == n && it.Surface() && it != game.ColonyBase {
				out = pushRecentLast(out, it)
				break
			}
		}
	}
	return out
}

// pushRecentLast appends it unless listed, up to recentMax.
func pushRecentLast(list []game.Item, it game.Item) []game.Item {
	for _, x := range list {
		if x == it {
			return list
		}
	}
	if len(list) >= recentMax {
		return list
	}
	return append(list, it)
}

// recentItems is the bar's buildings: the recent list, then the player's
// colonies' running and queued surface buildings, those research allows
// only, recentMax at most.
func (a *app) recentItems() []game.Item {
	if a.e == nil {
		return nil
	}
	var out []game.Item
	add := func(it game.Item) {
		if it.Surface() && it != game.ColonyBase && a.e.Research.Allows(it) {
			out = pushRecentLast(out, it)
		}
	}
	for _, it := range a.recent {
		add(it)
	}
	for _, c := range a.e.Colonies {
		if pj := c.Project; pj != nil && !pj.Orbital && pj.Refit == "" {
			add(pj.Item)
		}
		for _, q := range c.Queue {
			if !q.Orbital {
				add(q.Item)
			}
		}
	}
	return out
}

// layoutRecent sets the bar's buttons and the queue rows left below
// them, from the project buttons over it; none off the player's colony.
func (s *planetScreen) layoutRecent(a *app) {
	s.recent, s.qRows = nil, queueRows
	if s.col == nil || a.e == nil {
		return
	}
	items := a.recentItems()
	if len(items) == 0 {
		return
	}
	pl := s.plan()
	free := s.freeSquares(pl)
	y0 := projColY0 + len(s.projectChoices(a))*(projBtnH+projBtnGap) + recentTop
	x0 := projColX1 - recentCols*recentW - (recentCols-1)*recentGap
	for i, it := range items {
		col, row := i%recentCols, i/recentCols
		x, y := x0+col*(recentW+recentGap), y0+row*(recentH+recentGap)
		s.recent = append(s.recent, recentButton{it, s.surfaceVerdict(a, it, pl, free), rect{x, y, x + recentW, y + recentH}})
	}
	bottom := s.recent[len(s.recent)-1].r.Y1 + recentQueueClear
	s.qRows = max(recentMinQueueRows, min(queueRows, (queueY1-bottom+queueGap)/(queueH+queueGap)))
}

// surfaceVerdict is nil when a free square of pl offering it accepts it
// (cellVerdict), else the first such square's refusal.
func (s *planetScreen) surfaceVerdict(a *app, it game.Item, pl *game.Planet, free []game.Cell) error {
	var err error = errNoFreeSquare
	for _, c := range free {
		if !pl.Offers(it, c) {
			continue
		}
		e := s.cellVerdict(a, it, c)
		if e == nil {
			return nil
		}
		if err == errNoFreeSquare {
			err = e
		}
	}
	return err
}

// recentAt is the bar's button under native (x,y).
func (s *planetScreen) recentAt(x, y float64) (recentButton, bool) {
	for _, b := range s.recent {
		if b.r.has(x, y) {
			return b, true
		}
	}
	return recentButton{}, false
}

// clickRecent arms it (the placement mode), disarms it when armed, or
// says why no square takes it.
func (s *planetScreen) clickRecent(a *app, b recentButton) error {
	switch {
	case s.placeItem == b.item:
		s.placeItem = game.NoItem
		a.uiCancel()
		return nil
	case b.err != nil:
		return fmt.Errorf("%s: %v", b.item, b.err)
	}
	s.placeItem, s.pick = b.item, nil
	a.uiClick()
	return nil
}

// recentLine is the status line over icon b.
func (s *planetScreen) recentLine(b recentButton) string {
	switch {
	case s.placeItem == b.item:
		return b.item.String() + " - click: stop placing (or right click / Esc)"
	case b.err != nil:
		return b.item.String() + " - " + b.err.Error()
	}
	return b.item.String() + " - click, then click squares to build it"
}

// drawRecent paints the bar: each building small, faded refused, the
// armed one framed recentArmedColour on a wash, the hovered white; and the
// hovered one's name tip's box left of it.
func (s *planetScreen) drawRecent(a *app, sc *ebiten.Image) {
	for _, b := range s.recent {
		fillRect(sc, b.r)
		armed := s.placeItem == b.item
		if armed {
			vector.FillRect(sc, float32(b.r.X0), float32(b.r.Y0), float32(b.r.X1-b.r.X0), float32(b.r.Y1-b.r.Y0), recentArmedWash, false)
		}
		alpha := float32(1)
		if b.err != nil && !armed {
			alpha = 0.35
		}
		drawMiniAlpha(sc, pickerSprite(a, b.item), rect{b.r.X0 + 2, b.r.Y0 + 2, b.r.X1 - 2, b.r.Y1 - 2}, alpha)
		c := dim(textColour, 0.5)
		switch {
		case armed:
			c = recentArmedColour
		case s.recentOn == b.item:
			c = textColour
		}
		strokeRect(sc, b.r, c)
		if armed {
			strokeRect(sc, rect{b.r.X0 + 1, b.r.Y0 + 1, b.r.X1 - 1, b.r.Y1 - 1}, recentArmedColour)
		}
	}
}

// recentTip writes the hovered icon's name in a box left of it.
func (s *planetScreen) recentTip(frame *ebiten.Image) {
	for _, b := range s.recent {
		if b.item != s.recentOn {
			continue
		}
		t := b.item.String()
		w, h := ui.Width(t, smallFace), smallFace.Size*1.3
		x1 := float64(b.r.X0) - 4
		if b.r.X0 > s.recent[0].r.X0 { // the right column: clear the left one
			x1 = float64(s.recent[0].r.X0) - 4
		}
		x0, y0 := x1-w-2*recentTipPad, float64(b.r.Y0+b.r.Y1)/2-h/2
		vector.FillRect(frame, float32(x0), float32(y0), float32(x1-x0), float32(h), color.RGBA{0, 0, 0, 210}, false)
		vector.StrokeRect(frame, float32(x0), float32(y0), float32(x1-x0), float32(h), 1, dim(textColour, 0.6), false)
		ui.Print(frame, t, smallFace, x0+recentTipPad, y0+(h-smallFace.Size)/2-1, textColour)
		return
	}
}

// recentButton is the bar's button for it.
func (s *planetScreen) recentButton(it game.Item) (recentButton, bool) {
	for _, b := range s.recent {
		if b.item == it {
			return b, true
		}
	}
	return recentButton{}, false
}
