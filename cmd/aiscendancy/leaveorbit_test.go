package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// A plain click on a ship in orbit in the lists selects it (the lists
// stay up); a later click after the double-click window opens its
// planet dialog; a double-click selects every friendly ship in that
// orbit; Leave orbit (the button and L) takes the group out at once,
// keeps them selected, and they can then take a group order.
func TestListOrbitSelectAndLeave(t *testing.T) {
	e, v, ships := shipScreen(t)
	// shipScreen's ships start in orbit of planet 0.
	a := testApp(v.g)
	v.listTab = shipsTab
	if ships[0].Orbit != 0 || ships[1].Orbit != 0 {
		t.Fatalf("fixture: not in orbit (%d %d)", ships[0].Orbit, ships[1].Orbit)
	}

	clickShipRow(t, a, v, ships[0])
	if v.sel != ships[0] || !v.groupPick || len(v.group) != 0 || len(a.stack) != 0 {
		t.Fatalf("plain click in orbit: sel %v pick %v group %d stack %d", v.sel, v.groupPick, len(v.group), len(a.stack))
	}
	v.rebuild()
	if !v.isSelected(ships[0]) {
		t.Fatal("rebuild dropped the orbiting selection")
	}

	// A later click on the same lone selection opens the planet dialog.
	v.tick += fleetDblTicks + 1
	clickShipRow(t, a, v, ships[0])
	if ps, ok := a.top().(*planetScreen); !ok || ps.star != v.star || ps.idx != 0 || ps.dlg == nil || ps.dlg.ship != ships[0] {
		t.Fatalf("later click: top %#v, want the planet dialog", a.top())
	}
	a.pop()

	e, v, ships = shipScreen(t)
	a = testApp(v.g)
	v.listTab = shipsTab
	clickShipRow(t, a, v, ships[0])
	v.tick++
	clickShipRow(t, a, v, ships[0])
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) || !v.groupPick || len(a.stack) != 0 {
		t.Fatalf("double-click: sel %v group %d pick %v stack %d", v.sel, len(v.group), v.groupPick, len(a.stack))
	}

	if !v.groupLeaveOn() {
		t.Fatal("Leave orbit hidden with ships in orbit selected")
	}
	r := groupLeaveRect()
	if r.X1 > groupNavRect().X0 || r.Y0 != groupNavRect().Y0 {
		t.Errorf("Leave orbit %+v should sit left of Navigate %+v", r, groupNavRect())
	}
	if !v.groupClick(a, float64(r.X0+2), float64(r.Y0+2)) {
		t.Fatal("Leave orbit click not taken")
	}
	if !ships[0].InSpace() || !ships[1].InSpace() {
		t.Fatalf("still in orbit: %d %d", ships[0].Orbit, ships[1].Orbit)
	}
	if !v.isSelected(ships[0]) || !v.isSelected(ships[1]) || !v.groupPick {
		t.Fatalf("leave dropped the group: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}
	if ships[0].Pos == ships[1].Pos {
		t.Error("left on the same point")
	}

	// They can now take a destination together.
	want := game.Order{Kind: game.GoToPlanet, Planet: 1}
	if err := v.order(e, want); err != nil || ships[0].Order != want || ships[1].Order != want {
		t.Fatalf("order after leave: %v %+v %+v", err, ships[0].Order, ships[1].Order)
	}

	// Ctrl+click still adds an orbiting ship; L is the same as the button.
	e, v, ships = shipScreen(t)
	a = testApp(v.g)
	v.listTab = shipsTab
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil)
	if err := v.leaveOrbit(a); err != nil || !ships[0].InSpace() || !ships[1].InSpace() {
		t.Fatalf("L: %v orbits %d %d", err, ships[0].Orbit, ships[1].Orbit)
	}
}

func TestLeaveOrbitButtonWidth(t *testing.T) {
	if w := ui.Width(leaveOrbitLabel, bigFace); w+4*zoom > leaveW {
		t.Errorf("label %.0f px in a %d px button", w, leaveW)
	}
}
