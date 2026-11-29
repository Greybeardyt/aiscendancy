package main

import (
	"strings"
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// yardsApp is an app whose home has three Shipyards, a ship building in
// the main project and one in a yard.
func yardsApp(t *testing.T) (*app, *game.Colony) {
	t.Helper()
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	for _, tc := range []game.Tech{game.OrbitalStructures, game.InterplanetaryExploration, game.TonklinDiary,
		game.Xenobiology, game.EnvironmentalEncapsulation, game.SpacetimeSurfing} {
		e.Research.Grant(tc)
	}
	home := e.Colonies[0]
	for slot := range 3 {
		if err := home.Planet.BuildOrbital(slot, game.Shipyard); err != nil {
			t.Fatal(err)
		}
	}
	home.Pop = home.Busy() + 3*game.Ship.Info().UsePop + 1
	d, _ := game.ScoutShip(e.Research)
	for _, name := range []string{"One", "Two"} {
		if err := e.BuildShipNamed(home, d, name); err != nil {
			t.Fatal(err)
		}
	}
	return testApp(g), home
}

// The ships list shows every concurrent build, each with its own name
// and days; the yards box lists them, then the free yard.
func TestYardsListed(t *testing.T) {
	a, home := yardsApp(t)
	e := a.e
	if n := fleetEntries(e); n != len(e.Ships)+2 {
		t.Fatalf("%d entries", n)
	}
	for k, name := range []string{"One", "Two"} {
		b := build(e, len(e.Ships)+k)
		if l := buildLines(b); l[0] != name || l[1] != "yard "+home.Planet.Name || !strings.HasPrefix(l[2], "being built, ") {
			t.Errorf("build %d: %q", k, l)
		}
	}
	if b := build(e, len(e.Ships)+1); b.pj != home.Yards[0] {
		t.Error("the second build is not the yard's ship")
	}
	if !strings.Contains(fleetCounts(e), "2 building") {
		t.Errorf("counts %q", fleetCounts(e))
	}
	rows := yardRows(home)
	if len(rows) != 3 || rows[0].pj != home.Project || rows[1].pj != home.Yards[0] || !rows[2].free {
		t.Fatalf("rows %+v", rows)
	}
}

// A free yard's row opens the designer; a yard ship's asks to cancel and
// a yes drops it.
func TestYardsClicks(t *testing.T) {
	a, home := yardsApp(t)
	s := newPlanetScreen(home.Star, home.PlanetIdx)
	s.col, s.planet = home, home.Planet
	push, err := s.clickYard(a, 2)
	if _, ok := push.(*designScreen); !ok || err != nil {
		t.Fatalf("free yard: %T, %v", push, err)
	}
	pj := home.Yards[0]
	if push, err := s.clickYard(a, 1); push != nil || err != nil || s.confirm == nil || s.doomed != pj {
		t.Fatalf("yard ship: %v, %v, confirm %v", push, err, s.confirm)
	}
	s.answerCancel(true)
	if len(home.Yards) != 0 || home.Project == nil {
		t.Errorf("after the cancel: %d yards, main %v", len(home.Yards), home.Project)
	}
}
