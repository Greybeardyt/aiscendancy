package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// Fleet filters. The fleet list's two spare stacked boxes hold them:
// box 3 the system, size and status pickers (a click steps to the next
// value, a right click to the previous; F6, F7, F8, Shift back), box 4
// the name search (a click or Ctrl+F focuses it: it takes the typing,
// Enter or Esc lets go), "showing X of Y", and select all / clear
// (Ctrl+A, F4). The filters combine, and live on the app for the
// session (the system is dropped with a new game or a load: star
// indices are the game's). The list, select all and Shift+click ranges
// see only the rows shown.

// fleetStatus is a status filter's value.
type fleetStatus int

const (
	statusAll fleetStatus = iota
	statusIdle
	statusCombat
	statusMoving
	statusOrbit
	statusBuilding
	statusRefit
	numStatuses
)

var statusNames = [numStatuses]string{"All", "Idle", "Combat", "Moving", "In orbit", "Building", "Refitting"}

// fleetFilter is the list's filters, the zero value all: star is the
// star's index + 1, hull the Hull + 1, 0 any.
type fleetFilter struct {
	star   int
	hull   int
	status fleetStatus
	name   string
}

func allShips() fleetFilter { return fleetFilter{} }

func (f fleetFilter) active() bool { return f != allShips() }

// shipState is how a ship's status line reads: refitting, moving (an
// order or a lane), combat (idle out of the lanes where e sees a ship
// at war with it: Game.Hostiles, Engaged's own test) or idle.
type shipState int

const (
	stateIdle shipState = iota
	stateCombat
	stateMoving
	stateRefit
)

func fleetState(g *game.Game, e *game.Empire, sh *game.Starship) shipState {
	switch {
	case e.Refitting(sh) != nil:
		return stateRefit
	case sh.Lane >= 0 || sh.Order.Kind != game.NoOrder:
		return stateMoving
	case underFire(g, e, sh):
		return stateCombat
	}
	return stateIdle
}

// underFire reports sh out of the lanes at a star where e sees a ship
// hostile to it.
func underFire(g *game.Game, e *game.Empire, sh *game.Starship) bool {
	return g != nil && sh.Lane < 0 && len(g.Hostiles(e, sh.Star)) > 0
}

// statusText is a ship's status line: orderText, or "combat" for an
// idle ship under fire.
func statusText(g *game.Game, e *game.Empire, sh *game.Starship) string {
	if fleetState(g, e, sh) == stateCombat {
		return "combat"
	}
	return orderText(e, sh)
}

var (
	idleColour   = yellow
	combatColour = color.RGBA{255, 96, 48, 255}
)

// statusColour is the status line's text colour: yellow idle, red-orange
// combat, else c (the row's).
func statusColour(st shipState, c color.RGBA) color.RGBA {
	switch st {
	case stateIdle:
		return idleColour
	case stateCombat:
		return combatColour
	}
	return c
}

// entryStar is entry i's system: a lane ship's the star it is heading
// to (the row's "lane to"), a build's its yard's.
func entryStar(e *game.Empire, i int) int {
	if c := build(e, i); c != nil {
		return c.Star
	}
	sh := e.Ships[i]
	if sh.Lane >= 0 {
		return e.Cluster.Other(sh.Lane, sh.Star)
	}
	return sh.Star
}

func entryHull(e *game.Empire, i int) game.Hull {
	if c := build(e, i); c != nil {
		return c.Project.Design.Hull
	}
	return e.Ships[i].Design.Hull
}

func fleetEntryName(e *game.Empire, i int) string {
	if c := build(e, i); c != nil {
		return buildLines(c)[0]
	}
	return e.Ships[i].Name
}

// matches reports entry i passes f.
func (f fleetFilter) matches(g *game.Game, e *game.Empire, i int) bool {
	if f.star > 0 && entryStar(e, i) != f.star-1 {
		return false
	}
	if f.hull > 0 && int(entryHull(e, i)) != f.hull-1 {
		return false
	}
	if f.name != "" && !strings.Contains(strings.ToLower(fleetEntryName(e, i)), strings.ToLower(f.name)) {
		return false
	}
	if f.status == statusAll {
		return true
	}
	c := build(e, i)
	if f.status == statusBuilding || c != nil {
		return f.status == statusBuilding && c != nil
	}
	sh := e.Ships[i]
	st := fleetState(g, e, sh)
	switch f.status {
	case statusIdle:
		return st == stateIdle
	case statusCombat:
		return st == stateCombat
	case statusMoving:
		return st == stateMoving
	case statusOrbit:
		return sh.Lane < 0 && sh.Orbit >= 0
	case statusRefit:
		return st == stateRefit
	}
	return false
}

