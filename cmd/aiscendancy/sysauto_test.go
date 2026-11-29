package main

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// nextTo puts sh in space beside foe, well inside every gun's range.
func nextTo(sh, foe *game.Starship) {
	sh.Orbit = -1
	sh.Pos = game.Vec3{X: foe.Pos.X + 0.02, Y: foe.Pos.Y, Z: foe.Pos.Z}
}

// raiderOf is empire 1's first ship (roundApp's Raider).
func raiderOf(a *app) *game.Starship { return a.g.Empires[1].Ships[0] }

// With auto-attack on, a stepped round fires the player's guns with
// nothing armed by hand; off, the player's ship deals nothing.
func TestAutoAttackStep(t *testing.T) {
	for _, on := range []bool{false, true} {
		a, v, gun := roundApp(t)
		nextTo(gun, raiderOf(a))
		gun.Order = game.Order{}
		a.autoAttack = on
		a.stepRound(v)
		dealt := strings.Contains(a.toast, "dealt")
		if dealt != on {
			t.Errorf("auto-attack %v: toast %q", on, a.toast)
		}
	}
}

// End of the day with auto-attack: the player keeps fighting past the
// first round (manual rounds, AutoFire each), and the day's warning
// does not hold it back.
func TestAutoAttackFinishDay(t *testing.T) {
	a, _, gun := roundApp(t)
	nextTo(gun, raiderOf(a))
	gun.Order = game.Order{}
	a.autoAttack = true
	if st := a.restless(); len(st) == 0 {
		t.Fatal("fixture: no restless star")
	}
	ran := false
	a.askDay(func() { ran = true })
	if !ran || a.warn != nil {
		t.Fatalf("auto-attack: the warning held the day (ran %v)", ran)
	}
	d := a.beginDay()
	a.finishDay(d)
}

// Ctrl+A selects every player ship here; the bindings ignore
// their key while Ctrl is held (A is the galaxy map).
func TestSelectAllAndCtrl(t *testing.T) {
	a, v, gun := roundApp(t)
	second := a.e.Spawn(game.FixtureGunboat, gun.Star, a.e.Colonies[0].PlanetIdx)
	nextTo(second, gun)
	v.rebuild()
	v.selectAll(a)
	got := v.selectedShips()
	if len(got) < 2 || !v.isSelected(gun) || !v.isSelected(second) {
		t.Fatalf("select all: %d ships, gun %v second %v", len(got), v.isSelected(gun), v.isSelected(second))
	}
	savedJ, savedP := keyJustPressed, keyPressed
	t.Cleanup(func() { keyJustPressed, keyPressed = savedJ, savedP })
	keyJustPressed = func(k ebiten.Key) bool { return k == ebiten.KeyA }
	keyPressed = func(k ebiten.Key) bool { return k == ebiten.KeyControlLeft }
	if a.bindDown(bindGalaxy) {
		t.Error("Ctrl+A also read as the galaxy key")
	}
	keyPressed = func(ebiten.Key) bool { return false }
	if !a.bindDown(bindGalaxy) {
		t.Error("A alone not read as the galaxy key")
	}
}

// A group's fire order arms every selected ship's guns that reach the
// target, each with its own weapons.
func TestGroupFire(t *testing.T) {
	a, v, gun := roundApp(t)
	foe := raiderOf(a)
	nextTo(gun, foe)
	second := a.e.Spawn(game.FixtureGunboat, gun.Star, a.e.Colonies[0].PlanetIdx)
	nextTo(second, foe)
	second.Pos.Z += 0.01
	v.rebuild()
	v.setOnly(gun, true)
	v.group = []*game.Starship{second}
	if err := v.groupFire(a, foe); err != nil {
		t.Fatal(err)
	}
	if len(gun.Armed) == 0 || len(second.Armed) == 0 {
		t.Errorf("armed: gun %d, second %d", len(gun.Armed), len(second.Armed))
	}
}

// With a group picked in the lists, the group's Navigate… opens the pick
// map; a star picked there sends every ship as one convoy; the group's
// Stop then cancels them all.
func TestGroupNavigateButton(t *testing.T) {
	a, v, home := roundApp(t)
	gun := a.e.Spawn(game.FixtureColonyShip, home.Star, a.e.Colonies[0].PlanetIdx) // lane drives
	second := a.e.Spawn(game.FixtureColonyShip, home.Star, a.e.Colonies[0].PlanetIdx)
	nextTo(gun, home)
	nextTo(second, gun)
	v.rebuild()
	v.setOnly(gun, true)
	v.group = []*game.Starship{second}
	if !v.groupBtnsOn(a) {
		t.Fatal("the group's buttons are off")
	}
	r := groupNavRect()
	if !v.groupClick(a, float64(r.X0+2), float64(r.Y0+2)) {
		t.Fatal("Navigate… not taken")
	}
	m, ok := a.top().(*starmapScreen)
	if !ok || m.nav == nil || len(navShips(a)) != 2 {
		t.Fatalf("top %T, ships %d", a.top(), len(navShips(a)))
	}
	dest := -1
	for st := range a.cl.Stars {
		if st != gun.Star {
			if _, err := a.e.Route(gun, st); err == nil {
				if _, err := a.e.Route(second, st); err == nil {
					dest = st
					break
				}
			}
		}
	}
	if dest < 0 {
		t.Skip("fixture: no star both can reach")
	}
	if err := m.navClick(a, dest); err != nil {
		t.Fatal(err)
	}
	if gun.Order.Kind != game.GoToSystem || second.Order.Kind != game.GoToSystem || gun.Convoy == 0 || gun.Convoy != second.Convoy {
		t.Fatalf("orders %+v %+v, convoys %d %d", gun.Order, second.Order, gun.Convoy, second.Convoy)
	}
	v.setOnly(gun, true)
	v.group = []*game.Starship{second}
	s := groupStopRect()
	if !v.groupStopOn() || !v.groupClick(a, float64(s.X0+2), float64(s.Y0+2)) {
		t.Fatal("Stop not taken")
	}
	if gun.Order.Kind != game.NoOrder || second.Order.Kind != game.NoOrder || gun.Convoy != 0 {
		t.Errorf("after Stop: %+v %+v convoy %d", gun.Order, second.Order, gun.Convoy)
	}
}
