package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

func TestFleetListSelect(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	home := e.Cluster.Home
	var ships []*game.Starship
	for range 3 {
		sh := e.Spawn(fixtureShip, home, 0)
		sh.Orbit, sh.Pos = -1, game.Vec3{X: 0.2, Z: -0.4}
		ships = append(ships, sh)
	}
	a := testApp(g)
	s := newFleetScreen()
	a.push(s)

	s.clickEntry(a, 0)
	if s.sel != ships[0] || len(s.group) != 0 {
		t.Fatalf("plain click: sel %v group %d", s.sel, len(s.group))
	}
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	s.clickEntry(a, 1)
	got := s.selectedShips()
	if len(got) != 2 || !slices.Contains(got, ships[0]) || !slices.Contains(got, ships[1]) {
		t.Fatalf("Ctrl+click add: %v", names(got))
	}
	// Shift+click the last from the first anchor (re-Ctrl the first, then Shift).
	s.clickEntry(a, 0)
	holding(t, []ebiten.Key{ebiten.KeyShiftLeft})
	s.clickEntry(a, 2)
	got = s.selectedShips()
	if len(got) != 3 {
		t.Fatalf("Shift+click range: %v", names(got))
	}
	holding(t, nil)
	s.clickEntry(a, 2)
	if s.sel != ships[2] || len(s.group) != 0 {
		t.Fatalf("plain click cleared the group: sel %v group %d", s.sel, len(s.group))
	}
}

func TestFleetGroupKeys(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	home := e.Cluster.Home
	sh0 := e.Spawn(fixtureShip, home, 0)
	sh1 := e.Spawn(fixtureShip, home, 0)
	sh0.Orbit, sh1.Orbit = -1, -1
	a := testApp(g)
	s := newFleetScreen()
	a.push(s)
	s.sel, s.group, s.groupAt = sh0, []*game.Starship{sh1}, sh0

	holding(t, []ebiten.Key{ebiten.KeyControlLeft}, ebiten.Key3)
	if !a.fleetGroupKeys() || len(a.fleetGroups[2]) != 2 {
		t.Fatalf("Ctrl+3 did not save: %v", a.fleetGroups[2])
	}
	s.dropSelection()
	holding(t, nil, ebiten.Key3)
	if !a.fleetGroupKeys() || !s.isSelected(sh0) || !s.isSelected(sh1) {
		t.Fatalf("3 did not recall: sel %v group %d", s.sel, len(s.group))
	}

	sh1.Hull = 0
	a.pruneFleetGroups()
	if len(a.fleetGroups[2]) != 1 || a.fleetGroups[2][0] != sh0 {
		t.Fatalf("destroyed ship left in the group: %v", a.fleetGroups[2])
	}
}

func TestFleetCancelOrders(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	home := e.Cluster.Home
	sh0 := e.Spawn(fixtureShip, home, 0)
	sh1 := e.Spawn(fixtureShip, home, 0)
	sh0.Orbit, sh1.Orbit = -1, -1
	planet := game.Order{Kind: game.GoToPlanet, Planet: 1}
	if err := e.Order(sh0, planet); err != nil {
		t.Fatal(err)
	}
	if err := e.Order(sh1, planet); err != nil {
		t.Fatal(err)
	}
	a := testApp(g)
	s := newFleetScreen()
	s.sel, s.group = sh0, []*game.Starship{sh1}
	s.cancelOrders(a)
	if sh0.Order.Kind != game.NoOrder || sh1.Order.Kind != game.NoOrder {
		t.Fatalf("cancel left orders %+v %+v", sh0.Order, sh1.Order)
	}
}