// fleetView is the entries f shows, in list order.
func fleetView(g *game.Game, e *game.Empire, f fleetFilter) []int {
	n := fleetEntries(e)
	out := make([]int, 0, n)
	for i := range n {
		if f.matches(g, e, i) {
			out = append(out, i)
		}
	}
	return out
}

// fleetStars is the systems with an entry, by label, for the system
// filter.
func fleetStars(e *game.Empire) []int {
	var out []int
	for i := range fleetEntries(e) {
		if s := entryStar(e, i); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b int) int { return strings.Compare(e.StarLabel(a), e.StarLabel(b)) })
	return out
}

// step moves v (an option + 1, 0 all) through the cycle all, opts...
// by d.
func step(opts []int, v, d int) int {
	k := slices.Index(opts, v-1) + 1 // 0 all, or v gone from opts
	n := len(opts) + 1
	k = ((k+d)%n + n) % n
	if k == 0 {
		return 0
	}
	return opts[k-1] + 1
}

func (f *fleetFilter) stepStar(e *game.Empire, d int) { f.star = step(fleetStars(e), f.star, d) }

func (f *fleetFilter) stepHull(d int) {
	f.hull = step([]int{int(game.Small), int(game.Medium), int(game.Large), int(game.Enormous)}, f.hull, d)
}

func (f *fleetFilter) stepStatus(d int) {
	n := int(numStatuses)
	f.status = fleetStatus(((int(f.status)+d)%n + n) % n)
}

func (f fleetFilter) starText(e *game.Empire) string {
	if f.star <= 0 {
		return "All"
	}
	return e.StarLabel(f.star - 1)
}

func (f fleetFilter) hullText() string {
	if f.hull <= 0 {
		return "All"
	}
	return game.Hull(f.hull - 1).String()
}

// The filter boxes' click targets, a smallFace line each.
const (
	filterNone = iota
	filterStar
	filterHull
	filterStatus
	filterName
	filterAll
	filterClear
)

var filterLineH = smallFace.Size * 1.25

// filterLine is box b's line k band: the first and last take the box's
// padding.
func filterLine(b rect, k int) rect {
	y0 := b.Y0 + padY + int(float64(k)*filterLineH)
	y1 := b.Y0 + padY + int(float64(k+1)*filterLineH)
	if k == 0 {
		y0 = b.Y0
	}
	if k == 2 {
		y1 = b.Y1
	}
	return rect{b.X0, y0, b.X1, y1}
}

// filterAt is the filter target under (x, y).
func filterAt(x, y float64) int {
	b3, b4 := mapStack[3], mapStack[4]
	for k, t := range []int{filterStar, filterHull, filterStatus} {
		if filterLine(b3, k).has(x, y) {
			return t
		}
	}
	switch {
	case filterLine(b4, 0).has(x, y):
		return filterName
	case filterLine(b4, 2).has(x, y):
		if x < float64(b4.X0+b4.X1)/2 {
			return filterAll
		}
		return filterClear
	}
	return filterNone
}

// view is the entries the list shows.
func (s *fleetScreen) view(a *app) []int { return fleetView(a.g, a.e, a.fleetFilter) }

// viewShips is the ships the list shows, in order.
func (s *fleetScreen) viewShips(a *app) []*game.Starship {
	var out []*game.Starship
	for _, i := range s.view(a) {
		if build(a.e, i) == nil {
			out = append(out, a.e.Ships[i])
		}
	}
	return out
}

// selectShown selects every ship the list shows.
func (s *fleetScreen) selectShown(a *app) {
	ships := s.viewShips(a)
	if len(ships) == 0 {
		s.dropSelection()
		a.toastFor("no ships shown", true)
		return
	}
	s.applySel(ships)
	a.uiClick()
}

// filtered is a filter change: the scroll back to the top, the selection
// cut to the rows still shown (N must not send ships out of sight).
func (s *fleetScreen) filtered(a *app) {
	s.off = 0
	shown := s.viewShips(a)
	keep := slices.DeleteFunc(s.selectedShips(), func(sh *game.Starship) bool { return !slices.Contains(shown, sh) })
	s.applySel(keep)
	a.uiClick()
}

// pressFilter acts on a click (d 1) or right click (d −1) on target t.
func (s *fleetScreen) pressFilter(a *app, t, d int) {
	f := &a.fleetFilter
	switch t {
	case filterStar:
		f.stepStar(a.e, d)
	case filterHull:
		f.stepHull(d)
	case filterStatus:
		f.stepStatus(d)
	case filterName:
		s.typingName = true
		a.uiClick()
		return
	case filterAll:
		s.selectShown(a)
		return
	case filterClear:
		*f = allShips()
	default:
		return
	}
	s.filtered(a)
}

