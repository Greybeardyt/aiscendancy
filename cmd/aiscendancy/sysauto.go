package main

import (
	"errors"
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// greybord's combat helpers on the system screen:
//
//   - Auto-attack (K, or the combat banner's button): every round the
//     player's ships fire every gun they can at the hostiles in range
//     (bot.AutoFire, run by stepRound and finishDay). Shots armed by hand
//     are kept; the guns left are filled. Saved as "auto-attack" in the
//     config file.
//   - Select all (Ctrl+A, or the banner's button): every player ship
//     here joins the selection, so a destination, Navigate… or a fire
//     order goes to all of them (a ship in orbit does not fire).
//   - Ctrl+click on a ship in the 3D view adds it to the selection or
//     drops it, as in the ships list.
//   - With two or more ships selected, F at the hovered hostile, or a
//     click on a hostile, arms every selected ship's weapons that reach
//     it (groupFire), each ship with its own guns and range.
//   - Next round and Skip to 30 (the combat banner's second row; Skip
//     to 30 is also the top-right Auto button in combat): one mid-day
//     round, or every quiet round left up to RoundCap (skipToCap).

// toggleAutoAttack flips the auto-attack, toasts it and writes it to
// the config file (none in tests).
func (a *app) toggleAutoAttack() {
	a.autoAttack = !a.autoAttack
	a.uiClick()
	if a.configPath != "" {
		if err := writeConfig(a.configPath, map[string]any{"auto-attack": a.autoAttack}); err != nil {
			a.toastFor("auto-attack not saved: "+err.Error(), true)
			return
		}
	}
	a.toastFor(autoAttackLabel(a), false)
}

// autoAttackLabel is the auto-attack's state with its key.
func autoAttackLabel(a *app) string {
	on := "OFF"
	if a.autoAttack {
		on = "ON"
	}
	return fmt.Sprintf("Auto-attack: %s (%s)", on, a.keyLabel(bindAutoAttack))
}

// selectAllLabel is the select-all button's text.
const selectAllLabel = "Select all ships (Ctrl+A)"

const (
	nextRoundLabel = "Next round"
	skipTo30Label  = "Skip to 30"
)

// combatButtons is the banner's buttons under its hint: auto-attack and
// select all on the first row, next round and skip to 30 on the second.
func combatButtons(a *app) []rect {
	x := sysArea.X0 + padX
	y := sysArea.Y0 + padY + int(bigFace.Size*1.25+smallFace.Size*1.25) + 4
	h := int(bigFace.Size*1.25) + 8
	w0 := int(ui.Width("Auto-attack: OFF ("+a.keyLabel(bindAutoAttack)+")", bigFace)) + 20
	w1 := int(ui.Width(selectAllLabel, bigFace)) + 20
	w2 := int(ui.Width(nextRoundLabel, bigFace)) + 20
	w3 := int(ui.Width(skipTo30Label, bigFace)) + 20
	r0 := rect{x, y, x + w0, y + h}
	r1 := rect{r0.X1 + 8, y, r0.X1 + 8 + w1, y + h}
	y2 := r0.Y1 + 8
	r2 := rect{x, y2, x + w2, y2 + h}
	r3 := rect{r2.X1 + 8, y2, r2.X1 + 8 + w3, y2 + h}
	return []rect{r0, r1, r2, r3}
}

// bannerClick acts on a click on a combat banner button, reporting it
// took the click.
func (s *systemScreen) bannerClick(a *app, x, y float64) bool {
	bs := combatButtons(a)
	switch {
	case bs[0].has(x, y):
		a.toggleAutoAttack()
	case bs[1].has(x, y):
		s.selectAll(a)
	case len(bs) > 2 && bs[2].has(x, y):
		a.uiClick()
		a.stepRound(s)
	case len(bs) > 3 && bs[3].has(x, y):
		a.uiClick()
		a.skipToCap(s)
	default:
		return false
	}
	return true
}

// drawCombatButtons paints the banner's buttons, the hovered one lit.
func (s *systemScreen) drawCombatButtons(a *app, frame *ebiten.Image) {
	x, y := a.mouse()
	labels := []string{autoAttackLabel(a), selectAllLabel, nextRoundLabel, skipTo30Label}
	for i, r := range combatButtons(a) {
		drawButton(frame, r, labels[i], r.has(x, y))
	}
}

// selectAll is Ctrl+A (or the banner's button). With an orbit context —
// a selected planet, or a selection that is all in one orbit — it
// selects every friendly ship in that orbit. Otherwise it selects every
// player ship here out of the lanes, in orbit too (they can be sent
// anywhere; in orbit they do not fire). The lists stay up as after a
// Ctrl+click; none: a note.
func (s *systemScreen) selectAll(a *app) {
	if sh, ok := s.orbitContext(); ok {
		if sh == nil {
			s.fail(errors.New("no ship of ours in this orbit"))
			return
		}
		s.selectOrbit(a, sh)
		return
	}
	var ships []*game.Starship
	for i := range s.bodies {
		b := &s.bodies[i]
		if s.selectable(b) && !slices.Contains(ships, b.ship) {
			ships = append(ships, b.ship)
		}
	}
	if len(ships) == 0 {
		s.fail(errors.New("no ship of ours to select here"))
		return
	}
	a.uiClick()
	s.setOnly(ships[0], true)
	s.group, s.groupAt = ships[1:], ships[0]
	s.note(fmt.Sprintf("%d ship%s selected", len(ships), plural(len(ships))))
}

// orbitContext is a selected planet or a selection that is all parked
// in one orbit here. ok is false when there is no such context (Ctrl+A
// then takes every ship in the system). sh is one ship in that orbit,
// or nil when the planet's orbit is empty.
func (s *systemScreen) orbitContext() (sh *game.Starship, ok bool) {
	if s.psel != nil {
		return s.firstInOrbitOf(s.psel), true
	}
	if s.sel == nil || s.sel.Lane >= 0 || s.sel.Orbit < 0 || s.sel.Star != s.star {
		return nil, false
	}
	for _, p := range s.selectedShips() {
		if p == nil || p.Lane >= 0 || p.Orbit != s.sel.Orbit || p.Star != s.star {
			return nil, false
		}
	}
	return s.sel, true
}

// firstInOrbitOf is one player ship parked in p's orbit at this star.
func (s *systemScreen) firstInOrbitOf(p *game.Planet) *game.Starship {
	if p == nil || s.e == nil {
		return nil
	}
	for i := range s.bodies {
		b := &s.bodies[i]
		if !s.selectable(b) || b.ship.Lane >= 0 || b.ship.Orbit < 0 || b.ship.Star != s.star {
			continue
		}
		if s.e.Planet(s.star, b.ship.Orbit) == p {
			return b.ship
		}
	}
	return nil
}

// ctrlPick is a Ctrl+click at (x, y) in the view on a player ship: it
// joins the selection or leaves it (toggleGroup). False: no such ship,
// the click goes on as usual.
func (s *systemScreen) ctrlPick(a *app, x, y float64) bool {
	if !sysArea.has(x, y) {
		return false
	}
	b := pickBody(s.placeAll(), x, y)
	if !s.selectable(b) {
		return false
	}
	s.toggleGroup(b.ship)
	s.groupAt = b.ship
	a.uiClick()
	return true
}

// groupFire arms, at t, every weapon of every selected ship that can
// fire at it (CanFire: range, energy, shots; Arm: generators), higher
// Level first; the shots armed are noted, none: the first refusal.
func (s *systemScreen) groupFire(a *app, t *game.Starship) error {
	if a.g == nil || a.e == nil {
		return errors.New("no game")
	}
	sg, err := hostileSighting(a, t)
	if err != nil {
		return err
	}
	n, ships := 0, 0
	var first error
	for _, sh := range s.selectedShips() {
		ws := []int{}
		for p, gz := range sh.Design.Parts {
			if game.Gizmos[gz].Cat == game.Weapon && !sh.ArmedPart(p) {
				ws = append(ws, p)
			}
		}
		slices.SortStableFunc(ws, func(p, q int) int {
			return game.Gizmos[sh.Design.Parts[q]].Level - game.Gizmos[sh.Design.Parts[p]].Level
		})
		armed := false
		for _, p := range ws {
			err := sh.CanFire(a.cl, p, t)
			if err == nil {
				err = a.e.Arm(sh, p, sg)
			}
			if err != nil {
				if first == nil {
					first = fmt.Errorf("%s: %v", sh.Name, err)
				}
				continue
			}
			n, armed = n+1, true
		}
		if armed {
			ships++
		}
	}
	if n == 0 {
		if first == nil {
			first = errors.New("no selected ship can fire at it")
		}
		return first
	}
	s.note(fmt.Sprintf("%d shot%s armed from %d ship%s", n, plural(n), ships, plural(ships)))
	return nil
}
