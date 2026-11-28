package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// groupScreen is a system with three of the player's ships in space,
// the ships tab shown.
func groupScreen(t *testing.T) (*game.Empire, *systemScreen, []*game.Starship, *app) {
	t.Helper()
	e, v, ships := shipScreen(t)
	ships = append(ships, e.Spawn(fixtureShip, v.star, 0))
	ships[0].Orbit, ships[0].Pos = -1, game.Vec3{X: 0.2, Z: -0.5}
	ships[1].Orbit, ships[1].Pos = -1, game.Vec3{X: -0.3, Z: -0.5}
	ships[2].Orbit, ships[2].Pos = -1, game.Vec3{X: 0.0, Z: 0.3}
	v.rebuild()
	v.listTab = shipsTab
	a := testApp(v.g)
	return e, v, ships, a
}

// clickShipRow is a list click on sh's ships-tab row.
func clickShipRow(t *testing.T, a *app, v *systemScreen, sh *game.Starship) {
	t.Helper()
	x, y, ok := rowPoint(v, shipsTab, bodyOf(v, sh))
	if !ok {
		t.Fatalf("no ships-tab row for %s", sh.Name)
	}
	v.listClick(a, x, y)
}

func TestListPlainClickSingle(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	clickShipRow(t, a, v, ships[0])
	if v.sel != ships[0] || len(v.group) != 0 || v.groupPick || v.box() != boxPanel || v.listsOn() {
		t.Fatalf("plain click: sel %v group %d pick %v box %d lists %v", v.sel, len(v.group), v.groupPick, v.box(), v.listsOn())
	}
	if !v.isSelected(ships[0]) || v.isSelected(ships[1]) {
		t.Fatal("plain click selected the wrong ships")
	}
}

func TestListCtrlClickToggle(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	if v.sel != ships[0] || len(v.group) != 0 || !v.groupPick || v.box() != boxLists || !v.listsOn() {
		t.Fatalf("first Ctrl+click: sel %v group %d pick %v box %d lists %v", v.sel, len(v.group), v.groupPick, v.box(), v.listsOn())
	}
	clickShipRow(t, a, v, ships[1])
	got := v.selectedShips()
	if !v.groupPick || v.box() != boxLists || !v.listsOn() || len(got) != 2 || !slices.Contains(got, ships[0]) || !slices.Contains(got, ships[1]) {
		t.Fatalf("second Ctrl+click: ships %v pick %v box %d", got, v.groupPick, v.box())
	}
	clickShipRow(t, a, v, ships[0])
	got = v.selectedShips()
	if len(got) != 1 || got[0] != ships[1] || !v.groupPick {
		t.Fatalf("Ctrl+click toggle off: %v pick %v", got, v.groupPick)
	}
	clickShipRow(t, a, v, ships[1])
	if v.sel != nil || len(v.group) != 0 || v.groupPick || !v.listsOn() {
		t.Fatalf("toggled the last off: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}
}

func TestListShiftClickRange(t *testing.T) {
	_, v, _, a := groupScreen(t)
	// Use the tab's own order so the range is whatever the list shows.
	listed := listShips(v)
	if len(listed) < 3 {
		t.Fatalf("want 3 listed ships, got %d", len(listed))
	}
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, listed[0])
	// Shift+click the third: Control must be up so this is a range, not a toggle.
	holding(t, []ebiten.Key{ebiten.KeyShiftLeft})
	clickShipRow(t, a, v, listed[2])
	got := v.selectedShips()
	if len(got) != 3 || !v.groupPick || v.box() != boxLists || v.groupAt != listed[0] {
		t.Fatalf("Shift+click range: ships %v pick %v anchor %v box %d", names(got), v.groupPick, nameOf(v.groupAt), v.box())
	}
	for _, sh := range listed[:3] {
		if !v.isSelected(sh) {
			t.Fatalf("%s not in the range", sh.Name)
		}
	}
	// A further Shift+click to the second shrinks the range; the anchor stays.
	clickShipRow(t, a, v, listed[1])
	got = v.selectedShips()
	if len(got) != 2 || !v.isSelected(listed[0]) || !v.isSelected(listed[1]) || v.isSelected(listed[2]) || v.groupAt != listed[0] {
		t.Fatalf("shifted to the second: %v anchor %v", names(got), nameOf(v.groupAt))
	}
}

func TestListShiftClickNoAnchor(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyShiftLeft})
	clickShipRow(t, a, v, ships[1])
	if v.sel != ships[1] || len(v.group) != 0 || !v.groupPick || v.groupAt != ships[1] || v.box() != boxLists {
		t.Fatalf("Shift+click with no anchor: sel %v group %d pick %v anchor %v box %d", v.sel, len(v.group), v.groupPick, nameOf(v.groupAt), v.box())
	}
}

func TestListPlainClearsGroup(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil) // no modifiers
	clickShipRow(t, a, v, ships[2])
	if v.sel != ships[2] || len(v.group) != 0 || v.groupPick || v.box() != boxPanel {
		t.Fatalf("plain click after a group: sel %v group %d pick %v box %d", v.sel, len(v.group), v.groupPick, v.box())
	}
}

