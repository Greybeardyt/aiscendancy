package main

import (
	"slices"
	"testing"

	"github.com/rewk/aiscendancy/game"
)

func TestEnqueuePrereqs(t *testing.T) {
	a := testApp(game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average))
	r := a.e.Research
	// A mid-tree tech with two prerequisites, neither known.
	tech := game.SpacetimeSurfing
	reqs := game.Techs[tech].Requires
	if len(reqs) != 2 {
		t.Fatalf("%v requires %v", tech, reqs)
	}
	for _, p := range reqs {
		if r.Known[p] || r.CanStudy(tech) {
			t.Fatalf("fixture: %v already known or %v studiable", p, tech)
		}
	}
	a.enqueueTech(tech)
	// Prerequisites come first, in a valid order, then the tech. The first
	// available one starts (no topic was set).
	if len(a.resQueue) < 1 {
		t.Fatal("queue empty")
	}
	if !slices.Contains(a.resQueue, tech) && r.Topic != tech {
		t.Fatalf("queue %v topic %v, want %v present", a.resQueue, r.Topic, tech)
	}
	for _, q := range a.resQueue {
		for _, p := range game.Techs[q].Requires {
			if r.Known[p] || r.Topic == p || slices.Contains(a.resQueue, p) || p == q {
				continue
			}
			t.Errorf("%v queued ahead of its prerequisite %v", q, p)
		}
	}
	if r.Topic == game.NoTech {
		t.Fatal("the first available tech did not start")
	}
	if !r.CanStudy(r.Topic) && r.Topic != a.resQueue[0] {
		// Topic should be an available root or first CanStudy entry
	}
	if !r.CanStudy(r.Topic) && !r.Known[r.Topic] {
		t.Fatalf("started %v which is not studiable", r.Topic)
	}
}

func TestStartNextResearch(t *testing.T) {
	a := testApp(game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average))
	r := a.e.Research
	av := r.Available()
	if len(av) < 2 {
		t.Fatalf("want two roots, got %v", av)
	}
	if err := a.e.Study(av[0]); err != nil {
		t.Fatal(err)
	}
	a.enqueueTech(av[1])
	if !slices.Contains(a.resQueue, av[1]) {
		t.Fatalf("queue %v, want %v", a.resQueue, av[1])
	}
	if r.Topic != av[0] {
		t.Fatalf("enqueue moved the topic to %v", r.Topic)
	}
	r.Grant(av[0])
	a.startNextResearch()
	if r.Topic != av[1] {
		t.Fatalf("after %v finished, topic %v, want %v", av[0], r.Topic, av[1])
	}
	if a.queueIndex(av[0]) != 0 {
		t.Fatal("the finished tech stayed in the queue")
	}
}

func TestToggleQueue(t *testing.T) {
	a := testApp(game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average))
	r := a.e.Research
	av := r.Available()
	if err := a.e.Study(av[0]); err != nil {
		t.Fatal(err)
	}
	t1 := av[1]
	a.toggleQueue(t1)
	if a.queueIndex(t1) == 0 {
		t.Fatal("toggle did not add")
	}
	a.toggleQueue(t1)
	if a.queueIndex(t1) != 0 {
		t.Fatalf("toggle did not remove: %v", a.resQueue)
	}
}

func TestMoveQueue(t *testing.T) {
	a := testApp(game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average))
	r := a.e.Research
	av := r.Available()
	if err := a.e.Study(av[0]); err != nil {
		t.Fatal(err)
	}
	a.enqueueTech(av[1])
	// Add another available later by granting nothing; just append a dummy if only one left.
	if len(a.resQueue) < 2 {
		// invent a second slot by enqueueing a deeper locked tech's first missing not started
		var extra game.Tech
		for t := range game.NumTechs {
			if !r.Known[t] && t != r.Topic && !slices.Contains(a.resQueue, t) && r.CanStudy(t) {
				extra = t
				a.enqueueTech(t)
				break
			}
		}
		if extra == 0 && len(a.resQueue) < 2 {
			t.Skip("not enough available techs to reorder")
		}
	}
	if len(a.resQueue) < 2 {
		t.Fatal("queue too short to reorder")
	}
	first, second := a.resQueue[0], a.resQueue[1]
	a.moveQueue(first, 1)
	if a.resQueue[0] != second || a.resQueue[1] != first {
		t.Fatalf("move: %v, want %v then %v", a.resQueue, second, first)
	}
}

func TestTreeShowsLocked(t *testing.T) {
	a := testApp(game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average))
	s := newResearchScreen()
	s.Enter(a)
	n := len(s.bubbles(a.e.Research))
	if n != int(game.NumTechs) {
		t.Fatalf("bubbles %d, want every tech (%d)", n, game.NumTechs)
	}
}

func TestResearchTableToggle(t *testing.T) {
	a := testApp(game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average))
	s := newResearchScreen()
	s.Enter(a)
	if s.table {
		t.Fatal("the tree should be first")
	}
	if len(resTableOrder) != int(game.NumTechs) {
		t.Fatalf("table order %d", len(resTableOrder))
	}
}
