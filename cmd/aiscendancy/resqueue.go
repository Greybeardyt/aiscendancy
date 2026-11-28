package main

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// Research queue and the table view. Every tech is visible (the tree
// and the table): locked ones are dimmed but named, with their cost
// and prerequisites. Ctrl+click (or Q) adds a tech and every missing
// prerequisite in a valid order; a second Ctrl+click removes it. When
// the current topic finishes, startNextResearch begins the next
// CanStudy entry (the rules are unchanged: only an available tech
// actually starts). [ and ] move the selected queued tech.

const resTableRowH = 22 // native px, one smallFace line plus a gap

// pruneQueue drops techs that are already known.
func (a *app) pruneQueue() {
	if a.e == nil {
		a.resQueue = nil
		return
	}
	r := a.e.Research
	a.resQueue = slices.DeleteFunc(a.resQueue, func(t game.Tech) bool {
		return t >= game.NumTechs || r.Known[t]
	})
}

// queueIndex is t's 1-based place in the queue, 0 if it is not queued.
func (a *app) queueIndex(t game.Tech) int {
	for i, q := range a.resQueue {
		if q == t {
			return i + 1
		}
	}
	return 0
}

// enqueueTech adds t and its unknown prerequisites in dependency order,
// skipping the current topic and anything already queued. If there is
// no topic, the first available entry starts.
func (a *app) enqueueTech(t game.Tech) {
	if a.e == nil || t >= game.NumTechs {
		return
	}
	r := a.e.Research
	a.pruneQueue()
	if r.Known[t] {
		return
	}
	var add []game.Tech
	seen := map[game.Tech]bool{}
	var walk func(game.Tech)
	walk = func(x game.Tech) {
		if x >= game.NumTechs || r.Known[x] || seen[x] {
			return
		}
		seen[x] = true
		for _, p := range game.Techs[x].Requires {
			walk(p)
		}
		if !r.Known[x] && x != r.Topic && !slices.Contains(a.resQueue, x) {
			add = append(add, x)
		}
	}
	walk(t)
	a.resQueue = append(a.resQueue, add...)
	if r.Topic == game.NoTech {
		a.startNextResearch()
	}
}

// dequeueTech removes t from the queue.
func (a *app) dequeueTech(t game.Tech) {
	a.resQueue = slices.DeleteFunc(a.resQueue, func(q game.Tech) bool { return q == t })
}

// toggleQueue adds t (and its prereqs) or removes it if it is already queued.
func (a *app) toggleQueue(t game.Tech) {
	a.pruneQueue()
	if a.queueIndex(t) > 0 {
		a.dequeueTech(t)
		return
	}
	a.enqueueTech(t)
}

// moveQueue shifts the queued tech t one slot toward the front (dir < 0)
// or the back (dir > 0).
func (a *app) moveQueue(t game.Tech, dir int) {
	a.pruneQueue()
	i := a.queueIndex(t) - 1
	if i < 0 {
		return
	}
	j := i + dir
	if j < 0 || j >= len(a.resQueue) {
		return
	}
	a.resQueue[i], a.resQueue[j] = a.resQueue[j], a.resQueue[i]
}

// startNextResearch begins the first queued tech that CanStudy, after
// dropping known ones. No-op if a topic is already running or none is
// ready. The AI and the original rules still decide what can start.
func (a *app) startNextResearch() {
	if a.e == nil || a.e.Research == nil {
		return
	}
	a.pruneQueue()
	r := a.e.Research
	if r.Topic != game.NoTech {
		return
	}
	for _, t := range a.resQueue {
		if r.CanStudy(t) {
			if err := a.e.Study(t); err == nil {
				return
			}
		}
	}
}

// reqNames is t's prerequisite names, joined, or "".
func reqNames(t game.Tech) string {
	reqs := game.Techs[t].Requires
	if len(reqs) == 0 {
		return ""
	}
	names := make([]string, len(reqs))
	for i, p := range reqs {
		names[i] = p.String()
	}
	return strings.Join(names, ", ")
}

