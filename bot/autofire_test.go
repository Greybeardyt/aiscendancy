package bot

import (
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// AutoFire arms a gun per generator at a hostile in range (one kept for
// a ship's move), never moving the ship or touching its order; nothing
// out of range or in orbit.
func TestAutoFireArmsInRange(t *testing.T) {
	g, b, home := roundFixture(t, noFlight())
	put(g.Empires[1], unarmedScout, home, game.Vec3{X: -0.05})
	me := put(b.E, warship, home, game.Vec3{X: 0.05})
	order := game.Order{Kind: game.GoToPoint, Pos: game.Vec3{X: 1}}
	me.Order = order
	at := me.Pos
	if n := AutoFire(g, b.E, home); n != warship.Generators()-1 || len(me.Armed) != n {
		t.Fatalf("moving: armed %d (%d on the ship), want %d (a generator kept for the move)", n, len(me.Armed), warship.Generators()-1)
	}
	if me.Order != order || me.Pos != at {
		t.Errorf("auto-fire moved the ship: order %+v pos %+v", me.Order, me.Pos)
	}
	b.E.Disarm(me)
	me.Order = game.Order{}
	if n := AutoFire(g, b.E, home); n != warship.Generators() {
		t.Errorf("holding: armed %d, want %d", n, warship.Generators())
	}
	if n := AutoFire(g, b.E, home); n != 0 {
		t.Errorf("a second call armed %d more, want 0 (generators full)", n)
	}

	g, b, home = roundFixture(t, noFlight())
	put(g.Empires[1], unarmedScout, home, game.Vec3{X: -1.9})
	me = put(b.E, warship, home, game.Vec3{X: 1.9})
	if n := AutoFire(g, b.E, home); n != 0 || len(me.Armed) != 0 {
		t.Errorf("out of range: armed %d", n)
	}

	g, b, home = roundFixture(t, noFlight())
	put(g.Empires[1], unarmedScout, home, game.Vec3{X: -0.05})
	me = put(b.E, warship, home, game.Vec3{X: 0.05})
	me.Orbit = 0
	if n := AutoFire(g, b.E, home); n != 0 {
		t.Errorf("in orbit: armed %d", n)
	}
}

// The weakened hostile takes the first shot; once the shots armed cover
// its hull left the rest go to the other: no overkill.
func TestAutoFireSpreads(t *testing.T) {
	g, b, home := roundFixture(t, noFlight())
	worn := put(g.Empires[1], unarmedScout, home, game.Vec3{X: -0.05})
	fresh := put(g.Empires[1], unarmedScout, home, game.Vec3{X: -0.06})
	worn.Dealt = make([]int, 1)
	worn.Dealt[0] = worn.MaxHull() - 1 // 1 hull point left, as empire 0 sees it
	a := put(b.E, warship, home, game.Vec3{X: 0.05})
	c := put(b.E, warship, home, game.Vec3{X: 0.06})
	if n := AutoFire(g, b.E, home); n != 2*warship.Generators() {
		t.Fatalf("armed %d, want %d", n, 2*warship.Generators())
	}
	at := map[*game.Starship]int{}
	for _, s := range []*game.Starship{a, c} {
		for _, sh := range s.Armed {
			switch {
			case sh.Target.Of(worn):
				at[worn]++
			case sh.Target.Of(fresh):
				at[fresh]++
			}
		}
	}
	if at[worn] != 1 || at[fresh] != 2*warship.Generators()-1 {
		t.Errorf("shots: worn %d, fresh %d; want 1 and the rest", at[worn], at[fresh])
	}
}