func TestListGroupOrder(t *testing.T) {
	e, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil)

	var planet1 *body
	for i := range v.bodies {
		if v.bodies[i].kind == planetBody && v.bodies[i].idx == 1 {
			planet1 = &v.bodies[i]
		}
	}
	if planet1 == nil {
		t.Fatal("no planet 1")
	}
	want := game.Order{Kind: game.GoToPlanet, Planet: planet1.idx}
	if err0, err1 := ships[0].Check(e.Cluster, want), ships[1].Check(e.Cluster, want); err0 != nil || err1 != nil {
		t.Fatalf("Check: %v %v", err0, err1)
	}
	push, err := v.act(e, planet1)
	if push != nil || err != nil {
		t.Fatalf("group destination: %v %v", push, err)
	}
	if ships[0].Order != want || ships[1].Order != want {
		t.Fatalf("orders %+v %+v, want %+v", ships[0].Order, ships[1].Order, want)
	}
	if ships[2].Order.Kind != game.NoOrder {
		t.Fatalf("unselected ship was ordered: %+v", ships[2].Order)
	}
	if v.sel != nil || len(v.group) != 0 || v.groupPick {
		t.Fatalf("a destination should drop the group: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}
}

func TestListGroupCancel(t *testing.T) {
	e, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil)
	want := game.Order{Kind: game.GoToPlanet, Planet: 1}
	if err := e.Order(ships[0], want); err != nil {
		t.Fatal(err)
	}
	if err := e.Order(ships[1], want); err != nil {
		t.Fatal(err)
	}
	if err := v.order(e, game.Order{}); err != nil {
		t.Fatal(err)
	}
	if ships[0].Order.Kind != game.NoOrder || ships[1].Order.Kind != game.NoOrder {
		t.Fatalf("cancel left orders %+v %+v", ships[0].Order, ships[1].Order)
	}
	if v.sel == nil || !v.isSelected(ships[0]) || !v.isSelected(ships[1]) {
		t.Fatalf("cancel dropped the group: sel %v group %d", v.sel, len(v.group))
	}
}

func TestListOrbitCtrlSelect(t *testing.T) {
	e, v, ships := shipScreen(t)
	// ships start in orbit of planet 0; a plain click still opens the
	// planet, a Ctrl+click adds the ship and keeps it through rebuild.
	a := testApp(v.g)
	v.listTab = shipsTab
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	if v.sel != ships[0] || !v.groupPick || len(a.stack) != 0 {
		t.Fatalf("Ctrl+click in orbit opened something: sel %v pick %v stack %d", v.sel, v.groupPick, len(a.stack))
	}
	v.rebuild()
	if v.sel != ships[0] || !v.groupPick || !v.isSelected(ships[0]) {
		t.Fatalf("rebuild dropped the orbiting pick: sel %v pick %v", v.sel, v.groupPick)
	}
	// A destination from orbit is accepted (leave and go).
	want := game.Order{Kind: game.GoToPlanet, Planet: 1}
	if err := ships[0].Check(e.Cluster, want); err != nil {
		t.Fatalf("Check from orbit: %v", err)
	}
	if err := v.order(e, want); err != nil || ships[0].Order != want {
		t.Fatalf("order from orbit: %v %+v", err, ships[0].Order)
	}
}

func TestListShowTabGroup(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil)
	v.showTab(shipsTab)
	if !v.groupPick || !v.isSelected(ships[0]) || !v.isSelected(ships[1]) {
		t.Fatal("the ships tab again dropped the group")
	}
	v.showTab(planetsTab)
	if v.sel != nil || len(v.group) != 0 || v.groupPick || v.listTab != planetsTab {
		t.Fatalf("the planets tab left the group: sel %v group %d pick %v tab %d", v.sel, len(v.group), v.groupPick, v.listTab)
	}
}

func TestListRightClickClearsGroup(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil)
	v.rightClick()
	if v.sel != nil || len(v.group) != 0 || v.groupPick {
		t.Fatalf("right click left the group: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}
	// The anchor is kept so a later Shift+click can still range.
	if v.groupAt != ships[1] {
		t.Fatalf("anchor %v, want the last Ctrl-clicked ship %s", nameOf(v.groupAt), ships[1].Name)
	}
}

func TestListCancelClearsGroup(t *testing.T) {
	_, v, ships, a := groupScreen(t)
	holding(t, []ebiten.Key{ebiten.KeyControlLeft})
	clickShipRow(t, a, v, ships[0])
	clickShipRow(t, a, v, ships[1])
	holding(t, nil)
	if !v.cancel() || v.sel != nil || len(v.group) != 0 || v.groupPick {
		t.Fatalf("Esc left the group: sel %v group %d pick %v", v.sel, len(v.group), v.groupPick)
	}
}

func names(ships []*game.Starship) []string {
	out := make([]string, len(ships))
	for i, sh := range ships {
		out[i] = nameOf(sh)
	}
	return out
}

func nameOf(sh *game.Starship) string {
	if sh == nil {
		return "<nil>"
	}
	return sh.Name
}
