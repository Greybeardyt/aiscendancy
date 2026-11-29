package main

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// Fleet multi-select and numbered groups. The full-screen fleet list
// uses the same Windows list behaviour as the system ships tab: a plain
// click selects one ship, Ctrl+click toggles, Shift+click takes the
// range from the last plain or Ctrl-clicked row. A destination (N,
// Navigate…) then gives every selected ship the same GoToSystem order;
// each one pathfinds on its own. Enter or a double-click still opens
// the ship (the old row click).
//
// Ctrl+1..9 saves the current selection (from the fleet list or the
// system screen) into a session group; 1..9 recalls it, dropping any
// ships that have been destroyed or scrapped. A second press of the
// same key within fleetJumpTicks jumps to the first living ship. The
// number keys are otherwise unused; they are ignored while a screen is
// typing (the design name, a save confirm).

const (
	fleetJumpTicks = 30 // a second press within this many ticks jumps
	fleetDblTicks  = 18 // a second click on the same row opens it
)

// selectedShips is the primary sel followed by the rest of the group.
func (s *fleetScreen) selectedShips() []*game.Starship {
	if s.sel == nil {
		return nil
	}
	out := []*game.Starship{s.sel}
	for _, sh := range s.group {
		if sh != nil && sh != s.sel {
			out = append(out, sh)
		}
	}
	return out
}

func (s *fleetScreen) isSelected(sh *game.Starship) bool {
	if sh == nil {
		return false
	}
	return sh == s.sel || slices.Contains(s.group, sh)
}

func (s *fleetScreen) dropSelection() {
	s.sel, s.group = nil, nil
}

func (s *fleetScreen) setOnly(sh *game.Starship) {
	s.sel, s.group = sh, nil
	if sh != nil {
		s.groupAt = sh
	}
}

// fleetRowOf is sh's index in e.Ships, −1 when it is not listed.
func fleetRowOf(e *game.Empire, sh *game.Starship) int {
	if sh == nil || e == nil {
		return -1
	}
	return slices.Index(e.Ships, sh)
}

func (s *fleetScreen) toggleGroup(sh *game.Starship) {
	if s.sel == sh {
		if len(s.group) > 0 {
			s.sel, s.group = s.group[0], s.group[1:]
			return
		}
		s.sel = nil
		return
	}
	for i, g := range s.group {
		if g == sh {
			s.group = slices.Delete(s.group, i, i+1)
			return
		}
	}
	if s.sel == nil {
		s.sel = sh
		return
	}
	s.group = append(s.group, sh)
}

// selectRange selects the rows shown (list, the filtered view's ships)
// from groupAt to sh.
func (s *fleetScreen) selectRange(list []*game.Starship, sh *game.Starship) {
	from, to := slices.Index(list, s.groupAt), slices.Index(list, sh)
	if from < 0 || to < 0 {
		s.setOnly(sh)
		return
	}
	if from > to {
		from, to = to, from
	}
	s.sel, s.group = sh, nil
	var picked []*game.Starship
	for _, p := range list[from : to+1] {
		picked = append(picked, p)
	}
	if !slices.Contains(picked, sh) {
		s.sel = picked[0]
	}
	for _, p := range picked {
		if p != s.sel {
			s.group = append(s.group, p)
		}
	}
}

// clickEntry is a left click on entry i (−1: none). Modifier clicks
// change the group; a plain click on a ship selects it, a second click
// on the same row shortly after opens it; a build still opens its yard.
func (s *fleetScreen) clickEntry(a *app, i int) {
	if i < 0 {
		s.dropSelection()
		return
	}
	if build(a.e, i) != nil {
		if !ctrlDown() && !shiftDown() {
			s.openEntry(a, i)
		}
		return
	}
	sh := a.e.Ships[i]
	switch {
	case shiftDown() && fleetRowOf(a.e, s.groupAt) >= 0:
		s.selectRange(s.viewShips(a), sh)
		a.uiClick()
	case ctrlDown() && !shiftDown():
		s.toggleGroup(sh)
		s.groupAt = sh
		a.uiClick()
	case shiftDown():
		s.setOnly(sh)
		a.uiClick()
	case i == s.lastClickI && a.tick-s.lastClickT <= fleetDblTicks && s.lastClickT > 0:
		s.setOnly(sh)
		s.openEntry(a, i)
	default:
		s.setOnly(sh)
		a.uiClick()
	}
	s.lastClickI, s.lastClickT = i, a.tick
}

