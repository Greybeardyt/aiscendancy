package bot

import (
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// cloakedFoe gives empire 1's home an Orbital Shield and an Orbital
// Cloaker (hiding its orbit from empire 0) and puts a warship of b's
// beside the planet, no ship of 1's anywhere: the cloaked planet alone.
func cloakedFoe(t *testing.T, g *game.Game, b *Bot) (me *game.Starship, star, pl int, p *game.Planet) {
	t.Helper()
	foe := g.Empires[1]
	foe.Ships = nil
	b.E.Ships = nil
	c := foe.Colonies[0]
	star, pl, p = c.Star, c.PlanetIdx, c.Planet
	if err := p.BuildOrbital(0, game.OrbitalShield); err != nil {
		t.Fatal(err)
	}
	if err := p.BuildOrbital(3, game.OrbitalCloaker); err != nil {
		t.Fatal(err)
	}
	b.E.Visit(star)
	me = put(b.E, warship, star, game.Vec3{X: p.Pos.X + 0.05, Y: p.Pos.Y, Z: p.Pos.Z})
	if b.E.SeesOrbit(p) {
		t.Fatal("fixture: the foreign cloaked orbit is seen")
	}
	return me, star, pl, p
}

// James's report: ships at war, no enemy ship around, auto-attack never
// fired at a cloaked enemy planet. The star is now a fight for the
// player (Engaged), AutoFire arms at the planet, and the round strikes
// the cloaker first (the cascade), not the shield.
func TestAutoFireCloakedPlanet(t *testing.T) {
	g, b, _ := roundFixture(t, noFlight())
	me, star, pl, p := cloakedFoe(t, g, b)
	if !g.Engaged(b.E, star) {
		t.Fatal("not engaged at a cloaked enemy planet with an armed ship there")
	}
	n := AutoFire(g, b.E, star)
	if n == 0 || len(me.Armed) != n {
		t.Fatalf("armed %d (%d on the ship) at the cloaked planet", n, len(me.Armed))
	}
	for _, sh := range me.Armed {
		if !sh.AtPlanet || sh.Planet != pl {
			t.Fatalf("shot %+v, want the cloaked planet %d", sh, pl)
		}
	}
	_, _, log := g.Round(star, make([]bool, len(g.Empires)))
	if len(log.Shots) == 0 {
		t.Fatal("no shot played")
	}
	if f := log.Shots[0]; !f.AtPlanet || f.HitItem != game.OrbitalCloaker || f.HitSlot != 3 {
		t.Errorf("first shot %+v, want the cloaker in slot 3", f)
	}
	if p.OrbitDamage[0] != 0 {
		t.Errorf("the shield hit before the cloaker: damage %v", p.OrbitDamage)
	}
}

// Never a friendly or neutral planet: the same cloaked colony with the
// empires not at war is no fight and draws no shot.
func TestAutoFireCloakedNotAtWar(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas, game.Orfa}, game.Average)
	b := NewAll(g, Config{NoResearch: true, Genome: noFlight()})[0]
	if g.Hostile(b.E, g.Empires[1]) {
		t.Fatal("fixture: at war")
	}
	me, star, _, _ := cloakedFoe(t, g, b)
	if g.Engaged(b.E, star) {
		t.Error("engaged at a cloaked planet not at war")
	}
	if n := AutoFire(g, b.E, star); n != 0 || len(me.Armed) != 0 {
		t.Errorf("armed %d at a planet not at war", n)
	}
	// Its own home, cloaked: never a target either.
	own := b.E.Colonies[0]
	if err := own.Planet.BuildOrbital(3, game.OrbitalCloaker); err != nil {
		t.Fatal(err)
	}
	me2 := put(b.E, warship, own.Star, game.Vec3{X: own.Planet.Pos.X + 0.05, Y: own.Planet.Pos.Y, Z: own.Planet.Pos.Z})
	if n := AutoFire(g, b.E, own.Star); n != 0 || len(me2.Armed) != 0 {
		t.Errorf("armed %d at its own cloaked planet", n)
	}
}
