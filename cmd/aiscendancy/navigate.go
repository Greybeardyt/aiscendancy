package main

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// Navigate: the system panel's Navigate… (navRect, key N) pushes a
// starmap in pick mode for the selected ship (newNavMap): hovering a star
// shows Empire.Route to it, its lanes yellow over the others and its
// lanes and days on the map's bottom line; a click on a reachable star
// orders GoToSystem there and pops back, Esc, the back button or a right
// click pop without an order. The route comes from the model, cached by
// hovered star and day (navPick.at), never recomputed per frame.

// navPick is the starmap's pick mode: the ship, and the route to the
// star hovered last (star −1 none) as computed on day.
type navPick struct {
	ship  *game.Starship
	star  int
	day   int
	route []int
	lanes []int // the route's cluster lanes (RouteLanes), drawn yellow
	days  int
	err   error
}

// newNavMap is a starmap picking ship's destination.
func newNavMap(ship *game.Starship) *starmapScreen {
	s := newStarmapScreen()
	s.nav = &navPick{ship: ship, star: -1}
	return s
}

// at points the cache at star (−1: none) for e: Route and RouteLanes
// run only when the star or the day changed.
func (n *navPick) at(e *game.Empire, star int) {
	if star == n.star && e.Day == n.day {
		return
	}
	n.star, n.day = star, e.Day
	n.route, n.lanes, n.days, n.err = nil, nil, 0, nil
	if star < 0 {
		return
	}
	if game.AtDestination(n.ship, star) {
		// Already there is not a refusal: a group still sends the others.
		return
	}
	n.route, n.err = e.Route(n.ship, star)
	if n.err == nil {
		n.lanes, n.days = e.RouteLanes(n.ship, n.route)
	}
}

// navUpdate is the pick mode's input before the map's own: the ship
// gone, lost or in a lane since (a day passed) or a right click pops.
func (s *starmapScreen) navUpdate(a *app, right bool) (popped bool, err error) {
	if e := a.e.CanNavigate(s.nav.ship); e != nil {
		a.toastFor(e.Error(), true)
		return true, a.pop()
	}
	if right {
		return true, a.pop()
	}
	return false, nil
}

// navClick is a click on star in pick mode: unreachable, its refusal
// toasted and the mode kept; else the GoToSystem order (a refusal
// toasted) and the pop back, the system screen under dropping the
// selected ships once ordered, as its own destinations
// (systemScreen.order). Every ship selected on that screen is sent.
func (s *starmapScreen) navClick(a *app, star int) error {
	n := s.nav
	n.at(a.e, star)
	if n.err != nil {
		a.toastFor(n.err.Error(), true)
		return nil
	}
	ships := []*game.Starship{n.ship}
	if len(a.stack) >= 2 {
		switch under := a.stack[len(a.stack)-2].(type) {
		case *systemScreen:
			if more := under.selectedShips(); len(more) > 0 {
				ships = more
			}
		case *fleetScreen:
			under.prune(a.e)
			if more := under.selectedShips(); len(more) > 0 {
				ships = more
			}
		}
		if !slices.Contains(ships, n.ship) {
			ships = append([]*game.Starship{n.ship}, ships...)
		}
	}
	// Several ships standing together go as a convoy (game.Convoy): the
	// same path, regrouping at every stop, at the slowest one's pace.
	okN, already, firstErr := a.e.Convoy(ships, star)
	var last *game.Starship
	for _, sh := range ships {
		if sh.Order.Kind == game.GoToSystem && sh.Order.Star == star {
			last = sh
		}
	}
	convoy := okN > 1 && last != nil && last.Convoy != 0
	msg, bad := convoySentToast(a.e, star, okN, already, firstErr, len(ships), convoy)
	if msg != "" {
		a.toastFor(msg, bad)
	}
	if okN > 0 {
		a.uiOK()
	}
	sent := okN > 0 || already > 0
	if perr := a.pop(); perr != nil {
		return perr
	}
	if sent {
		if last == nil {
			last = n.ship
		}
		switch top := a.top().(type) {
		case *systemScreen:
			if top.handHops() && (top.isSelected(n.ship) || top.sel == n.ship) {
				top.sel, top.group, top.groupPick, top.last = nil, nil, false, last
			}
		case *fleetScreen:
			top.dropSelection()
		}
	}
	return nil
}

// navLine is the hovered star's line in pick mode: "<star>: N lanes, ~D
// days", else the route's refusal (bad true).
func (n *navPick) line(e *game.Empire) (string, bool) {
	if n.err != nil {
		return n.err.Error(), true
	}
	if game.AtDestination(n.ship, n.star) {
		return fmt.Sprintf("%s: already there", e.StarLabel(n.star)), false
	}
	return fmt.Sprintf("%s: %d lane%s, ~%s", e.StarLabel(n.star), len(n.route), plural(len(n.route)), dayCount(n.days)), false
}

