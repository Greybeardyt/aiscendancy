package main

import (
	"slices"
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// COL and INV tags appear on ships (and builds) that carry a Colonizer
// or an Invasion Module; the fleet Status filter "Colony / Invade"
// shows only those rows.
func TestModuleTagsAndFilter(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas, game.Orfa}, game.Average)
	e := g.Empires[0]
	home := e.Colonies[0].Star
	col := e.Spawn(game.FixtureColonyShip, home, 0)
	inv := e.Spawn(invadeFixture(2), home, 0)
	gun := e.Spawn(game.FixtureGunboat, home, 0)
	col.Orbit, col.Pos = -1, game.Vec3{X: 0.2, Z: -0.4}
	inv.Orbit, inv.Pos = -1, game.Vec3{X: -0.2, Z: 0.3}
	gun.Orbit, gun.Pos = -1, game.Vec3{X: 0.1, Z: 0.2}

	got := moduleTags(col.Design)
	if len(got) != 1 || got[0].text != "COL" || got[0].col != colTagColour {
		t.Errorf("colony tags %#v", got)
	}
	got = moduleTags(inv.Design)
	if len(got) != 1 || got[0].text != "INV" || got[0].col != invTagColour {
		t.Errorf("invade tags %#v", got)
	}
	if moduleTags(gun.Design) != nil {
		t.Errorf("gunboat tags %v", moduleTags(gun.Design))
	}
	if !hasColonyOrInvade(col.Design) || !hasColonyOrInvade(inv.Design) || hasColonyOrInvade(gun.Design) {
		t.Error("hasColonyOrInvade mismatch")
	}

	a := testApp(g)
	s := newFleetScreen()
	a.push(s)
	a.fleetFilter.status = statusSpecial
	shown := s.viewShips(a)
	if !slices.Equal(shown, []*game.Starship{col, inv}) {
		t.Errorf("Colony / Invade filter: %v, want the colony and invader", names(shown))
	}
	a.fleetFilter = allShips()
	if n := len(s.viewShips(a)); n != 3 {
		t.Errorf("all: %d ships", n)
	}

	// The status cycle includes Colony / Invade, and stepping back from
	// All lands on it (it is last).
	f := allShips()
	f.stepStatus(-1)
	if f.status != statusSpecial || statusNames[f.status] != "Colony / Invade" {
		t.Errorf("status back from All: %d %q", f.status, statusNames[f.status])
	}
}

func invadeFixture(n int) game.Design {
	parts := []game.Gizmo{game.ProtonShaver, game.TonklinMotor}
	for range n {
		parts = append(parts, game.InvasionModule)
	}
	return game.Design{Name: "Invader", Hull: game.Small, Parts: parts}
}
