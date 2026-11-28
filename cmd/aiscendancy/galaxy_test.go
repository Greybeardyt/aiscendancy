package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// M on the system screen opens the galaxy map; M on the starmap returns
// to that system. Repeat Move stays on the panel button.
func TestGalaxyKey(t *testing.T) {
	saved := keyJustPressed
	t.Cleanup(func() { keyJustPressed = saved })
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	home := a.e.HomeStar()
	a.open([]screen{newStarmapScreen(), newSystemScreen(home)})
	if _, ok := a.top().(*systemScreen); !ok || !a.lastSystemSet || a.lastSystem != home {
		t.Fatalf("open: top %T last %v %d", a.top(), a.lastSystemSet, a.lastSystem)
	}

	press := func(k ebiten.Key) {
		t.Helper()
		keyJustPressed = func(kk ebiten.Key) bool { return kk == k }
		if err := a.top().Update(a); err != nil {
			t.Fatal(err)
		}
		keyJustPressed = saved
	}

	press(ebiten.KeyA)
	if _, ok := a.top().(*starmapScreen); !ok {
		t.Fatalf("M from system: top %T, want starmap", a.top())
	}
	if n := len(a.stack); n != 1 {
		t.Fatalf("M from system: stack %d, want 1 (the existing map)", n)
	}

	press(ebiten.KeyA)
	s, ok := a.top().(*systemScreen)
	if !ok || s.star != home {
		t.Fatalf("M from starmap: top %T star %v, want system %d", a.top(), starOf(a.top()), home)
	}

	// A later system becomes the one M returns to.
	other := home
	for i := range a.cl.Stars {
		if i != home {
			other = i
			break
		}
	}
	if other == home {
		t.Fatal("need a second star")
	}
	a.push(newSystemScreen(other))
	press(ebiten.KeyA)
	if _, ok := a.top().(*starmapScreen); !ok {
		t.Fatalf("M from second system: top %T", a.top())
	}
	press(ebiten.KeyA)
	if s, ok := a.top().(*systemScreen); !ok || s.star != other {
		t.Fatalf("M returned to star %v, want %d", starOf(a.top()), other)
	}

	// No starmap under the system: M still opens one.
	a.stack = nil
	a.push(newSystemScreen(home))
	press(ebiten.KeyA)
	if _, ok := a.top().(*starmapScreen); !ok {
		t.Fatalf("M with no map under: top %T", a.top())
	}

	// M on a fresh map with no last system is a no-op: load a new app.
	b := testApp(g)
	b.open([]screen{newStarmapScreen()})
	keyJustPressed = func(kk ebiten.Key) bool { return kk == ebiten.KeyA }
	if err := b.top().Update(b); err != nil {
		t.Fatal(err)
	}
	keyJustPressed = saved
	if _, ok := b.top().(*starmapScreen); !ok || len(b.stack) != 1 {
		t.Fatalf("M with no last system: top %T stack %d", b.top(), len(b.stack))
	}
}

func starOf(s screen) int {
	if v, ok := s.(*systemScreen); ok {
		return v.star
	}
	return -1
}

// Esc after a jump to the galaxy map (A / goGalaxy drops the system)
// returns to that system instead of opening the quit prompt. Esc from
// the system still pops to the map, and Esc on the map then returns
// Esc on the galaxy map and the system view opens the quit/menu dialog
// (after cancel has cleared a selection). It does not switch those
// screens: A / the galaxy key still does. Esc on the open dialog is No.
func TestGalaxyEscOpensMenu(t *testing.T) {
	saved := keyJustPressed
	t.Cleanup(func() { keyJustPressed = saved })
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	home := a.e.HomeStar()
	a.open([]screen{newStarmapScreen(), newSystemScreen(home)})

	keyJustPressed = func(k ebiten.Key) bool { return k == ebiten.KeyA }
	if err := a.top().Update(a); err != nil {
		t.Fatal(err)
	}
	keyJustPressed = saved
	if _, ok := a.top().(*starmapScreen); !ok || len(a.stack) != 1 || a.quitting {
		t.Fatalf("after galaxy jump: top %T stack %d quitting %v", a.top(), len(a.stack), a.quitting)
	}

	pressing(t, ebiten.KeyEscape)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.top().(*starmapScreen); !ok || !a.quitting || len(a.stack) != 1 {
		t.Fatalf("Esc on galaxy: top %T quitting %v stack %d, want menu on the map", a.top(), a.quitting, len(a.stack))
	}

	pressing(t, ebiten.KeyEscape)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.top().(*starmapScreen); !ok || a.quitting || len(a.stack) != 1 {
		t.Fatalf("Esc on the menu: top %T quitting %v stack %d, want the map", a.top(), a.quitting, len(a.stack))
	}
}

// Esc on a system view (with the map under it) opens the menu and stays
// on the system; a second Esc dismisses the menu.
func TestSystemEscOpensMenu(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	home := a.e.HomeStar()
	a.open([]screen{newStarmapScreen(), newSystemScreen(home)})
	if err := a.back(); err != nil || !a.quitting {
		t.Fatalf("Esc on system: err %v quitting %v", err, a.quitting)
	}
	s, ok := a.top().(*systemScreen)
	if !ok || s.star != home || len(a.stack) != 2 {
		t.Fatalf("Esc on system: top %T star %v stack %d, want system %d", a.top(), starOf(a.top()), len(a.stack), home)
	}
	if err := a.answerQuit(false); err != nil || a.quitting {
		t.Fatalf("No: err %v quitting %v", err, a.quitting)
	}
	if _, ok := a.top().(*systemScreen); !ok || len(a.stack) != 2 {
		t.Fatalf("after No: top %T stack %d", a.top(), len(a.stack))
	}
}

// A fresh game starts on the starmap: Esc opens the menu, not a system.
func TestGalaxyEscFreshMapOpensMenu(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	a.open([]screen{newStarmapScreen()})
	if err := a.back(); err != nil || !a.quitting {
		t.Fatalf("Esc on a fresh map: err %v quitting %v", err, a.quitting)
	}
	if _, ok := a.top().(*starmapScreen); !ok || len(a.stack) != 1 {
		t.Fatalf("Esc on a fresh map: top %T stack %d, want the map", a.top(), len(a.stack))
	}
}

// Loading a save (setGame + a fresh starmap) is the same: Esc opens the
// menu, not the home system.
func TestGalaxyEscLoadOpensMenu(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	a := testApp(g)
	home := a.e.HomeStar()
	other := -1
	for i := range a.cl.Stars {
		if i != home {
			other = i
			break
		}
	}
	if other < 0 {
		t.Fatal("need another star")
	}
	a.open([]screen{newStarmapScreen(), newSystemScreen(other)})
	a.setGame(g, 0)
	a.stack = nil
	a.open([]screen{newStarmapScreen()})
	if err := a.back(); err != nil || !a.quitting {
		t.Fatalf("Esc after load: err %v quitting %v", err, a.quitting)
	}
	if _, ok := a.top().(*starmapScreen); !ok || len(a.stack) != 1 {
		t.Fatalf("Esc after load: top %T stack %d, want the map", a.top(), len(a.stack))
	}
}
