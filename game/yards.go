package game

import (
	"errors"
	"fmt"
	"slices"
)

// Concurrent shipyards (a greybord-local rule, not the original's): a
// colony's main Project builds anything, a Ship included, as before; each
// Shipyard past the first adds a yard slot (Colony.Yards) that builds
// ships only, so a colony with N Shipyards builds up to N ships at once
// (N−1 while its main project builds something else). One Shipyard plays
// exactly as the original did.
//
// Industry: every running ship gets the colony's full daily industry
// (Output), the main project too: more yards, more throughput, paid for
// by the 240 industry, the orbit slot and the workers each yard and each
// ship's crew take. A yard ship's progress is its own; the blockade stops
// every yard as it stops the main project in orbit, an ongoing project
// (its industry switched off) stalls them all. Each yard ship counts in
// the fleet cap (fleet), reserves its crew (Busy), takes a free orbit slot
// while it rises, and launches as the main project's ship does. A yard
// ship in progress keeps running if a Shipyard is destroyed, as the main
// project does; Abandon refuses the Shipyards the ships in progress need.

// ErrYardsBusy refuses a ship when the main project runs something and
// every extra yard slot builds already.
var ErrYardsBusy = errors.New("every shipyard is busy")

// Shipyards is the Shipyards in the planet's orbit.
func (c *Colony) Shipyards() int { return c.orbitCount(Shipyard) }

// YardSlots is the extra yard slots: one per Shipyard past the first.
func (c *Colony) YardSlots() int { return max(0, c.Shipyards()-1) }

// ShipProjects are the ships in progress: the main Project's when it is
// a Ship, then the Yards'.
func (c *Colony) ShipProjects() []*Project {
	var out []*Project
	if c.Project != nil && c.Project.Item == Ship {
		out = append(out, c.Project)
	}
	return append(out, c.Yards...)
}

// FreeYards is the ships c could start now as the yards go, workers and
// research aside: the main slot when not Running (a Shipyard there), plus
// the free extra yard slots.
func (c *Colony) FreeYards() int {
	if c.Shipyards() == 0 {
		return 0
	}
	n := c.YardSlots() - len(c.Yards)
	if !c.Running() {
		n++
	}
	return max(0, n)
}

// yardSlot reports orbit slot held by a yard ship rising there.
func (c *Colony) yardSlot(slot int) bool {
	return slices.ContainsFunc(c.Yards, func(pj *Project) bool { return pj.Slot == slot })
}

// canStartYard reports why a Ship cannot start in an extra yard slot at
// orbit slot, nil when it can (the main project Running: else the main
// slot takes it, CanStartOrbital).
func (c *Colony) canStartYard(r *Research, slot int) error {
	if c.YardSlots() == 0 {
		return fmt.Errorf("%w: %s", ErrProjectRunning, c.Project.what())
	}
	if len(c.Yards) >= c.YardSlots() {
		return fmt.Errorf("%w (%d of %d building)", ErrYardsBusy, len(c.ShipProjects()), c.Shipyards())
	}
	if err := allowed(r, Ship); err != nil {
		return err
	}
	if need := Ship.Info().UsePop; c.Free() < need {
		return fmt.Errorf("%w for %s (free %d, needs %d)", ErrNoFreePop, Ship, c.Free(), need)
	}
	if err := orbitErr(c.Planet, Ship, slot); err != nil {
		return err
	}
	if c.yardSlot(slot) || c.Project != nil && c.Project.Orbital && c.Project.Slot == slot {
		return fmt.Errorf("orbit slot %d is in use", slot)
	}
	return nil
}

// CancelYard drops the yard ship pj, its industry lost, its crew freed;
// recorded. False when pj is not one of the Yards.
func (c *Colony) CancelYard(pj *Project) bool {
	k := slices.Index(c.Yards, pj)
	if k < 0 {
		return false
	}
	c.Yards = slices.Delete(c.Yards, k, k+1)
	if c.journal != nil {
		en := c.entry("cancel")
		en.Item, en.Slot = pj.Item.String(), pj.Slot
		c.journal.Record(en)
	}
	return true
}

// ShipDaysLeft is the days the ship in progress pj still takes at today's
// industry; false when making no industry or blockaded.
func (c *Colony) ShipDaysLeft(pj *Project) (int, bool) {
	ind, _, _ := c.Output()
	if pj == nil || ind <= 0 || c.ShipBlockaded() {
		return 0, false
	}
	left := max(0, pj.Cost()-pj.Progress)
	return (left + ind - 1) / ind, true
}

// ShipBlockaded reports a Blockader over c's orbit: its ships in progress
// make no progress today.
func (c *Colony) ShipBlockaded() bool { return c.Blockader() >= 0 }

// yardsDay runs the Yards' day on industry ind: each gets it whole
// (blockaded: lost), a completed one leaves the Yards for launched and
// reports Built. True when one completed (its crew is still in Pop).
func (c *Colony) yardsDay(ind int, blockaded bool) (ev []Event, launching bool) {
	if blockaded || c.ongoing() != NoItem {
		return nil, false
	}
	kept := c.Yards[:0]
	for _, pj := range c.Yards {
		pj.Progress += ind
		if cost := pj.Cost(); pj.Progress >= cost {
			pj.Progress = cost
			c.launched = append(c.launched, pj)
			launching = true
			ev = append(ev, Event{Kind: Built, Item: Ship, Tech: NoTech, Star: c.Star, Planet: c.PlanetIdx, Other: -1,
				Text: fmt.Sprintf("%s built on %s", Ship, c.Planet.Name)})
			continue
		}
		kept = append(kept, pj)
	}
	clear(c.Yards[len(kept):])
	c.Yards = kept
	if len(c.Yards) == 0 {
		c.Yards = nil
	}
	return ev, launching
}

// BuildShipsAll starts d at every free yard on c: the main slot if it is
// idle, plus every idle extra yard. Busy yards are left alone. The first
// ship takes name ("": ShipNameFor of the design), the rest ShipNameFor.
// n is how many started; when n is 0, err is why none could (no free
// yard, the fleet cap, the design, workers).
func (e *Empire) BuildShipsAll(c *Colony, d Design, name string) (n int, err error) {
	if c.FreeYards() == 0 {
		if c.Shipyards() == 0 {
			return 0, fmt.Errorf("%s: no shipyard", c.Planet.Name)
		}
		return 0, ErrYardsBusy
	}
	if name == "" {
		name = e.ShipNameFor(d.Name)
	}
	for c.FreeYards() > 0 {
		if err = e.BuildShipNamed(c, d, name); err != nil {
			break
		}
		n++
		name = e.ShipNameFor(d.Name)
	}
	if n > 0 {
		return n, nil
	}
	return 0, err
}
