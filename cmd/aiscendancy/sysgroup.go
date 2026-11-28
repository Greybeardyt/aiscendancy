package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// List multi-select (the ships tab): a plain click still selects one
// ship and opens its panel; Ctrl+click toggles a player ship in or out
// of the group and Shift+click selects the contiguous range from the
// last plain or Ctrl-clicked row (groupAt) to the row clicked, as a
// Windows list does. The lists stay up while groupPick is set so more
// ships can be added. A destination then orders every selected ship
// (systemScreen.order, Navigate).

// selectedShips is the primary sel followed by the rest of the group;
// nil when none is selected.
func (s *systemScreen) selectedShips() []*game.Starship {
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

// isSelected reports sh is the primary selection or in the group.
func (s *systemScreen) isSelected(sh *game.Starship) bool {
	if sh == nil {
		return false
	}
	return sh == s.sel || slices.Contains(s.group, sh)
}

// clearGroup drops the group and the list-pick flag, leaving sel and the
// range anchor as they are.
func (s *systemScreen) clearGroup() {
	s.group, s.groupPick = nil, false
}

// dropSelection drops the ship selection and the group (the range
// anchor is kept for a later Shift+click).
func (s *systemScreen) dropSelection() {
	s.sel, s.group, s.groupPick = nil, nil, false
}

// ctrlDown reports a Control key is held (either side, or the generic).
func ctrlDown() bool {
	return keyPressed(ebiten.KeyControl) || keyPressed(ebiten.KeyControlLeft) || keyPressed(ebiten.KeyControlRight)
}

// shiftDown reports a Shift key is held (either side, or the generic).
func shiftDown() bool {
	return keyPressed(ebiten.KeyShift) || keyPressed(ebiten.KeyShiftLeft) || keyPressed(ebiten.KeyShiftRight)
}

// listSelect is a Ctrl or Shift click on a selectable player ship in the
// lists: toggle or take the range, keep the lists up (groupPick).
func (s *systemScreen) listSelect(a *app, b *body) {
	if b == nil || !s.selectable(b) {
		return
	}
	switch {
	case shiftDown() && s.rowOf(s.groupAt) >= 0:
		s.selectRange(b.ship)
	case ctrlDown() && !shiftDown():
		s.toggleGroup(b.ship)
		s.groupAt = b.ship
	case shiftDown():
		s.setOnly(b.ship, true)
		s.groupAt = b.ship
	default:
		return
	}
	a.uiClick()
}

// setOnly selects only sh, optionally leaving the lists up for more
// picks (pick).
func (s *systemScreen) setOnly(sh *game.Starship, pick bool) {
	s.sel, s.group, s.groupPick = sh, nil, pick
	s.psel, s.fsel, s.back, s.move, s.aim, s.placing = nil, nil, nil, moveMode{}, false, sh != nil
	if sh == nil {
		s.groupPick = false
	}
}

// toggleGroup adds sh to the group or removes it (Windows Ctrl+click).
// The clicked ship becomes the range anchor at the caller. An empty
// group after a remove drops groupPick so the lists behave as idle.
func (s *systemScreen) toggleGroup(sh *game.Starship) {
	s.psel, s.fsel, s.back, s.move, s.aim = nil, nil, nil, moveMode{}, false
	s.groupPick = true
	if s.sel == sh {
		if len(s.group) > 0 {
			s.sel, s.group = s.group[0], s.group[1:]
			s.placing = true
			return
		}
		s.sel, s.groupPick, s.placing = nil, false, false
		return
	}
	for i, g := range s.group {
		if g == sh {
			s.group = slices.Delete(s.group, i, i+1)
			return
		}
	}
	if s.sel == nil {
		s.sel, s.placing = sh, true
		return
	}
	s.group = append(s.group, sh)
	s.placing = true
}

// selectRange selects every selectable player ship in the ships tab from
// the anchor (groupAt) through sh, inclusive, replacing the selection.
// The anchor is left as it was. Foreign or hidden-lane rows in the span
// are skipped.
func (s *systemScreen) selectRange(sh *game.Starship) {
	s.psel, s.fsel, s.back, s.move, s.aim = nil, nil, nil, moveMode{}, false
	s.groupPick = true
	rows := s.listRows()[shipsTab]
	from, to := s.rowOf(s.groupAt), s.rowOf(sh)
	if from < 0 || to < 0 {
		s.setOnly(sh, true)
		s.groupAt = sh
		return
	}
	if from > to {
		from, to = to, from
	}
	var picked []*game.Starship
	for _, i := range rows[from : to+1] {
		b := &s.bodies[i]
		if s.selectable(b) {
			picked = append(picked, b.ship)
		}
	}
	if len(picked) == 0 {
		s.setOnly(nil, false)
		return
	}
	s.sel, s.group, s.placing = sh, nil, true
	if !slices.Contains(picked, sh) {
		s.sel = picked[0]
	}
	for _, p := range picked {
		if p != s.sel {
			s.group = append(s.group, p)
		}
	}
}

// rowOf is sh's index in the ships tab, −1 when it is not listed.
func (s *systemScreen) rowOf(sh *game.Starship) int {
	if sh == nil {
		return -1
	}
	for i, idx := range s.listRows()[shipsTab] {
		if s.bodies[idx].ship == sh {
			return i
		}
	}
	return -1
}

// shipKept reports sh still belongs in the selection: at this star, out
// of the lanes, listed among the bodies (a replay keeps a selected one
// the model still holds here). An orbiting ship is the planet screen's
// unless the lists are mid-pick (groupPick): a Ctrl or Shift click can
// include ships in orbit so they leave with the group.
func (s *systemScreen) shipKept(sh *game.Starship) bool {
	if sh == nil {
		return false
	}
	if s.replay != nil && sh.Star == s.star && s.g != nil && s.g.OwnerOf(sh) != nil {
		return true
	}
	if sh.Lane >= 0 {
		return false
	}
	inOrbit := sh != s.anim.ship && sh.Orbit >= 0
	if inOrbit && !s.groupPick {
		return false
	}
	return slices.ContainsFunc(s.bodies, func(b body) bool { return b.ship == sh })
}

// pruneGroup drops ships that have left (rebuild) and promotes the next
// group member if the primary is gone; groupPick ends once none remain.
func (s *systemScreen) pruneGroup() {
	if s.sel != nil && !s.shipKept(s.sel) {
		s.sel = nil
		s.move = moveMode{}
	}
	s.group = slices.DeleteFunc(s.group, func(sh *game.Starship) bool {
		return sh == s.sel || !s.shipKept(sh)
	})
	if s.sel == nil && len(s.group) > 0 {
		s.sel, s.group = s.group[0], s.group[1:]
	}
	if s.sel == nil {
		s.groupPick = false
	}
}