func (s *fleetScreen) openEntry(a *app, i int) {
	for _, sc := range s.open(a, i) {
		a.push(sc)
	}
}

// openSel opens the primary selected ship, or the hovered row's.
func (s *fleetScreen) openSel(a *app) {
	if s.sel != nil {
		if i := fleetRowOf(a.e, s.sel); i >= 0 {
			s.openEntry(a, i)
			return
		}
	}
	if i := s.ship(a, s.hover); i >= 0 {
		s.openEntry(a, i)
	}
}

// prune drops ships that have left the empire or been destroyed.
func (s *fleetScreen) prune(e *game.Empire) {
	live := func(sh *game.Starship) bool {
		return sh != nil && sh.Hull > 0 && slices.Contains(e.Ships, sh)
	}
	if s.sel != nil && !live(s.sel) {
		s.sel = nil
	}
	s.group = slices.DeleteFunc(s.group, func(sh *game.Starship) bool {
		return sh == s.sel || !live(sh)
	})
	if s.sel == nil && len(s.group) > 0 {
		s.sel, s.group = s.group[0], s.group[1:]
	}
}

// navigate pushes a pick map for a ship in the group that can take a
// GoToSystem order; navClick then sends every selected ship.
func (s *fleetScreen) navigate(a *app) error {
	s.prune(a.e)
	ships := s.selectedShips()
	if len(ships) == 0 {
		return fmt.Errorf("no ship selected")
	}
	var first *game.Starship
	var err error
	for _, sh := range ships {
		if e := a.e.CanNavigate(sh); e != nil {
			if err == nil {
				err = e
			}
			continue
		}
		first = sh
		break
	}
	if first == nil {
		return err
	}
	a.push(newNavMap(first))
	return nil
}

// liveShips keeps the ships that still belong to e and have hull left.
func liveShips(e *game.Empire, ships []*game.Starship) []*game.Starship {
	var out []*game.Starship
	for _, sh := range ships {
		if sh != nil && sh.Hull > 0 && e != nil && slices.Contains(e.Ships, sh) {
			out = append(out, sh)
		}
	}
	return out
}

// pruneFleetGroups drops destroyed ships from every numbered group.
func (a *app) pruneFleetGroups() {
	if a.e == nil {
		return
	}
	for i, g := range a.fleetGroups {
		a.fleetGroups[i] = liveShips(a.e, g)
	}
}

// currentFleetSel is the top screen's ship selection, if it has one.
func (a *app) currentFleetSel() []*game.Starship {
	switch s := a.top().(type) {
	case *fleetScreen:
		s.prune(a.e)
		return s.selectedShips()
	case *systemScreen:
		return s.selectedShips()
	}
	return nil
}

func (a *app) saveFleetGroup(n int) {
	if n < 1 || n > 9 {
		return
	}
	a.pruneFleetGroups()
	ships := liveShips(a.e, a.currentFleetSel())
	a.fleetGroups[n-1] = slices.Clone(ships)
	switch len(ships) {
	case 0:
		a.toastFor(fmt.Sprintf("group %d cleared", n), false)
	case 1:
		a.toastFor(fmt.Sprintf("group %d: %s", n, ships[0].Name), false)
	default:
		a.toastFor(fmt.Sprintf("group %d: %d ships", n, len(ships)), false)
	}
	a.uiClick()
}

func (a *app) recallFleetGroup(n int) {
	if n < 1 || n > 9 {
		return
	}
	a.pruneFleetGroups()
	ships := a.fleetGroups[n-1]
	if len(ships) == 0 {
		a.toastFor(fmt.Sprintf("group %d is empty", n), true)
		return
	}
	jump := a.fleetJumpN == n && a.tick-a.fleetJumpT <= fleetJumpTicks && a.fleetJumpT > 0
	a.fleetJumpN, a.fleetJumpT = n, a.tick
	a.applyFleetSel(ships)
	if jump {
		a.jumpToShip(ships[0])
		return
	}
	switch len(ships) {
	case 1:
		a.toastFor(fmt.Sprintf("group %d: %s", n, ships[0].Name), false)
	default:
		a.toastFor(fmt.Sprintf("group %d: %d ships", n, len(ships)), false)
	}
	a.uiClick()
}

