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

// Build all sits on the title row (the box is no taller), opens the
// designer so Build fills every free yard, and is refused when none are
// free. Busy yards stay as they are.
func TestYardsBuildAll(t *testing.T) {
	a, home := yardsApp(t)
	s := newPlanetScreen(home.Star, home.PlanetIdx)
	s.Enter(a)
	rows := yardRows(home)
	if len(rows) != 3 || !rows[2].free {
		t.Fatalf("fixture: rows %+v", rows)
	}
	b := yardBox(len(rows))
	all := yardAllRect(b)
	if all.Y0 < b.Y0 || all.Y1 > b.Y0+yardTitleH || all.X1 > b.X1 || all.X0 < b.X0 {
		t.Fatalf("Build all %+v outside the title of %+v", all, b)
	}
	for k := range rows {
		if r := yardRowRect(b, k); overlaps(r, float64(all.X0), float64(all.Y0), float64(all.X1), float64(all.Y1)) {
			t.Fatalf("Build all %+v overlaps row %d %+v", all, k, r)
		}
	}
	cx, cy := float64(all.X0+all.X1)/2, float64(all.Y0+all.Y1)/2
	s.hoverAt(a, cx, cy)
	if s.yardOn != yardAllHit || s.cellOK || s.slotOK {
		t.Fatalf("hover: on %d, cell %v, slot %v", s.yardOn, s.cellOK, s.slotOK)
	}
	if line := s.yardAllLine(a); !strings.Contains(line, "free yard") {
		t.Errorf("line %q", line)
	}
	push, err := s.leftClick(a)
	ds, ok := push.(*designScreen)
	if !ok || err != nil || !ds.buildAll || ds.col != home {
		t.Fatalf("click: %T %v all %v", push, err, ok && ds.buildAll)
	}

	// One free yard at a 3-yard colony: Build all starts that one, the
	// two already building stay.
	r := a.e.Research
	ds.add(r, game.Part{Best: true, Cat: game.Generator})
	ds.add(r, game.Part{Best: true, Cat: game.Drive})
	if ds.handleKeys(a, nil, desKeys{enter: true}) || ds.box == nil {
		t.Fatalf("Enter: box %+v", ds.box)
	}
	for range 20 {
		ds.handleKeys(a, nil, desKeys{backspace: true})
	}
	ds.handleKeys(a, []rune("Trio"), desKeys{})
	if !ds.handleKeys(a, nil, desKeys{enter: true}) {
		t.Fatalf("not built: %q", ds.box.err)
	}
	if home.FreeYards() != 0 || len(home.ShipProjects()) != 3 {
		t.Fatalf("after Build all: %d free, %d building", home.FreeYards(), len(home.ShipProjects()))
	}
	var got string
	for _, pj := range home.ShipProjects() {
		if pj.ShipName == "Trio" {
			got = pj.ShipName
		}
	}
	if got != "Trio" {
		t.Errorf("names: no Trio in %v", home.ShipProjects())
	}

	// No free yard: the button says why, a click does not open the designer.
	s.hoverAt(a, cx, cy)
	if err := yardAllErr(a.e, home); err == nil {
		t.Fatal("expected no free yard")
	}
	if push, err := s.clickYardAll(a); push != nil || err == nil {
		t.Errorf("none free: %T, %v", push, err)
	}
}

// The box's height is unchanged with the button on the title (4:3 and
// 16:9), and the button stays on the screen.
func TestYardsBuildAllLayout(t *testing.T) {
	defer resetLayout()
	a, home := yardsApp(t)
	s := newPlanetScreen(home.Star, home.PlanetIdx)
	s.Enter(a)
	for _, w := range []int{baseW, wideW} {
		screenW = w
		applyLayout()
		rows := yardRows(home)
		b := yardBox(len(rows))
		all := yardAllRect(b)
		if all.X0 < b.X0 || all.X1 > b.X1 || all.Y1 > planetArea.Y1 || all.X1 > screenW {
			t.Errorf("w %d: button %+v box %+v screen %d", w, all, b, screenW)
		}
		if b.Y1-b.Y0 != yardTitleH+len(rows)*yardRowH+yardPadBot {
			t.Errorf("w %d: box height changed: %+v", w, b)
		}
	}
}