// techStatus is a short locked / available / researching / known label.
func techStatus(r *game.Research, t game.Tech, rate int) string {
	switch {
	case r.Known[t]:
		return "Researched"
	case r.Topic == t:
		d := r.Days(t, rate)
		if d == 1 {
			return "researching, 1 day"
		}
		if d < 0 {
			return "researching, no research"
		}
		return fmt.Sprintf("researching, %d days", d)
	case r.CanStudy(t):
		return "available"
	}
	return "locked"
}

// tableOrder is every tech, by tree level then index.
func tableOrder() []game.Tech {
	out := make([]game.Tech, game.NumTechs)
	for t := range game.NumTechs {
		out[t] = t
	}
	slices.SortStableFunc(out, func(a, b game.Tech) int {
		if d := resTree[a].level - resTree[b].level; d != 0 {
			return d
		}
		return int(a) - int(b)
	})
	return out
}

var resTableOrder = tableOrder()

func resTableRowHgt() float64 { return resTableRowH }

func resTableTop() float64 { return float64(resArea.Y0 + padY) }

func resTableRowsN() int {
	h := float64(resArea.Y1-padY) - resTableTop()
	return max(1, int(h/resTableRowHgt()))
}

func (s *researchScreen) clampTable() {
	s.tableOff = max(0, min(s.tableOff, max(0, int(game.NumTechs)-resTableRowsN())))
}

func (s *researchScreen) tableRow(y float64) int {
	if y < resTableTop() || y >= float64(resArea.Y1-padY) {
		return -1
	}
	r := int((y - resTableTop()) / resTableRowHgt())
	if r < 0 || r >= resTableRowsN() {
		return -1
	}
	i := s.tableOff + r
	if i < 0 || i >= len(resTableOrder) {
		return -1
	}
	return i
}

func (s *researchScreen) tableAt(y float64) (game.Tech, bool) {
	i := s.tableRow(y)
	if i < 0 {
		return game.NoTech, false
	}
	return resTableOrder[i], true
}

func (s *researchScreen) tableInput(a *app, x, y float64, press bool, wy float64) {
	if wy != 0 && resArea.has(x, y) {
		if wy < 0 {
			s.tableOff++
		} else {
			s.tableOff--
		}
		s.clampTable()
	}
	if keyJustPressed(ebiten.KeyArrowDown) {
		s.tableOff++
		s.clampTable()
	}
	if keyJustPressed(ebiten.KeyArrowUp) {
		s.tableOff--
		s.clampTable()
	}
	if keyJustPressed(ebiten.KeyPageDown) {
		s.tableOff += resTableRowsN()
		s.clampTable()
	}
	if keyJustPressed(ebiten.KeyPageUp) {
		s.tableOff -= resTableRowsN()
		s.clampTable()
	}
	if keyJustPressed(ebiten.KeyHome) {
		s.tableOff = 0
	}
	t, ok := game.NoTech, false
	s.unlock = nil
	if resArea.has(x, y) {
		t, ok = s.tableAt(y)
	}
	s.hover = game.NoTech
	if ok {
		s.hover = t
	}
	if t := s.shown(a.e.Research); t < game.NumTechs && resBox.has(x, y) {
		dlines := detail(a.e.Research, t, a.e.ResearchRate())
		for _, u := range unlockRows(a, t, unlockTop(len(dlines)-1), unlockBottom()) {
			if u.hovered(x, y) {
				s.unlock = &u.unlock
				break
			}
		}
	}
	if press && resArea.has(x, y) {
		s.click(a, t, ok)
	}
}

// queueStrip is the bottom of the tree/table area reserved for the
// queue list when anything is queued.
func queueStrip() rect {
	h := int(smallFace.Size*1.25*2) + padY
	return rect{resArea.X0, resArea.Y1 - h, resArea.X1, resArea.Y1}
}

func (a *app) queueShown() bool { return len(a.resQueue) > 0 }