// filterKeys is F6/F7/F8 (Shift back), F4 and Ctrl+F, Ctrl+A.
func (s *fleetScreen) filterKeys(a *app) {
	d := 1
	if shiftDown() {
		d = -1
	}
	switch {
	case keyJustPressed(ebiten.KeyF6):
		s.pressFilter(a, filterStar, d)
	case keyJustPressed(ebiten.KeyF7):
		s.pressFilter(a, filterHull, d)
	case keyJustPressed(ebiten.KeyF8):
		s.pressFilter(a, filterStatus, d)
	case keyJustPressed(ebiten.KeyF4):
		s.pressFilter(a, filterClear, d)
	case ctrlDown() && keyJustPressed(ebiten.KeyF):
		s.pressFilter(a, filterName, d)
	case ctrlDown() && keyJustPressed(ebiten.KeyA):
		s.selectShown(a)
	}
}

// typeName is the name box's typing: the chars, Backspace (Ctrl: all),
// Enter lets go (Esc does too: cancel). True when the name changed.
func (s *fleetScreen) typeName(a *app, chars []rune, backspace, enter bool) bool {
	f := &a.fleetFilter
	old := f.name
	for _, r := range chars {
		if unicode.IsPrint(r) && len([]rune(f.name)) < 24 {
			f.name += string(r)
		}
	}
	if backspace && f.name != "" {
		if ctrlDown() {
			f.name = ""
		} else {
			rs := []rune(f.name)
			f.name = string(rs[:len(rs)-1])
		}
	}
	if enter {
		s.typingName = false
	}
	return f.name != old
}

// typing keeps the keys for the name box while it is focused.
func (s *fleetScreen) typing() bool { return s.typingName }

// cancel is Esc: the name box let go first.
func (s *fleetScreen) cancel() bool {
	if s.typingName {
		s.typingName = false
		return true
	}
	return false
}

// nameInput reads the name box's keys this frame.
func (s *fleetScreen) nameInput(a *app) {
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)
	bs := inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.KeyPressDuration(ebiten.KeyBackspace) > 20 && inpututil.KeyPressDuration(ebiten.KeyBackspace)%3 == 0
	if s.typeName(a, ebiten.AppendInputChars(nil), bs, enter) {
		s.off = 0
		shown := s.viewShips(a)
		s.applySel(slices.DeleteFunc(s.selectedShips(), func(sh *game.Starship) bool { return !slices.Contains(shown, sh) }))
	}
}

// drawFilters writes boxes 3 and 4, the hovered target yellow.
func (s *fleetScreen) drawFilters(a *app, frame *ebiten.Image, shown, total int) {
	f := a.fleetFilter
	col := func(t int, set bool) color.RGBA {
		switch {
		case s.filterHover == t:
			return yellow
		case set:
			return lighten(textColour, 0.6)
		}
		return textColour
	}
	b3, b4 := mapStack[3], mapStack[4]
	w := float64(b3.X1 - b3.X0 - 2*padX)
	line := func(b rect, k int, str string, c color.RGBA) {
		ui.Print(frame, fitWidth(str, w, smallFace), smallFace, float64(b.X0+padX), float64(b.Y0+padY)+float64(k)*filterLineH, c)
	}
	line(b3, 0, "System (F6): "+f.starText(a.e), col(filterStar, f.star > 0))
	line(b3, 1, "Size (F7): "+f.hullText(), col(filterHull, f.hull > 0))
	line(b3, 2, "Status (F8): "+statusNames[f.status], col(filterStatus, f.status != statusAll))
	name := f.name
	if s.typingName {
		if (a.tick/20)%2 == 0 {
			name += "_"
		}
		line(b4, 0, "Name: "+name, yellow)
	} else {
		if name == "" {
			name = "click or Ctrl+F"
		}
		line(b4, 0, "Name: "+name, col(filterName, f.name != ""))
	}
	line(b4, 1, fmt.Sprintf("showing %d of %d", shown, total), textColour)
	line(b4, 2, "[select all] Ctrl+A", col(filterAll, false))
	clear := "[clear] F4"
	cc := col(filterClear, false)
	if !f.active() && s.filterHover != filterClear {
		cc = dim(textColour, 0.5)
	}
	ui.Print(frame, clear, smallFace, float64(b4.X0+b4.X1)/2, float64(b4.Y0+padY)+2*filterLineH, cc)
}
