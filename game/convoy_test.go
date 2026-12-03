package game

import (
	"slices"
	"testing"
)

// fastLaneShip is laneShip with a Star Lane Hyperdrive: far quicker lanes.
var fastLaneShip = Design{Name: "Fast", Hull: Small,
	Parts: []Gizmo{ProtonShaver, TonklinMotor, StarLaneHyperdrive, Colonizer, Colonizer}}

// convoyLine is S0-S1-S2-S3 in a row, the empire's slow "R" and a fast
// ship "F" beside it at S0.
func convoyLine(t *testing.T) (e *Empire, slow, fast *Starship) {
	t.Helper()
	c := routeCluster([]Vec3{{}, {X: 0.2}, {X: 0.4}, {X: 0.6}},
		[]StarLane{{A: 0, B: 1}, {A: 1, B: 2}, {A: 2, B: 3}})
	e, slow = routeEmpire(c)
	fast = &Starship{Name: "F", Design: fastLaneShip, Orbit: -1, Lane: -1, Species: e.Species, Shields: true, Weapon: -1}
	fast.Hull = fast.MaxHull()
	fast.Refill()
	e.Ships = append(e.Ships, fast)
	if !(fast.Design.LaneStrength() > slow.Design.LaneStrength()) {
		t.Fatal("fixture: the fast ship is not faster")
	}
	return e, slow, fast
}

// passedStars appends s's star to *at whenever it stands out of a lane
// at a new one.
func passedStars(s *Starship, at *[]int) {
	if n := len(*at); s.Lane < 0 && (n == 0 || (*at)[n-1] != s.Star) {
		*at = append(*at, s.Star)
	}
}

// Alone, the fast ship gets to S3 well before the slow one; in a
// convoy it never gets more than one stop ahead, both pass the same
// stars and both arrive, their orders done.
func TestConvoyRegroups(t *testing.T) {
	e, slow, fast := convoyLine(t)
	for _, s := range []*Starship{slow, fast} {
		if err := e.Order(s, Order{Kind: GoToSystem, Star: 3}); err != nil {
			t.Fatal(err)
		}
	}
	runTo(t, e, 400, func() bool { return fast.Star == 3 && fast.Lane < 0 })
	if slow.Star == 3 || slow.Star == 2 && slow.Lane >= 0 {
		t.Fatalf("fixture: alone, the slow ship kept up (at S%d lane %d)", slow.Star, slow.Lane)
	}

	e, slow, fast = convoyLine(t)
	if n, _, err := e.Convoy([]*Starship{slow, fast}, 3); n != 2 || err != nil {
		t.Fatalf("Convoy: %d, %v", n, err)
	}
	if slow.Convoy == 0 || slow.Convoy != fast.Convoy || len(e.ConvoyOf(fast)) != 2 {
		t.Fatalf("convoy ids %d %d", slow.Convoy, fast.Convoy)
	}
	var ps, pf []int
	runTo(t, e, 800, func() bool {
		passedStars(slow, &ps)
		passedStars(fast, &pf)
		if d := fast.ConvoyLeg - slow.ConvoyLeg; d > 1 || d < -1 {
			t.Fatalf("split: fast %d stops, slow %d", fast.ConvoyLeg, slow.ConvoyLeg)
		}
		return slow.Star == 3 && slow.Lane < 0 && fast.Star == 3 && fast.Lane < 0
	})
	want := []int{0, 1, 2, 3}
	if !slices.Equal(ps, want) || !slices.Equal(pf, want) {
		t.Errorf("passed: slow %v fast %v, want %v", ps, pf, want)
	}
	if slow.Order.Kind != NoOrder || fast.Order.Kind != NoOrder {
		t.Errorf("orders kept: %+v %+v", slow.Order, fast.Order)
	}
}

// A new order takes a ship out of its convoy: the other goes on alone
// at its own pace, never waiting for it.
func TestConvoyLeave(t *testing.T) {
	e, slow, fast := convoyLine(t)
	e.Convoy([]*Starship{slow, fast}, 3)
	if err := e.Order(slow, Order{}); err != nil {
		t.Fatal(err)
	}
	if slow.Convoy != 0 || e.ConvoyOf(fast) != nil {
		t.Fatalf("still in a convoy: slow %d, fast's %v", slow.Convoy, e.ConvoyOf(fast))
	}
	runTo(t, e, 400, func() bool { return fast.Star == 3 && fast.Lane < 0 })
	if slow.Star != 0 {
		t.Errorf("the slow ship moved without an order: S%d", slow.Star)
	}
}

// Ships at different stars are ordered but form no convoy; one ship
// alone forms none either.
func TestConvoyOnlyTogether(t *testing.T) {
	e, slow, fast := convoyLine(t)
	fast.Star = 1
	if n, _, _ := e.Convoy([]*Starship{slow, fast}, 3); n != 2 || slow.Convoy != 0 || fast.Convoy != 0 {
		t.Errorf("apart: %d ordered, convoys %d %d", n, slow.Convoy, fast.Convoy)
	}
	e, slow, _ = convoyLine(t)
	if n, _, _ := e.Convoy([]*Starship{slow}, 3); n != 1 || slow.Convoy != 0 {
		t.Errorf("alone: %d ordered, convoy %d", n, slow.Convoy)
	}
}

// A ship already at the destination stays put and is not an error: the
// others still get the order. A ship that cannot route (no lane drive)
// is skipped too, and still does not block the rest.
func TestConvoyAlreadyThere(t *testing.T) {
	e, slow, fast := convoyLine(t)
	fast.Star = 3
	n, already, err := e.Convoy([]*Starship{slow, fast}, 3)
	if n != 1 || already != 1 || err != nil {
		t.Fatalf("already there: ok %d already %d err %v, want 1, 1, nil", n, already, err)
	}
	if slow.Order != (Order{Kind: GoToSystem, Star: 3}) {
		t.Errorf("slow order %+v", slow.Order)
	}
	if fast.Order.Kind != NoOrder || fast.Star != 3 || fast.Lane >= 0 {
		t.Errorf("the ship already there moved: order %+v star %d lane %d", fast.Order, fast.Star, fast.Lane)
	}

	e, slow, fast = convoyLine(t)
	fast.Design = Design{Name: "NoDrive", Hull: Small, Parts: []Gizmo{ProtonShaver, TonklinMotor}}
	n, already, err = e.Convoy([]*Starship{slow, fast}, 3)
	if n != 1 || already != 0 || err == nil || slow.Order != (Order{Kind: GoToSystem, Star: 3}) {
		t.Fatalf("no drive: ok %d already %d err %v order %+v", n, already, err, slow.Order)
	}
	if fast.Order.Kind != NoOrder {
		t.Errorf("no-drive ship ordered: %+v", fast.Order)
	}
}
