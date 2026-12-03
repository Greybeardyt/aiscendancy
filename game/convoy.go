package game

// Convoys (greybord): a group sent to one system together (Navigate with
// several ships selected) flies as one. Every ship in it keeps its own
// GoToSystem order and Convoy id, and counts the stars it reached on the
// way (ConvoyLeg). At each star a ship of the convoy does not leave
// while a mate still in it (same Convoy, same GoToSystem destination,
// hull left) has reached fewer stars: the ones ahead wait for the ones
// behind, never the other way (no deadlock). All of them take the next
// lane of the slowest mate's route (least LaneStrength). So they keep
// the same path and regroup at every stop: the convoy goes at the pace
// of its slowest ship. A new
// order (Empire.Order) takes a ship out of its convoy; a destroyed one
// drops out by itself.

// AtDestination reports s out of the lanes at dest already (Route's
// "already there"): Navigate leaves it put, it does not block the others.
func AtDestination(s *Starship, dest int) bool {
	return s != nil && s.Lane < 0 && s.Star == dest
}

// Convoy orders every ship in ships GoToSystem dest (Empire.Order, each
// one's refusal kept, the first returned with the count accepted). A
// ship already at dest is skipped, not an error (already counts them).
// Ships that cannot route (no drive, no known way, …) are skipped too.
// The accepted ships standing out of the lanes at the star of the first
// of them, two or more, form a new convoy; any others go on their own.
func (e *Empire) Convoy(ships []*Starship, dest int) (ok, already int, first error) {
	var took []*Starship
	for _, s := range ships {
		if AtDestination(s, dest) {
			already++
			continue
		}
		if err := e.Order(s, Order{Kind: GoToSystem, Star: dest}); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		took = append(took, s)
	}
	var here []*Starship
	for _, s := range took {
		if s.Lane < 0 && s.Star == took[0].Star {
			here = append(here, s)
		}
	}
	if len(here) >= 2 {
		id := 1
		for _, s := range e.Ships {
			id = max(id, s.Convoy+1)
		}
		for _, s := range here {
			s.Convoy, s.ConvoyLeg = id, 0
		}
	}
	return len(took), already, first
}

// ConvoyOf is the ships still in s's convoy, s included; nil when it is
// in none.
func (e *Empire) ConvoyOf(s *Starship) []*Starship {
	if s.Convoy == 0 || s.Order.Kind != GoToSystem {
		return nil
	}
	var out []*Starship
	for _, m := range e.Ships {
		if m.Convoy == s.Convoy && m.Hull > 0 && m.Order.Kind == GoToSystem && m.Order.Star == s.Order.Star {
			out = append(out, m)
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// convoyAt is s's convoy (ConvoyOf) and whether s waits: out of a lane,
// a mate has reached fewer stars on the way (it is behind).
func (e *Empire) convoyAt(s *Starship) (mates []*Starship, wait bool) {
	mates = e.ConvoyOf(s)
	if s.Lane >= 0 {
		return mates, false
	}
	for _, m := range mates {
		if m.ConvoyLeg < s.ConvoyLeg {
			return mates, true
		}
	}
	return mates, false
}

// convoyPace is the ship whose route s flies: of the mates at s's star
// or in a lane from it (a ship in a lane keeps the Star it left), the
// one of least LaneStrength, the first in Ships on a tie; s itself
// without mates.
func convoyPace(s *Starship, mates []*Starship) *Starship {
	p := s
	for _, m := range mates {
		if m.Star == s.Star && m.Design.LaneStrength() < p.Design.LaneStrength() {
			p = m
		}
	}
	return p
}
