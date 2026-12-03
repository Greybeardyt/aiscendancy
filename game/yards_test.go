package game

import (
	"errors"
	"testing"
)

// yardEmpire is shipEmpire with n Shipyards (slots 0..n-1) and room for
// many crews.
func yardEmpire(t *testing.T, n int) (*Empire, *Colony, Design) {
	t.Helper()
	e, home := shipEmpire(t)
	for slot := 1; slot < n; slot++ {
		if err := home.Planet.BuildOrbital(slot, Shipyard); err != nil {
			t.Fatal(err)
		}
	}
	home.Pop = home.Busy() + 4*Ship.Info().UsePop + 2
	d, ok := ScoutShip(e.Research)
	if !ok {
		t.Fatal("no scout")
	}
	return e, home, d
}

// One Shipyard plays as the original: one project, the ship in it.
func TestYardsOneShipyardUnchanged(t *testing.T) {
	e, home, d := yardEmpire(t, 1)
	if home.YardSlots() != 0 || home.FreeYards() != 1 {
		t.Fatalf("yard slots %d, free %d", home.YardSlots(), home.FreeYards())
	}
	if err := e.BuildShip(home, d); err != nil {
		t.Fatal(err)
	}
	if err := e.BuildShip(home, d); !errors.Is(err, ErrProjectRunning) || len(home.Yards) != 0 {
		t.Errorf("a second ship on one yard: %v, yards %d", err, len(home.Yards))
	}
	if home.FreeYards() != 0 {
		t.Errorf("free yards %d", home.FreeYards())
	}
}

// Three Shipyards build three ships at once, each with the colony's whole
// industry, each in its own free orbit slot, each crew reserved; they
// launch together.
func TestYardsConcurrentBuilds(t *testing.T) {
	e, home, d := yardEmpire(t, 3)
	busy := home.Busy()
	for k := range 3 {
		if err := e.BuildShip(home, d); err != nil {
			t.Fatalf("ship %d: %v", k, err)
		}
	}
	if err := e.shipAt(home, 5); !errors.Is(err, ErrYardsBusy) { // BuildShip meets the cap of 3 first
		t.Errorf("a fourth ship on three yards: %v", err)
	}
	if got := len(home.ShipProjects()); got != 3 || len(home.Yards) != 2 || home.FreeYards() != 0 {
		t.Fatalf("%d ships building, %d yards", got, len(home.Yards))
	}
	if got, want := home.Busy(), busy+3*Ship.Info().UsePop; got != want {
		t.Errorf("busy %d, want %d", got, want)
	}
	slots := map[int]bool{}
	for _, pj := range home.ShipProjects() {
		if home.Planet.Orbit[pj.Slot] != NoItem || slots[pj.Slot] {
			t.Errorf("ship in slot %d: taken", pj.Slot)
		}
		slots[pj.Slot] = true
	}
	if n, _ := e.Fleet(); n != 3 {
		t.Errorf("fleet counts %d, want 3", n)
	}
	ind, _, _ := home.Output()
	ships := len(e.Ships)
	e.EndDay()
	for _, pj := range home.ShipProjects() {
		if pj.Progress != min(ind, pj.Cost()) {
			t.Errorf("a ship's progress %d after a day, want %d", pj.Progress, ind)
		}
	}
	days, _ := home.ShipDaysLeft(home.Yards[0])
	for range days {
		e.EndDay()
	}
	if len(e.Ships) != ships+3 || len(home.ShipProjects()) != 0 || home.Yards != nil {
		t.Fatalf("after %d days: %d ships (want %d), %d building", days+1, len(e.Ships), ships+3, len(home.ShipProjects()))
	}
	if home.Busy() != busy {
		t.Errorf("busy %d after the launch, want %d", home.Busy(), busy)
	}
}

// With a structure in the main project, N Shipyards leave N−1 yards.
func TestYardsBesideAStructure(t *testing.T) {
	e, home, d := yardEmpire(t, 2)
	at, ok := home.Planet.BestCell(Factory, Base)
	if !ok {
		t.Fatal("no square")
	}
	if err := home.Start(e.Research, Factory, at); err != nil {
		t.Fatal(err)
	}
	if home.FreeYards() != 1 {
		t.Errorf("free yards %d, want 1", home.FreeYards())
	}
	if err := e.BuildShip(home, d); err != nil || len(home.Yards) != 1 || home.Project.Item != Factory {
		t.Fatalf("a yard ship beside the factory: %v", err)
	}
	if err := e.BuildShip(home, d); !errors.Is(err, ErrYardsBusy) {
		t.Errorf("a second: %v", err)
	}
	// The factory and the ship both progress.
	ind, _, _ := home.Output()
	e.EndDay()
	if home.Yards[0].Progress != ind || home.Project.Progress != min(ind, home.Project.Cost()) {
		t.Errorf("progress yard %d, main %d, want %d", home.Yards[0].Progress, home.Project.Progress, ind)
	}
	// A yard's slot takes no orbital structure, started nor queued.
	slot := home.Yards[0].Slot
	if err := home.CanEnqueueOrbital(e.Research, Shipyard, slot); err == nil {
		t.Error("a Shipyard queued in a yard ship's slot")
	}
}

