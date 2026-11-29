package main

import (
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// The fleet list's order box: Navigate... and Stop do nothing with no
// selection; with ships selected Navigate... opens the starmap pick,
// a star sends them all as one convoy and returns to the list, and Stop
// cancels their orders.
func TestFleetNavigateButton(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	home := e.Cluster.Home
	a := testApp(g)
	s := newFleetScreen()
	a.push(s)
	var ships []*game.Starship
	for range 2 {
		sh := e.Spawn(fixtureShip, home, 0)
		sh.Orbit, sh.Pos = -1, game.Vec3{X: 0.2, Z: -0.4}
		ships = append(ships, sh)
	}

	b := fleetActBox()
	navX, y := float64(b.X0+padX+4), float64(b.Y0+padY)+filterLineH+6
	stopX := float64(b.X1 - padX - 4)
	if fleetActAt(navX, y) != actNavigate || fleetActAt(stopX, y) != actStop {
		t.Fatalf("buttons at (%v,%v) / (%v,%v): %d %d", navX, y, stopX, y, fleetActAt(navX, y), fleetActAt(stopX, y))
	}
	if fleetActAt(navX, float64(b.Y0+padY)+2) != actNone {
		t.Error("the 'N selected' line is a button")
	}
	if b.Y1 > newsBox.Y0 || b.Y0 < mapStack[4].Y1 {
		t.Errorf("order box %v overlaps the name box %v or the news %v", b, mapStack[4], newsBox)
	}

	s.pressAct(a, actNavigate)
	if a.top() != s {
		t.Fatalf("Navigate with nothing selected opened %T", a.top())
	}

	s.selectShown(a)
	s.pressAct(a, actNavigate)
	m, ok := a.top().(*starmapScreen)
	if !ok || m.nav == nil {
		t.Fatalf("Navigate opened %T", a.top())
	}
	if n := len(navShips(a)); n != 2 {
		t.Fatalf("the pick sends %d ships, want 2", n)
	}
	dest := -1
	for st := range e.Cluster.Stars {
		if st == home {
			continue
		}
		_, e0 := e.Route(ships[0], st)
		_, e1 := e.Route(ships[1], st)
		if e0 == nil && e1 == nil {
			dest = st
			break
		}
	}
	if dest < 0 {
		t.Skip("fixture: no star both can reach")
	}
	if err := m.navClick(a, dest); err != nil {
		t.Fatal(err)
	}
	if a.top() != s {
		t.Errorf("after the pick the top is %T, want the fleet list", a.top())
	}
	for _, sh := range ships {
		if sh.Order.Kind != game.GoToSystem || sh.Order.Star != dest {
			t.Errorf("%s: order %+v", sh.Name, sh.Order)
		}
	}
	if ships[0].Convoy == 0 || ships[0].Convoy != ships[1].Convoy {
		t.Errorf("convoys %d %d", ships[0].Convoy, ships[1].Convoy)
	}

	if len(s.selectedShips()) != 0 {
		t.Errorf("the sent ships stay selected: %d", len(s.selectedShips()))
	}
	s.selectShown(a) // sending drops the selection, as N always has
	s.pressAct(a, actStop)
	for _, sh := range ships {
		if sh.Order.Kind != game.NoOrder || sh.Convoy != 0 {
			t.Errorf("after Stop %s: order %+v convoy %d", sh.Name, sh.Order, sh.Convoy)
		}
	}
}