func (a *app) applyFleetSel(ships []*game.Starship) {
	ships = liveShips(a.e, ships)
	for _, sc := range a.stack {
		switch s := sc.(type) {
		case *fleetScreen:
			s.applySel(ships)
			s.revealSel(a)
		case *systemScreen:
			s.applyFleetSel(ships)
		}
	}
}

func (s *fleetScreen) applySel(ships []*game.Starship) {
	s.sel, s.group = nil, nil
	if len(ships) == 0 {
		return
	}
	s.sel, s.groupAt = ships[0], ships[0]
	if len(ships) > 1 {
		s.group = slices.Clone(ships[1:])
	}
}

// revealSel scrolls the list so the primary selection is in view.
func (s *fleetScreen) revealSel(a *app) {
	if s.sel == nil || a.e == nil {
		return
	}
	i := slices.Index(s.view(a), fleetRowOf(a.e, s.sel))
	if i < 0 {
		return // filtered out
	}
	n := fleetRows()
	if i < s.off {
		s.off = i
	} else if i >= s.off+n {
		s.off = i - n + 1
	}
	s.scroll(a, 0)
}

// applyFleetSel selects the ships of the group that are in this system,
// leaving the lists up so more can be added.
func (s *systemScreen) applyFleetSel(ships []*game.Starship) {
	var here []*game.Starship
	for _, sh := range ships {
		if sh != nil && sh.Star == s.star && sh.Lane < 0 {
			here = append(here, sh)
		}
	}
	s.sel, s.group, s.groupPick = nil, nil, false
	if len(here) == 0 {
		return
	}
	s.sel, s.groupAt, s.groupPick, s.placing = here[0], here[0], true, true
	if len(here) > 1 {
		s.group = slices.Clone(here[1:])
	}
}

func (a *app) jumpToShip(sh *game.Starship) {
	if a.e == nil || sh == nil || !slices.Contains(a.e.Ships, sh) {
		return
	}
	// Reuse the fleet screen's open path for orbit / in-space / lane.
	dummy := newFleetScreen()
	i := fleetRowOf(a.e, sh)
	if i < 0 {
		return
	}
	dummy.openEntry(a, i)
}

// fleetDigit is 1..9 for a number key (the top row or the keypad), 0 none.
func fleetDigit(k ebiten.Key) int {
	// Key1 and KeyDigit1 are aliases (same value); the keypad is distinct.
	switch k {
	case ebiten.Key1, ebiten.KeyNumpad1:
		return 1
	case ebiten.Key2, ebiten.KeyNumpad2:
		return 2
	case ebiten.Key3, ebiten.KeyNumpad3:
		return 3
	case ebiten.Key4, ebiten.KeyNumpad4:
		return 4
	case ebiten.Key5, ebiten.KeyNumpad5:
		return 5
	case ebiten.Key6, ebiten.KeyNumpad6:
		return 6
	case ebiten.Key7, ebiten.KeyNumpad7:
		return 7
	case ebiten.Key8, ebiten.KeyNumpad8:
		return 8
	case ebiten.Key9, ebiten.KeyNumpad9:
		return 9
	}
	return 0
}

// fleetGroupKeys handles Ctrl+1..9 (save) and 1..9 (recall). True when
// a number key was taken, so the top screen should not also see it.
func (a *app) fleetGroupKeys() bool {
	if a.e == nil || !a.inGame() {
		return false
	}
	// Key1 and KeyDigit1 are the same key; the keypad is distinct.
	for _, k := range []ebiten.Key{
		ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5,
		ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9,
		ebiten.KeyNumpad1, ebiten.KeyNumpad2, ebiten.KeyNumpad3, ebiten.KeyNumpad4, ebiten.KeyNumpad5,
		ebiten.KeyNumpad6, ebiten.KeyNumpad7, ebiten.KeyNumpad8, ebiten.KeyNumpad9,
	} {
		if !keyJustPressed(k) {
			continue
		}
		n := fleetDigit(k)
		if n == 0 {
			continue
		}
		if ctrlDown() {
			a.saveFleetGroup(n)
		} else {
			a.recallFleetGroup(n)
		}
		return true
	}
	return false
}