// queueChipRects are the numbered short labels in the strip, left to right.
func (a *app) queueChipRects() []rect {
	if !a.queueShown() {
		return nil
	}
	r := queueStrip()
	x := float64(r.X0 + padX)
	y0, y1 := r.Y0+2, r.Y1-2
	maxW := float64(r.X1-padX) - x
	var out []rect
	for i, t := range a.resQueue {
		label := fmt.Sprintf("%d. %s", i+1, t.String())
		w := ui.Width(label, smallFace) + 10
		if x+w > float64(r.X0)+maxW && i > 0 {
			break
		}
		out = append(out, rect{int(x), y0, int(x + w), y1})
		x += w + 6
	}
	return out
}

func (a *app) queueChipAt(x, y float64) (game.Tech, bool) {
	if !a.queueShown() {
		return game.NoTech, false
	}
	for i, r := range a.queueChipRects() {
		if r.has(x, y) && i < len(a.resQueue) {
			return a.resQueue[i], true
		}
	}
	return game.NoTech, false
}

func (s *researchScreen) handleQueueKeys(a *app) {
	if a.bindDown(bindQueue) {
		if t := s.shown(a.e.Research); t < game.NumTechs && !a.e.Research.Known[t] {
			a.toggleQueue(t)
			a.uiClick()
		}
	}
	if t := s.sel; t < game.NumTechs && a.queueIndex(t) > 0 {
		if a.bindDown(bindQueueLeft) {
			a.moveQueue(t, -1)
			a.uiClick()
		}
		if a.bindDown(bindQueueRight) {
			a.moveQueue(t, 1)
			a.uiClick()
		}
	}
}

func (s *researchScreen) handleQueueClick(a *app, x, y float64, press bool) bool {
	if !press || !a.queueShown() || !queueStrip().has(x, y) {
		return false
	}
	t, ok := a.queueChipAt(x, y)
	if !ok {
		return true
	}
	if ctrlDown() {
		a.dequeueTech(t)
		a.uiClick()
		return true
	}
	s.sel = t
	a.uiClick()
	return true
}

// drawQueueStrip writes the numbered queue along the bottom of the area.
func (a *app) drawQueueStrip(frame *ebiten.Image, sel, hover game.Tech) {
	if !a.queueShown() {
		return
	}
	r := queueStrip()
	fillRectWith(frame, r, color.RGBA{0, 0, 0, 200})
	ui.Print(frame, "Queue", smallFace, float64(r.X0+padX), float64(r.Y0-int(smallFace.Size)), dim(textColour, 0.7))
	chips := a.queueChipRects()
	// The "Queue" label sits above the strip; chips use the strip.
	for i, ch := range chips {
		if i >= len(a.resQueue) {
			break
		}
		t := a.resQueue[i]
		label := fmt.Sprintf("%d. %s", i+1, t.String())
		c := textColour
		switch {
		case t == hover:
			c = yellow
		case t == sel:
			c = color.RGBA{255, 160, 200, 255} // the tree's selected pink, readable
		case a.e != nil && a.e.Research.Topic == t:
			c = color.RGBA{255, 140, 80, 255}
		}
		ui.Print(frame, fitWidth(label, float64(ch.X1-ch.X0-4), smallFace), smallFace, float64(ch.X0+4), float64(ch.Y0+ch.Y1)/2-smallFace.Size*1.25/2, c)
		strokeRect(frame, ch, dim(textColour, 0.45))
	}
	if n, m := len(chips), len(a.resQueue); n < m {
		more := fmt.Sprintf("+%d", m-n)
		ui.Print(frame, more, smallFace, float64(r.X1-padX)-ui.Width(more, smallFace), float64(r.Y0+4), dim(textColour, 0.7))
	}
}