// convoySentToast is the pick map's result line. Ships that can go are
// sent; ships already at dest stay put; ships that cannot route are
// skipped. Mixed results read like "2 ships en route, 1 already there".
func convoySentToast(e *game.Empire, dest, ok, already int, first error, n int, convoy bool) (string, bool) {
	skipped := n - ok - already
	if ok == 0 && already == 0 {
		if first != nil {
			return first.Error(), true
		}
		return "", false
	}
	if already == 0 && skipped == 0 {
		switch {
		case ok > 1 && convoy:
			return fmt.Sprintf("%d ships sent to %s as a convoy", ok, e.StarLabel(dest)), false
		case ok > 1:
			return fmt.Sprintf("%d ships sent to %s", ok, e.StarLabel(dest)), false
		}
		return "", false
	}
	var parts []string
	if ok == 1 {
		parts = append(parts, "1 ship en route")
	} else if ok > 1 {
		parts = append(parts, fmt.Sprintf("%d ships en route", ok))
	}
	if already == 1 {
		parts = append(parts, "1 already there")
	} else if already > 1 {
		parts = append(parts, fmt.Sprintf("%d already there", already))
	}
	if skipped == 1 {
		parts = append(parts, "1 cannot go")
	} else if skipped > 1 {
		parts = append(parts, fmt.Sprintf("%d cannot go", skipped))
	}
	s := parts[0]
	for _, p := range parts[1:] {
		s += ", " + p
	}
	return s, false
}

// navText writes the pick mode's lines: the hint on the map's top, the
// hovered star's route on its bottom.
func (s *starmapScreen) navText(a *app, frame *ebiten.Image) {
	n := s.nav
	who := n.ship.Name
	if k := len(navShips(a)); k > 1 {
		who = fmt.Sprintf("%d ships", k)
	}
	ui.Print(frame, fmt.Sprintf("Navigate %s: click a system (Esc: cancel)", who), bigFace,
		float64(mapArea.X0+padX), float64(mapArea.Y0+padY), yellow)
	if s.hover < 0 || n.star != s.hover {
		return
	}
	l, bad := n.line(a.e)
	c := footColour
	if bad {
		c = errColour
	}
	ui.Print(frame, l, bigFace, float64(mapArea.X0+padX), float64(mapArea.Y1-padY)-bigFace.Size*1.25, c)
}

// navLane reports lane li on the hovered route.
func (s *starmapScreen) navLane(li int) bool {
	return s.nav != nil && s.nav.star == s.hover && slices.Contains(s.nav.lanes, li)
}

// navOrder is a GoToSystem order's text: "-> <dest> (N lanes)", N the
// lanes left on Empire.Route, "(no route)" when it has none today.
func navOrder(e *game.Empire, sh *game.Starship) string {
	o := sh.Order
	r, err := e.Route(sh, o.Star)
	if err != nil {
		return fmt.Sprintf("-> %s (no route)", e.StarLabel(o.Star))
	}
	if m := e.ConvoyOf(sh); len(m) > 1 {
		return fmt.Sprintf("-> %s (%d lane%s, convoy of %d)", e.StarLabel(o.Star), len(r), plural(len(r)), len(m))
	}
	return fmt.Sprintf("-> %s (%d lane%s)", e.StarLabel(o.Star), len(r), plural(len(r)))
}

// navRect is the panel's Navigate… button, left of Stop (stopRect), as
// tall.
func navRect() rect {
	r := stopRect()
	return rect{r.X0 - stopGap - navW, r.Y0, r.X0 - stopGap, r.Y1}
}

// navW is the Navigate… button's width (bigFace label + padding).
const navW = 104

const navLabel = "Navigate…"

// navigate is Navigate… (N): the pick map pushed for the selected ship,
// or CanNavigate's refusal.
func (s *systemScreen) navigate(a *app) error {
	if s.sel == nil {
		return nil
	}
	first := s.sel
	err := a.e.CanNavigate(first)
	for _, sh := range s.selectedShips() { // a group: the first that can go
		if err == nil {
			break
		}
		if a.e.CanNavigate(sh) == nil {
			first, err = sh, nil
		}
	}
	if err != nil {
		return err
	}
	s.aim, s.move = false, moveMode{}
	a.push(newNavMap(first))
	return nil
}

// navShips is the ships a pick map under the top would send: the
// system screen's or the fleet list's selection under it.
func navShips(a *app) []*game.Starship {
	if len(a.stack) < 2 {
		return nil
	}
	switch under := a.stack[len(a.stack)-2].(type) {
	case *systemScreen:
		return under.selectedShips()
	case *fleetScreen:
		return under.selectedShips()
	}
	return nil
}