// The fleet cap counts every ship in progress, the yards' too.
func TestYardsFleetCap(t *testing.T) {
	e, home, d := yardEmpire(t, 3)
	_, capa := e.Fleet()
	for len(e.Ships) < capa-2 {
		e.Ships = append(e.Ships, &Starship{Name: "x", Orbit: -1, Lane: -1})
	}
	for range 2 {
		if err := e.BuildShip(home, d); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.BuildShip(home, d); !errors.Is(err, ErrShipCap) {
		t.Errorf("past the cap: %v", err)
	}
	if err := e.CanStartShip(home, 5); !errors.Is(err, ErrShipCap) {
		t.Errorf("CanStartShip past the cap: %v", err)
	}
	if home.FreeYards() != 1 {
		t.Errorf("free yards %d (the cap is not the yards')", home.FreeYards())
	}
}

// Names are unique across the yards; a Shipyard in use cannot be
// abandoned; a cancelled yard ship frees its crew.
func TestYardsNamesAbandonCancel(t *testing.T) {
	e, home, d := yardEmpire(t, 2)
	if err := e.BuildShipNamed(home, d, "Alpha"); err != nil {
		t.Fatal(err)
	}
	if err := e.BuildShipNamed(home, d, "Beta"); err != nil {
		t.Fatal(err)
	}
	if err := e.BuildShipNamed(home, d, "Beta"); err == nil {
		t.Error("a name taken by a yard ship")
	}
	if err := home.AbandonOrbital(1); err == nil {
		t.Error("abandoned a Shipyard both ships need")
	}
	busy := home.Busy()
	if !home.CancelYard(home.Yards[0]) || len(home.Yards) != 0 || home.Busy() != busy-Ship.Info().UsePop {
		t.Fatalf("cancel: %d yards, busy %d", len(home.Yards), home.Busy())
	}
	if err := home.AbandonOrbital(1); err != nil {
		t.Errorf("a spare Shipyard: %v", err)
	}
}

// A blockader stops every yard's progress, the work kept.
func TestYardsBlockaded(t *testing.T) {
	e, home, d := yardEmpire(t, 2)
	for range 2 {
		if err := e.BuildShip(home, d); err != nil {
			t.Fatal(err)
		}
	}
	home.blockaded = true // what Game.blockades marks with a Blockader there
	home.EndDay(e.Research, 0)
	for _, pj := range home.ShipProjects() {
		if pj.Progress != 0 {
			t.Errorf("progress %d under blockade", pj.Progress)
		}
	}
}

// Validate refuses a yard that is not a ship.
func TestYardsValidate(t *testing.T) {
	g := NewGame(1, []Species{Snovemdomas}, Average)
	col := g.Empires[0].Colonies[0]
	d := FixtureColonyShip
	col.Yards = []*Project{{Item: Ship, Slot: 3, Orbital: true, Design: &d}}
	if err := g.Validate(); err != nil {
		t.Fatalf("a yard ship: %v", err)
	}
	col.Yards[0].Item = Factory
	if err := g.Validate(); err == nil {
		t.Error("a Factory in a yard")
	}
}

// BuildShipsAll fills every free yard with the design, leaves busy yards
// alone, and names the first ship as given (the rest ShipNameFor).
func TestBuildShipsAll(t *testing.T) {
	e, home, d := yardEmpire(t, 3)
	n, err := e.BuildShipsAll(home, d, "Lead")
	if err != nil || n != 3 || home.FreeYards() != 0 {
		t.Fatalf("all free: n %d err %v free %d", n, err, home.FreeYards())
	}
	names := make([]string, 0, 3)
	for _, pj := range home.ShipProjects() {
		names = append(names, pj.ShipName)
	}
	if names[0] != "Lead" || names[1] == "Lead" || names[2] == "Lead" || names[1] == names[2] {
		t.Errorf("names %v", names)
	}

	e, home, d = yardEmpire(t, 3)
	if err := e.BuildShipNamed(home, d, "One"); err != nil {
		t.Fatal(err)
	}
	n, err = e.BuildShipsAll(home, d, "Two")
	if err != nil || n != 2 || home.Project == nil || home.Project.ShipName != "One" || home.FreeYards() != 0 {
		t.Fatalf("one busy: n %d err %v main %v free %d", n, err, home.Project, home.FreeYards())
	}

	e, home, d = yardEmpire(t, 3)
	if _, err := e.BuildShipsAll(home, d, ""); err != nil {
		t.Fatal(err)
	}
	n, err = e.BuildShipsAll(home, d, "More")
	if n != 0 || !errors.Is(err, ErrYardsBusy) {
		t.Errorf("none free: n %d err %v", n, err)
	}

	e, home, d = yardEmpire(t, 1)
	n, err = e.BuildShipsAll(home, d, "Solo")
	if err != nil || n != 1 || home.Project == nil || home.Project.ShipName != "Solo" {
		t.Fatalf("one yard: n %d err %v project %+v", n, err, home.Project)
	}

	e, home, d = yardEmpire(t, 3)
	// Two ships already flying: the fleet cap (3 on a one-system game)
	// lets only one more start, even though three yards are free.
	for range 2 {
		s := e.Spawn(d, home.Star, home.PlanetIdx)
		s.Orbit = -1
	}
	n, err = e.BuildShipsAll(home, d, "C")
	if err != nil || n != 1 || home.FreeYards() != 2 {
		t.Fatalf("up to the cap: n %d err %v free %d", n, err, home.FreeYards())
	}
}