// drawTable paints the all-techs list into the research area.
func (s *researchScreen) drawTable(a *app, frame *ebiten.Image) {
	r, rate := a.e.Research, a.e.ResearchRate()
	rows := resTableRowsN()
	s.clampTable()
	x0 := float64(resArea.X0 + padX)
	nameW := 260.0
	for row := range rows {
		i := s.tableOff + row
		if i >= len(resTableOrder) {
			break
		}
		t := resTableOrder[i]
		y := resTableTop() + float64(row)*resTableRowHgt()
		rr := rect{resArea.X0, int(y), resArea.X1, int(y + resTableRowHgt())}
		c := textColour
		switch {
		case t == s.hover:
			c = yellow
			fillRectWith(frame, rr, color.RGBA{255, 220, 0, 36})
		case t == s.sel:
			c = color.RGBA{255, 160, 200, 255}
			fillRectWith(frame, rr, color.RGBA{255, 120, 180, 28})
		case r.Topic == t:
			c = color.RGBA{255, 140, 80, 255}
		case r.Known[t]:
			c = knownColour
		case !r.CanStudy(t):
			c = dim(textColour, 0.55)
		}
		q := ""
		if n := a.queueIndex(t); n > 0 {
			q = strconv.Itoa(n) + "  "
		}
		name := q + t.String()
		ui.Print(frame, fitWidth(name, nameW, smallFace), smallFace, x0, y+2, c)
		cost := fmt.Sprintf("%d", r.Cost(t))
		if r.Known[t] {
			cost = "—"
		} else if r.Progress[t] > 0 {
			cost = fmt.Sprintf("%d/%d", r.Progress[t], r.Cost(t))
		}
		ui.Print(frame, cost, smallFace, x0+nameW+8, y+2, c)
		st := techStatus(r, t, rate)
		ui.Print(frame, fitWidth(st, 150, smallFace), smallFace, x0+nameW+70, y+2, c)
		if req := reqNames(t); req != "" {
			ui.Print(frame, fitWidth(req, float64(resArea.X1-padX)-(x0+nameW+230), smallFace), smallFace, x0+nameW+230, y+2, dim(c, 0.85))
		}
	}
	if int(game.NumTechs) > rows {
		h := fmt.Sprintf("%d–%d/%d", s.tableOff+1, min(int(game.NumTechs), s.tableOff+rows), int(game.NumTechs))
		ui.Print(frame, h, smallFace, x0, float64(resArea.Y1-padY)-smallFace.Size*1.25, dim(textColour, 0.7))
	}
}

// drawTreeNames writes each visible bubble's name (and queue number)
// over the tree, dimmed with depth, locked ones softer.
func (s *researchScreen) drawTreeNames(a *app, frame *ebiten.Image) {
	r := a.e.Research
	for _, b := range s.bubbles(r) {
		if !resArea.has(b.p.X, b.p.Y) {
			continue
		}
		// Skip labels on the far side unless hovered, selected, queued or the topic:
		// 66 names at once would fight the pictures.
		front := depthShade(b.p.Depth) > 0.7
		n := a.queueIndex(b.t)
		focus := b.t == s.hover || b.t == s.sel || r.Topic == b.t || n > 0
		if !front && !focus {
			continue
		}
		c := textColour
		switch {
		case b.t == s.hover:
			c = yellow
		case b.t == s.sel:
			c = color.RGBA{255, 160, 200, 255}
		case r.Topic == b.t:
			c = color.RGBA{255, 140, 80, 255}
		case r.Known[b.t]:
			c = knownColour
		case !r.CanStudy(b.t):
			c = dim(textColour, 0.55)
		}
		f := depthShade(b.p.Depth)
		c = dim(c, float64(0.55+0.45*f))
		name := b.t.String()
		if n > 0 {
			name = strconv.Itoa(n) + " " + name
		}
		w := ui.Width(name, smallFace)
		x := b.p.X - w/2
		y := b.p.Y + b.r + 1
		if y+smallFace.Size*1.25 > float64(resArea.Y1) {
			y = b.p.Y - b.r - smallFace.Size*1.25
		}
		ui.Print(frame, name, smallFace, x, y, c)
	}
}
