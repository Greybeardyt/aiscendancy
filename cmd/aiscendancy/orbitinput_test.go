package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// pointing fakes the cursor at native (x, y) and any mouse buttons as
// just pressed this tick; the real hooks are back after the test.
func pointing(t *testing.T, x, y float64, just ...ebiten.MouseButton) {
	t.Helper()
	savedC, savedP := testCursor, mouseJustPressed
	t.Cleanup(func() {
		testCursor, mouseJustPressed = savedC, savedP
	})
	testCursor = func() (float64, float64) { return x, y }
	mouseJustPressed = func(b ebiten.MouseButton) bool {
		for _, j := range just {
			if j == b {
				return true
			}
		}
		return false
	}
}

// tapAt is a press and a release at (x, y) on successive Update ticks,
// the way a real click arrives, not a helper that only calls listClick.
func tapAt(t *testing.T, a *app, x, y float64) {
	t.Helper()
	pointing(t, x, y, ebiten.MouseButtonLeft)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	pointing(t, x, y)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
}

// sysPushed is shipScreen's system view on the stack, lists on the
// ships tab, ready for Update.
func sysPushed(t *testing.T) (*app, *systemScreen, []*game.Starship) {
	t.Helper()
	_, v, ships := shipScreen(t)
	a := testApp(v.g)
	v.listTab = shipsTab
	a.push(v)
	return a, v, ships
}

// A press and release on an orbiting ship's list row selects it and
// does not open the ship panel; a second press inside the double-click
// window selects every friendly ship in that orbit; Ctrl+click adds or
// drops one; Ctrl+A with that orbit context takes the rest, and L
// then leaves with the group.
func TestOrbitListPressSelect(t *testing.T) {
	a, v, ships := sysPushed(t)
	x, y, ok := rowPoint(v, shipsTab, bodyOf(v, ships[0]))
	if !ok {
		t.Fatal("ships[0] has no visible list row")
	}

	tapAt(t, a, x, y)
	if v.sel != ships[0] || !v.groupPick || len(v.group) != 0 || len(a.stack) != 1 {
		t.Fatalf("plain press: sel %v pick %v group %d stack %d", v.sel, v.groupPick, len(v.group), len(a.stack))
	}
	if v.panelOn() {
		t.Fatal("plain press opened the single-ship panel")
	}

	// Second press on the same row, still in the double-click window.
	x2, y2, ok := rowPoint(v, shipsTab, bodyOf(v, ships[0]))
	if !ok {
		t.Fatal("ships[0] dropped from the list")
	}
	tapAt(t, a, x2, y2)
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) || !v.groupPick || len(a.stack) != 1 || v.panelOn() {
		t.Fatalf("double-click: sel %v group %d pick %v stack %d panel %v", v.sel, len(v.group), v.groupPick, len(a.stack), v.panelOn())
	}
}

// Ctrl+click on orbiting list rows adds or drops without opening a
// panel, and Ctrl+A after one orbiting ship is selected takes the rest
// of that orbit; with no orbit context it still takes every ship here.
func TestOrbitListCtrlSelectAndA(t *testing.T) {
	a, v, ships := sysPushed(t)
	x0, y0, ok := rowPoint(v, shipsTab, bodyOf(v, ships[0]))
	if !ok {
		t.Fatal("ships[0] has no visible list row")
	}
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	tapAt(t, a, x0, y0)
	holding(t, nil)
	if v.sel != ships[0] || !v.groupPick || len(v.group) != 0 || v.panelOn() || len(a.stack) != 1 {
		t.Fatalf("Ctrl+click: sel %v pick %v group %d panel %v stack %d", v.sel, v.groupPick, len(v.group), v.panelOn(), len(a.stack))
	}

	holding(t, []ebiten.Key{ebiten.KeyControlLeft}, ebiten.KeyA)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	holding(t, nil)
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) || !v.groupPick {
		t.Fatalf("Ctrl+A in orbit: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}

	pressing(t, ebiten.KeyL)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	if !ships[0].InSpace() || !ships[1].InSpace() {
		t.Fatalf("L after Ctrl+A: orbits %d %d", ships[0].Orbit, ships[1].Orbit)
	}
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) {
		t.Fatal("L dropped the group")
	}

	// A ship in space plus a selected planet's empty? With no orbit
	// context (a ship already in space selected, mixed? After leave,
	// they are in space: Ctrl+A takes every ship here.
	space := a.e.Spawn(fixtureShip, v.star, 0)
	space.Orbit = -1
	v.rebuild()
	v.setOnly(ships[0], true)
	v.selectAll(a)
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) || !v.isSelected(space) {
		t.Fatalf("Ctrl+A with ships in space: %d selected, space %v", len(v.selectedShips()), v.isSelected(space))
	}

	// A selected planet is an orbit context, even with ships in space.
	e, v2, inOrbit := shipScreen(t)
	a2 := testApp(v2.g)
	a2.push(v2)
	away := e.Spawn(fixtureShip, v2.star, 0)
	away.Orbit = -1
	v2.rebuild()
	v2.psel = e.Planet(v2.star, 0)
	v2.selectAll(a2)
	if !v2.isSelected(inOrbit[0]) || !v2.isSelected(inOrbit[1]) || v2.isSelected(away) {
		t.Fatalf("Ctrl+A with planet selected: orbit %v %v, space %v", v2.isSelected(inOrbit[0]), v2.isSelected(inOrbit[1]), v2.isSelected(away))
	}
}

