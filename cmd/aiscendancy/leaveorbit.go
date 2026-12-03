package main

import (
	"errors"
	"fmt"
	"slices"

	"github.com/rewk/aiscendancy/game"
)

// leaveOrbitLabel is the group and fleet button; leaveW its width on
// the system list (bigFace plus padding, as navW).
const (
	leaveOrbitLabel = "Leave orbit"
	leaveW          = 124
)

// leaveSelectedOrbit takes every selected ship that is in orbit out now,
// free, with Empire.LeaveOrbit (the same rule as the planet dialog's
// Leave Orbit). Ships already in space or in a lane are left alone.
// Refitting ships are refused (command). Obstacles are refreshed after
// each success so the group spreads as LeaveOrbitTogether does. The
// ships that left are returned; firstErr is the first refusal when at
// least one left, or the only result when none did.
func leaveSelectedOrbit(e *game.Empire, g *game.Game, ships []*game.Starship) (left []*game.Starship, firstErr error) {
	if e == nil || g == nil {
		return nil, errors.New("no game")
	}
	for _, sh := range ships {
		if sh == nil || sh.Lane >= 0 || sh.Orbit < 0 {
			continue
		}
		if err := e.LeaveOrbit(sh, g.Obstacles(sh)); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		left = append(left, sh)
	}
	if len(left) == 0 {
		if firstErr != nil {
			return nil, firstErr
		}
		return nil, errors.New("no selected ship is in orbit")
	}
	return left, firstErr
}

// groupLeaveOn reports a selected ship in orbit (Leave orbit is shown).
func (s *systemScreen) groupLeaveOn() bool {
	return slicesContainsOrbit(s.selectedShips())
}

func slicesContainsOrbit(ships []*game.Starship) bool {
	for _, sh := range ships {
		if sh != nil && sh.Lane < 0 && sh.Orbit >= 0 {
			return true
		}
	}
	return false
}

// groupLeaveRect is the group's Leave orbit button, left of Navigate…
// when it is shown.
func groupLeaveRect() rect {
	r := groupNavRect()
	return rect{r.X0 - stopGap - leaveW, r.Y0, r.X0 - stopGap, r.Y1}
}

// leaveOrbit is Leave orbit (the button or L) for the current
// selection: every ship in orbit leaves now, the group stays selected
// in space so it can be moved or Navigated together.
func (s *systemScreen) leaveOrbit(a *app) error {
	left, err := leaveSelectedOrbit(a.e, a.g, s.selectedShips())
	if len(left) == 0 {
		return err
	}
	s.rebuild()
	s.groupPick, s.placing, s.listTab = true, true, shipsTab
	s.note(fmt.Sprintf("%d ship%s left orbit", len(left), plural(len(left))))
	return err
}

// selectOrbit selects every player ship here in sh's orbit (the planet
// it is parked at), lists staying up for more picks.
func (s *systemScreen) selectOrbit(a *app, sh *game.Starship) {
	if sh == nil || sh.Orbit < 0 || sh.Lane >= 0 || sh.Star != s.star {
		return
	}
	var ships []*game.Starship
	for i := range s.bodies {
		b := &s.bodies[i]
		if s.selectable(b) && b.ship.Star == s.star && b.ship.Lane < 0 && b.ship.Orbit == sh.Orbit {
			if !slices.Contains(ships, b.ship) {
				ships = append(ships, b.ship)
			}
		}
	}
	if len(ships) == 0 {
		return
	}
	a.uiClick()
	s.setOnly(sh, true)
	s.groupAt = sh
	s.listTab = shipsTab
	for _, p := range ships {
		if p != s.sel {
			s.group = append(s.group, p)
		}
	}
	s.note(fmt.Sprintf("%d ship%s in orbit of %s", len(ships), plural(len(ships)), s.e.Planet(s.star, sh.Orbit).Name))
}

// orbitDbl reports a second click on the same orbiting ship within the
// fleet list's double-click window (fleetDblTicks).
func (s *systemScreen) orbitDbl(sh *game.Starship) bool {
	return sh != nil && s.orbitClickShip == sh && s.tick-s.orbitClickAt <= fleetDblTicks
}

func (s *systemScreen) markOrbitClick(sh *game.Starship) {
	s.orbitClickShip, s.orbitClickAt = sh, s.tick
}

// doLeaveOrbit is Leave orbit on the fleet list: the same LeaveOrbit
// rule, the selection kept, a toast for the result.
func (s *fleetScreen) doLeaveOrbit(a *app) {
	s.prune(a.e)
	left, err := leaveSelectedOrbit(a.e, a.g, s.selectedShips())
	if len(left) == 0 {
		if err != nil {
			a.toastFor(err.Error(), true)
		}
		return
	}
	a.toastFor(fmt.Sprintf("%d ship%s left orbit", len(left), plural(len(left))), false)
}
