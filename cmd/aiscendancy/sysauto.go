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

// combatButtons is the banner's buttons under its hint: auto-attack,
// then select all.
func combatButtons(a *app) [2]rect {
	x := sysArea.X0 + padX
	y := sysArea.Y0 + padY + int(bigFace.Size*1.25+smallFace.Size*1.25) + 4
	h := int(bigFace.Size*1.25) + 8
	w0 := int(ui.Width("Auto-attack: OFF ("+a.keyLabel(bindAutoAttack)+")", bigFace)) + 20
	w1 := int(ui.Width(selectAllLabel, bigFace)) + 20
	r0 := rect{x, y, x + w0, y + h}
	r1 := rect{r0.X1 + 8, y, r0.X1 + 8 + w1, y + h}
	return [2]rect{r0, r1}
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
	default:
		return false
	}
	return true
}

// drawCombatButtons paints the banner's buttons, the hovered one lit.
func (s *systemScreen) drawCombatButtons(a *app, frame *ebiten.Image) {
	x, y := a.mouse()
	bs := combatButtons(a)
	drawButton(frame, bs[0], autoAttackLabel(a), bs[0].has(x, y))
	drawButton(frame, bs[1], selectAllLabel, bs[1].has(x, y))
}

// selectAll selects every player ship here out of the lanes, in orbit
// too (they can be sent anywhere; in orbit they do not fire), the lists
// staying up as after a Ctrl+click; none: a note.
func (s *systemScreen) selectAll(a *app) {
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
