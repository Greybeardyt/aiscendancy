package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// fleetFilterFix: three ships of ours, two at home (one idle in
// space, one ordered to a planet), one idle at another star, and an
// enemy ship at war with us at that other star.
func fleetFilterFix(t *testing.T) (*app, *fleetScreen, [3]*game.Starship, int, int) {
	t.Helper()
	g := game.NewGame(1, []game.Species{game.Snovemdomas, game.Orfa}, game.Average)
	e, o := g.Empires[0], g.Empires[1]
	home := e.Cluster.Home
	away := e.Cluster.Lanes[0].A
	if away == home {
		away = e.Cluster.Lanes[0].B
	}
	g.Contact(0, 1)
	if _, err := g.DeclareWar(0, 1); err != nil {
		t.Fatal(err)
	}
	var sh [3]*game.Starship
	sh[0] = e.Spawn(fixtureShip, home, 0)
	sh[1] = e.Spawn(fixtureShip, home, 0)
	sh[2] = e.Spawn(fixtureShip, away, 0)
	for _, s := range sh {
		s.Orbit, s.Pos = -1, game.Vec3{X: 0.2, Z: -0.4}
	}
	sh[0].Name, sh[1].Name, sh[2].Name = "Beeg I", "Beeg II", "Wee Scout"
	sh[1].Order = game.Order{Kind: game.GoToPoint, Pos: game.Vec3{X: -0.3}}
	foe := o.Spawn(fixtureShip, away, 0)
	foe.Orbit, foe.Pos = -1, game.Vec3{X: -0.2, Z: 0.3}
	a := testApp(g)
	s := newFleetScreen()
	a.push(s)
	return a, s, sh, home, away
}

func TestFleetStatusCombat(t *testing.T) {
	a, _, sh, _, away := fleetFilterFix(t)
	if len(a.g.Hostiles(a.e, away)) == 0 {
		t.Fatalf("the enemy at %d is not seen as hostile", away)
	}
	want := []shipState{stateIdle, stateMoving, stateCombat}
	for k, s := range sh {
		if got := fleetState(a.g, a.e, s); got != want[k] {
			t.Errorf("%s: state %d, want %d", s.Name, got, want[k])
		}
	}
	if got := statusText(a.g, a.e, sh[2]); got != "combat" {
		t.Errorf("idle under fire reads %q, want combat", got)
	}
	if got := statusText(a.g, a.e, sh[0]); got != "idle" {
		t.Errorf("idle at peace reads %q", got)
	}
	if c := statusColour(stateIdle, textColour); c != yellow {
		t.Errorf("idle colour %v, want yellow", c)
	}
	if c := statusColour(stateCombat, textColour); c != combatColour {
		t.Errorf("combat colour %v", c)
	}
	if c := statusColour(stateMoving, textColour); c != textColour {
		t.Errorf("moving colour %v, want the row's", c)
	}
}

func TestFleetFilters(t *testing.T) {
	a, s, sh, home, away := fleetFilterFix(t)
	shown := func() []*game.Starship { return s.viewShips(a) }
	if got := shown(); len(got) != 3 {
		t.Fatalf("no filter: %v", names(got))
	}
	f := &a.fleetFilter
	f.status = statusIdle
	if got := shown(); !slices.Equal(got, []*game.Starship{sh[0]}) {
		t.Errorf("idle: %v", names(got))
	}
	f.status = statusCombat
	if got := shown(); !slices.Equal(got, []*game.Starship{sh[2]}) {
		t.Errorf("combat: %v", names(got))
	}
	f.status = statusMoving
	if got := shown(); !slices.Equal(got, []*game.Starship{sh[1]}) {
		t.Errorf("moving: %v", names(got))
	}
	*f = allShips()
	f.star = home + 1
	if got := shown(); !slices.Equal(got, sh[:2]) {
		t.Errorf("system home: %v", names(got))
	}
	f.name = "beeg ii" // case-insensitive substring, combined with the system
	if got := shown(); !slices.Equal(got, sh[1:2]) {
		t.Errorf("home + name: %v", names(got))
	}
	f.star = away + 1
	if got := shown(); len(got) != 0 {
		t.Errorf("away + beeg ii: %v", names(got))
	}
	*f = allShips()
	f.hull = int(sh[0].Design.Hull) + 1
	if got := shown(); len(got) != 3 {
		t.Errorf("hull %v: %v", sh[0].Design.Hull, names(got))
	}
	f.stepHull(1)
	if got := shown(); len(got) != 0 {
		t.Errorf("next hull: %v", names(got))
	}

	// The system cycle: All, then each star with an entry, by label, back to All.
	*f = allShips()
	stars := fleetStars(a.e)
	if len(stars) != 2 || !slices.Contains(stars, home) || !slices.Contains(stars, away) {
		t.Fatalf("fleetStars %v", stars)
	}
	for k := range stars {
		f.stepStar(a.e, 1)
		if f.star != stars[k]+1 {
			t.Fatalf("step %d: star %d", k, f.star-1)
		}
	}
	f.stepStar(a.e, 1)
	if f.star != 0 {
		t.Errorf("past the last star: %d, want all", f.star)
	}
	f.stepStar(a.e, -1)
	if f.star != stars[len(stars)-1]+1 {
		t.Errorf("back from all: %d", f.star)
	}
	f.stepStatus(-1)
	if f.status != statusSpecial {
		t.Errorf("status back from All: %d", f.status)
	}
}

