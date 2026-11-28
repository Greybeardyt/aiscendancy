package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

func TestViewKeys(t *testing.T) {
	saved := keyJustPressed
	t.Cleanup(func() { keyJustPressed = saved })
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	home := a.e.HomeStar()
	a.open([]screen{newStarmapScreen()})

	press := func(k ebiten.Key) {
		t.Helper()
		keyJustPressed = func(kk ebiten.Key) bool { return kk == k }
		took, err := a.viewKeys()
		keyJustPressed = saved
		if err != nil {
			t.Fatal(err)
		}
		if !took {
			t.Fatalf("viewKeys did not take %v, top %T", k, a.top())
		}
	}

	press(ebiten.KeyC)
	if _, ok := a.top().(*planetsScreen); !ok {
		t.Fatalf("P: top %T, want planets", a.top())
	}
	press(ebiten.KeyC)
	if _, ok := a.top().(*starmapScreen); !ok {
		t.Fatalf("P toggle: top %T, want starmap", a.top())
	}

	press(ebiten.KeyW)
	if _, ok := a.top().(*fleetScreen); !ok {
		t.Fatalf("W: top %T, want fleet", a.top())
	}
	press(ebiten.KeyR)
	if _, ok := a.top().(*researchScreen); !ok {
		t.Fatalf("K from ships: top %T, want research", a.top())
	}
	press(ebiten.KeyS)
	if _, ok := a.top().(*speciesScreen); !ok {
		t.Fatalf("S: top %T, want species", a.top())
	}
	press(ebiten.KeyA)
	if _, ok := a.top().(*starmapScreen); !ok {
		t.Fatalf("M from species: top %T, want starmap", a.top())
	}

	a.push(newSystemScreen(home))
	press(ebiten.KeyC)
	if _, ok := a.top().(*planetsScreen); !ok {
		t.Fatalf("P from system: top %T", a.top())
	}
	press(ebiten.KeyA)
	if _, ok := a.top().(*starmapScreen); !ok {
		t.Fatalf("M from planets: top %T, want starmap", a.top())
	}

	// Navigate-pick: the jump keys stay off so a destination can be chosen.
	nav := newStarmapScreen()
	nav.nav = &navPick{}
	a.push(nav)
	keyJustPressed = func(kk ebiten.Key) bool { return kk == ebiten.KeyC }
	took, err := a.viewKeys()
	keyJustPressed = saved
	if err != nil {
		t.Fatal(err)
	}
	if took {
		t.Fatalf("P during navigate: took the key, top %T", a.top())
	}
	if _, ok := a.top().(*starmapScreen); !ok || len(a.stack) < 2 {
		t.Fatalf("navigate stack changed: top %T n %d", a.top(), len(a.stack))
	}
	_ = a.pop()
}

// A lone planets screen (as -planets) does not quit when P is pressed again.
func TestViewKeysNoQuit(t *testing.T) {
	saved := keyJustPressed
	t.Cleanup(func() { keyJustPressed = saved })
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	a.open([]screen{newPlanetsScreen()})
	keyJustPressed = func(kk ebiten.Key) bool { return kk == ebiten.KeyC }
	took, err := a.viewKeys()
	if err != nil {
		t.Fatal(err)
	}
	if !took {
		t.Fatal("P on planets was ignored")
	}
	if _, ok := a.top().(*planetsScreen); !ok || len(a.stack) != 1 {
		t.Fatalf("P on a lone planets screen: top %T n %d", a.top(), len(a.stack))
	}
}
