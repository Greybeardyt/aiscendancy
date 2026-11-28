package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
)

// holding fakes keys as down (keyPressed) and, if given, just pressed
// this tick (keyJustPressed); the real ones are back after the test.
func holding(t *testing.T, down []ebiten.Key, just ...ebiten.Key) {
	t.Helper()
	savedJ, savedP := keyJustPressed, keyPressed
	t.Cleanup(func() {
		keyJustPressed = savedJ
		keyPressed = savedP
	})
	keyJustPressed = func(k ebiten.Key) bool {
		for _, d := range just {
			if d == k {
				return true
			}
		}
		return false
	}
	keyPressed = func(k ebiten.Key) bool {
		for _, d := range down {
			if d == k {
				return true
			}
		}
		return false
	}
}

// idleHoldApp is a starmap window with no bot and nothing running, the
// home ready to grow a freeing worker in GrowthDays days (as
// TestRunUntilEventCap).
func idleHoldApp(t *testing.T) (*app, *game.Colony, int) {
	t.Helper()
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	c := e.Colonies[0]
	c.Project = nil
	e.Research.Topic = game.NoTech
	c.Pop = c.Busy()
	n0, ok := c.GrowthDays()
	if !ok || n0 < 3 {
		t.Fatalf("the home grows in %d days %v: the fixture proves nothing", n0, ok)
	}
	a := testApp(g)
	a.push(newStarmapScreen())
	return a, c, n0
}

func updateSpace(t *testing.T, a *app, down bool, just bool) {
	t.Helper()
	var d, j []ebiten.Key
	if down {
		d = []ebiten.Key{ebiten.KeySpace}
	}
	if just {
		j = []ebiten.Key{ebiten.KeySpace}
	}
	holding(t, d, j...)
	if err := a.Update(); err != nil {
		t.Fatal(err)
	}
}

// A tap of Space ends one day, and ticks after it with Space up run no
// more, past the hold delay.
func TestSpaceTapOneDay(t *testing.T) {
	a, _, _ := idleHoldApp(t)
	day := a.e.Day
	updateSpace(t, a, false, true)
	if a.e.Day != day+1 {
		t.Fatalf("tap: day %d, want %d", a.e.Day, day+1)
	}
	for range spaceHoldDelay + spaceHoldRate*3 {
		updateSpace(t, a, false, false)
	}
	if a.e.Day != day+1 {
		t.Errorf("after the tap, Space up: day %d, want %d", a.e.Day, day+1)
	}
}

// Holding Space ends the tap's day at once, waits spaceHoldDelay ticks,
// then one day every spaceHoldRate; a held replay is left alone.
func TestSpaceHoldPace(t *testing.T) {
	a, _, n0 := idleHoldApp(t)
	if n0 <= spaceHoldDelay/spaceHoldRate+3 {
		t.Fatalf("growth in %d days is too soon to prove the pace", n0)
	}
	day := a.e.Day
	updateSpace(t, a, true, true)
	if a.e.Day != day+1 {
		t.Fatalf("press: day %d, want %d", a.e.Day, day+1)
	}
	for i := 0; i < spaceHoldDelay-1; i++ {
		updateSpace(t, a, true, false)
		if a.e.Day != day+1 {
			t.Fatalf("during the delay (tick %d): day %d, want %d", i+1, a.e.Day, day+1)
		}
	}
	updateSpace(t, a, true, false)
	if a.e.Day != day+2 {
		t.Fatalf("first auto-day: day %d, want %d", a.e.Day, day+2)
	}
	for i := 0; i < spaceHoldRate-1; i++ {
		updateSpace(t, a, true, false)
		if a.e.Day != day+2 {
			t.Fatalf("during the rate (tick %d): day %d, want %d", i+1, a.e.Day, day+2)
		}
	}
	updateSpace(t, a, true, false)
	if a.e.Day != day+3 {
		t.Fatalf("second auto-day: day %d, want %d", a.e.Day, day+3)
	}
}

// spaceRepeats is false while a system replay runs or the screen is in
// combat mode, so a held Space does not skip the replay or step a round.
func TestSpaceRepeatsReplay(t *testing.T) {
	a, _, _ := idleHoldApp(t)
	if !a.spaceRepeats() {
		t.Fatal("the starmap should auto-repeat")
	}
	v := newSystemScreen(a.cl.Home)
	a.push(v)
	if !a.spaceRepeats() {
		t.Fatal("a quiet system screen should auto-repeat")
	}
	v.replay = &replay{fight: true}
	if a.spaceRepeats() {
		t.Fatal("a fight replay should not auto-repeat")
	}
	v.replay = &replay{}
	if a.spaceRepeats() {
		t.Fatal("a movement replay should not auto-repeat")
	}
	v.replay = nil
	if !a.spaceRepeats() {
		t.Fatal("after the replay, auto-repeat should return")
	}
}

// A hold stops on the same freeing growth skipDays would, and does not
// resume while Space stays down; after a release, a new press ends a
// day again.
func TestSpaceHoldStopsOnEvent(t *testing.T) {
	a, c, n0 := idleHoldApp(t)
	start := a.e.Day
	updateSpace(t, a, true, true)
	// Plenty of ticks to have run n0 days if it did not stop.
	for range n0*spaceHoldRate + spaceHoldDelay + 20 {
		updateSpace(t, a, true, false)
	}
	if a.e.Day != start+n0 {
		t.Fatalf("stopped at day %d, want %d (growth in %d days)", a.e.Day, start+n0, n0)
	}
	if len(a.log) != 1 || a.log[0].Ev.Kind != game.Grew {
		t.Fatalf("log %v, want the freeing growth", a.log)
	}
	if c.Free() != 1 {
		t.Fatalf("free %d, want 1", c.Free())
	}
	if !a.spaceHoldLock {
		t.Fatal("the hold was not locked on the event")
	}
	// Still held: no further day.
	for range spaceHoldRate * 3 {
		updateSpace(t, a, true, false)
	}
	if a.e.Day != start+n0 {
		t.Fatalf("resumed while held: day %d", a.e.Day)
	}
	// Release, then a new tap: one more day.
	updateSpace(t, a, false, false)
	if a.spaceHoldLock {
		t.Fatal("a release left the hold locked")
	}
	updateSpace(t, a, true, true)
	if a.e.Day != start+n0+1 {
		t.Fatalf("after release: day %d, want %d", a.e.Day, start+n0+1)
	}
}