func TestFleetFilterSelect(t *testing.T) {
	a, s, sh, home, _ := fleetFilterFix(t)
	// Select all ships, then filter idle: the hidden ones are dropped.
	s.selectShown(a)
	if len(s.selectedShips()) != 3 {
		t.Fatalf("select all: %v", names(s.selectedShips()))
	}
	a.fleetFilter.star = home + 1
	s.filtered(a)
	if got := s.selectedShips(); len(got) != 2 || slices.Contains(got, sh[2]) {
		t.Errorf("after the system filter: %v", names(got))
	}
	// Ctrl+A takes the rows shown only.
	a.fleetFilter = allShips()
	a.fleetFilter.status = statusCombat
	s.filtered(a)
	s.selectShown(a)
	if got := s.selectedShips(); !slices.Equal(got, sh[2:]) {
		t.Errorf("select all combat: %v", names(got))
	}
	// Shift+click ranges over the shown rows: filter the home pair out
	// of order and range-click across it.
	a.fleetFilter = allShips()
	a.fleetFilter.name = "beeg"
	s.filtered(a)
	if s.ship(a, 0) != 0 || s.ship(a, 1) != 1 || s.ship(a, 2) != -1 {
		t.Fatalf("rows: %d %d %d", s.ship(a, 0), s.ship(a, 1), s.ship(a, 2))
	}
	holding(t, nil)
	s.clickEntry(a, s.ship(a, 0))
	holding(t, []ebiten.Key{ebiten.KeyShiftLeft})
	s.clickEntry(a, s.ship(a, 1))
	holding(t, nil)
	if got := s.selectedShips(); len(got) != 2 || slices.Contains(got, sh[2]) {
		t.Errorf("range: %v", names(got))
	}
}

func TestFleetNameBox(t *testing.T) {
	a, s, _, _, _ := fleetFilterFix(t)
	s.pressFilter(a, filterName, 1)
	if !s.typing() {
		t.Fatal("the name box did not take the keys")
	}
	s.typeName(a, []rune("WEE"), false, false)
	if got := s.viewShips(a); len(got) != 1 || got[0].Name != "Wee Scout" {
		t.Errorf("WEE: %v", names(got))
	}
	s.typeName(a, nil, true, false)
	if a.fleetFilter.name != "WE" {
		t.Errorf("backspace: %q", a.fleetFilter.name)
	}
	if !s.cancel() || s.typing() {
		t.Error("Esc did not let the box go")
	}
	if s.cancel() {
		t.Error("a second Esc should go back, not be eaten")
	}
	if a.fleetFilter.name != "WE" {
		t.Errorf("letting go dropped the name: %q", a.fleetFilter.name)
	}
	s.pressFilter(a, filterClear, 1)
	if a.fleetFilter.active() {
		t.Errorf("clear left %+v", a.fleetFilter)
	}
}

// TestFleetFilterTargets: the filter lines sit in the two spare boxes,
// clear of the Designs button.
func TestFleetFilterTargets(t *testing.T) {
	cx := func(r rect) float64 { return float64(r.X0+r.X1) / 2 }
	cy := func(r rect) float64 { return float64(r.Y0+r.Y1) / 2 }
	b3, b4 := mapStack[3], mapStack[4]
	for k, want := range []int{filterStar, filterHull, filterStatus} {
		if got := filterAt(cx(b3), cy(filterLine(b3, k))); got != want {
			t.Errorf("box 3 line %d: %d, want %d", k, got, want)
		}
	}
	if got := filterAt(cx(b4), cy(filterLine(b4, 0))); got != filterName {
		t.Errorf("name line: %d", got)
	}
	if got := filterAt(float64(b4.X0+10), cy(filterLine(b4, 2))); got != filterAll {
		t.Errorf("select all: %d", got)
	}
	if got := filterAt(float64(b4.X1-10), cy(filterLine(b4, 2))); got != filterClear {
		t.Errorf("clear: %d", got)
	}
	if got := filterAt(cx(mapStack[2]), cy(mapStack[2])); got != filterNone {
		t.Errorf("Designs box: %d", got)
	}
	if fleetButton(cx(b3), cy(b3)) != noButton {
		t.Error("box 3 is also a button")
	}
}