// A press on a ship in the planet's orbit slots selects it and does not
// open its dialog; a second press in the window selects the whole
// orbit; Ctrl+click toggles; Ctrl+A and L work while the planet screen
// is on top.
func TestOrbitPlanetPressSelect(t *testing.T) {
	a, v, ships := sysPushed(t)
	ps := newPlanetScreen(v.star, 0)
	a.push(ps)
	os := ps.orbitShips(a)
	if len(os) < 2 || os[0].own != ships[0] {
		t.Fatalf("orbit ships %+v, want %v first", os, ships[0])
	}
	x, y := slotCentre(os[0].slot)

	tapAt(t, a, x, y)
	if ps.dlg != nil {
		t.Fatal("plain press opened the ship dialog")
	}
	if v.sel != ships[0] || !v.groupPick || len(v.group) != 0 {
		t.Fatalf("plain press: sel %v pick %v group %d", v.sel, v.groupPick, len(v.group))
	}

	tapAt(t, a, x, y)
	if ps.dlg != nil {
		t.Fatal("double-click opened the ship dialog")
	}
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) || !v.groupPick {
		t.Fatalf("double-click: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}

	// Fresh stack: Ctrl+click two slots, then L.
	a, v, ships = sysPushed(t)
	ps = newPlanetScreen(v.star, 0)
	a.push(ps)
	os = ps.orbitShips(a)
	x0, y0 := slotCentre(os[0].slot)
	x1, y1 := slotCentre(os[1].slot)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	tapAt(t, a, x0, y0)
	tapAt(t, a, x1, y1)
	holding(t, nil)
	if ps.dlg != nil {
		t.Fatal("Ctrl+click opened the ship dialog")
	}
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) {
		t.Fatalf("Ctrl+click: sel %v group %d", v.sel, len(v.group))
	}

	// Drop the second with another Ctrl+click, then Ctrl+A takes it back.
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	tapAt(t, a, x1, y1)
	holding(t, nil)
	if v.isSelected(ships[1]) {
		t.Fatal("Ctrl+click did not drop ships[1]")
	}
	holding(t, []ebiten.Key{ebiten.KeyControlLeft}, ebiten.KeyA)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	holding(t, nil)
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) {
		t.Fatalf("Ctrl+A on the planet: sel %v group %d", v.sel, len(v.group))
	}

	pressing(t, ebiten.KeyL)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	if !ships[0].InSpace() || !ships[1].InSpace() {
		t.Fatalf("L on the planet: orbits %d %d", ships[0].Orbit, ships[1].Orbit)
	}
	if ps.dlg != nil {
		t.Fatal("L opened a dialog")
	}
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) {
		t.Fatal("L on the planet dropped the group")
	}

	// A later click after the window opens the dialog for a lone ship.
	pressing(t)
	holding(t, nil)
	a, v, ships = sysPushed(t)
	ps = newPlanetScreen(v.star, 0)
	a.push(ps)
	os = ps.orbitShips(a)
	x, y = slotCentre(os[0].slot)
	tapAt(t, a, x, y)
	if v.sel != ships[0] || ps.dlg != nil || ps.orbitClickShip != ships[0] {
		t.Fatalf("later-click setup: sel %v dlg %+v click %v at %d tick %d", v.sel, ps.dlg, ps.orbitClickShip, ps.orbitClickAt, ps.tick)
	}
	startAt := ps.orbitClickAt
	for i := 0; i < fleetDblTicks+2; i++ {
		pointing(t, x, y)
		if err := a.Update(); err != nil {
			t.Fatal(err)
		}
	}
	if ps.tick-startAt <= fleetDblTicks {
		t.Fatalf("wait too short: tick %d at %d", ps.tick, startAt)
	}
	pointing(t, x, y, ebiten.MouseButtonLeft)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	if ps.dlg == nil || ps.dlg.ship != ships[0] {
		t.Fatalf("later press: dialog %+v, want %v; sel %v group %d click %v tick %d at %d", ps.dlg, ships[0], v.sel, len(v.group), ps.orbitClickShip, ps.tick, ps.orbitClickAt)
	}
	if v.sel != ships[0] || len(v.group) != 0 {
		t.Fatalf("later click changed the selection: sel %v group %d", v.sel, len(v.group))
	}
}
