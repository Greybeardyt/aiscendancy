package bot

import "github.com/rewk/aiscendancy/game"

// AutoFire is the window player's auto-attack (greybord): it arms, for
// this round, every weapon of e's ships at star that may fire, never
// moving a ship. Ships in a lane or in orbit (Arm refuses), being
// refitted or scrambled are skipped; a shot armed already is kept and
// the guns left fill the free generators. Weapons go higher Level first
// (weaponOrder). Each picks, among the hostiles e sees (Game.Hostiles:
// the cloakers do blind the player) in space within that weapon's
// range, the one with the least hull left after the shots armed at it
// so far (its estimate as sightingSide's, less each armed shot's Level),
// ties the nearest: the fleet finishes the weakened ship and spreads
// the surplus instead of overkilling it. When every target in range is
// already covered, the one with the most hull left takes the shot.
// With no ship in range, the weapon fires at the nearest hostile planet
// it reaches (ArmAtPlanet checks range). A ship with an order that
// moves it keeps a generator and MoveCost for the move, as roundFight
// does: auto-attack never strands a ship the player sent somewhere. It
// returns the shots armed.
func AutoFire(g *game.Game, e *game.Empire, star int) int {
	if g == nil || e == nil || !e.Alive() || star < 0 || star >= len(g.Cluster.Stars) {
		return 0
	}
	cg := NeutralCombat()
	var hs []game.Sighting
	var left []float64
	for _, h := range g.Hostiles(e, star) {
		if inSpace(h) {
			hs = append(hs, h)
			left = append(left, sightingSide(g, cg, h).hp)
		}
	}
	var pls []int
	for pl := range g.Cluster.Stars[star].System.Planets {
		if g.CanHitPlanet(e, star, pl) == nil {
			pls = append(pls, pl)
		}
	}
	if len(hs) == 0 && len(pls) == 0 {
		return 0
	}
	planets := g.Cluster.Stars[star].System.Planets
	n := 0
	for _, s := range e.Ships {
		if s.Star != star || s.Lane >= 0 || s.Orbit >= 0 || s.Scrambled || e.Refitting(s) != nil {
			continue
		}
		free, keep := s.Design.Generators(), 0
		if s.Order.Kind != game.NoOrder && s.Design.Reach() > 0 {
			free, keep = free-1, s.Design.MoveCost()
		}
		spent := 0
		for _, a := range s.Armed {
			spent += game.Gizmos[s.Design.Parts[a.Part]].Power
		}
		for _, p := range weaponOrder(s) {
			if len(s.Armed) >= free {
				break
			}
			w := &game.Gizmos[s.Design.Parts[p]]
			if s.ArmedPart(p) || !canShoot(s, p) || s.Power-spent-w.Power < keep {
				continue
			}
			rng := s.WeaponRange(w) + 1e-9
			t := -1
			for i, h := range hs {
				d := dist(s.Pos, h.Pos)
				if d > rng {
					continue
				}
				if t < 0 {
					t = i
					continue
				}
				td := dist(s.Pos, hs[t].Pos)
				switch li, lt := left[i], left[t]; {
				case lt <= 0 && li > lt, // the current pick is covered: more hull left wins
					li > 0 && lt > 0 && li < lt,
					li == lt && d < td:
					t = i
				}
			}
			if t >= 0 {
				if e.Arm(s, p, hs[t]) == nil {
					left[t] -= float64(w.Level)
					spent += w.Power
					n++
				}
				continue
			}
			pl, pd := -1, 0.0
			for _, k := range pls {
				if s.PlanetInRange(g.Cluster, p, k) != nil {
					continue
				}
				if d := dist(s.Pos, planets[k].Pos); pl < 0 || d < pd {
					pl, pd = k, d
				}
			}
			if pl >= 0 && e.ArmAtPlanet(s, p, pl) == nil {
				spent += w.Power
				n++
			}
		}
	}
	return n
}
