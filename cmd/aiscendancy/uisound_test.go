package main

import (
	"os"
	"testing"
	"time"

	"github.com/rewk/aiscendancy/cob"
	"github.com/rewk/aiscendancy/sound"

	"github.com/hajimehoshi/ebiten/v2"
)

func peak(pcm []byte) int {
	m := 0
	for _, b := range pcm {
		d := int(b) - 128
		if d < 0 {
			d = -d
		}
		if d > m {
			m = d
		}
	}
	return m
}

func dur(pcm []byte) time.Duration {
	return time.Duration(len(pcm)) * time.Second / sound.SampleRate
}

// The synthesized fallbacks last as promised and stay quieter than a
// full-scale sample.
func TestSynthUISounds(t *testing.T) {
	c := synthClick()
	if d := dur(c); d < 20*time.Millisecond || d > 40*time.Millisecond {
		t.Errorf("click lasts %s, want 20-40ms", d)
	}
	if p := peak(c); p < 10 || p > 80 {
		t.Errorf("click peak %d, want a soft blip", p)
	}
	h := synthChime()
	if d := dur(h); d < 150*time.Millisecond || d > 250*time.Millisecond {
		t.Errorf("chime lasts %s, want 150-250ms", d)
	}
	if p := peak(h); p < 10 || p > 80 {
		t.Errorf("chime peak %d, want gentle", p)
	}
	k := synthTick()
	if d := dur(k); d < 20*time.Millisecond || d > 50*time.Millisecond {
		t.Errorf("tick lasts %s, want ~40ms", d)
	}
	if peak(k) >= peak(c) {
		t.Errorf("cancel tick peak %d, want softer than the click %d", peak(k), peak(c))
	}
}

// Without archives the click is the synth; with them it is button.voc
// when that file is a short ting.
func TestLoadUISounds(t *testing.T) {
	got := loadUISounds(nil)
	for _, name := range []string{uiClick, uiChime, uiCancel} {
		if _, ok := got[name]; !ok {
			t.Fatalf("missing %s in %v", name, keysOf(got))
		}
	}
	if dur(got[uiClick]) != dur(synthClick()) {
		t.Error("nil game did not keep the synth click")
	}
	dir := cob.DefaultDir()
	if _, err := os.Stat(dir); err != nil {
		if _, err := os.Stat("/tmp/ascend-game"); err == nil {
			t.Setenv("ASCEND_DIR", "/tmp/ascend-game")
			dir = "/tmp/ascend-game"
		} else {
			t.Skipf("no game at %s", cob.DefaultDir())
		}
	}
	g, err := cob.OpenGame(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { g.Close() })
	tr, err := sound.Effect(g, "button")
	if err != nil {
		t.Fatal(err)
	}
	bank := loadUISounds(g)
	if d := tr.Duration(); d < 20*time.Millisecond || d > 200*time.Millisecond {
		t.Fatalf("button.voc lasts %s, not a short click", d)
	}
	if dur(bank[uiClick]) != tr.Duration() {
		t.Errorf("click lasts %s, want button.voc %s", dur(bank[uiClick]), tr.Duration())
	}
}

func keysOf(m map[string][]byte) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	return k
}

func withSFX(a *app) *fakeDeck {
	d := &fakeDeck{}
	a.sfx = &sfx{dev: d, volume: 0.6}
	return d
}

// ui restarts a still-playing sound, volume 0 plays none, nil is safe.
func TestSfxUI(t *testing.T) {
	var none *sfx
	none.ui(uiClick)
	d := &fakeDeck{}
	x := &sfx{dev: d, volume: 0.6}
	x.ui(uiClick)
	x.ui(uiClick)
	if len(d.started) != 2 || d.names()[0] != uiClick || d.vols[1] != 0.6*uiVolume {
		t.Fatalf("retriggers: started %v vols %v", d.names(), d.vols)
	}
	if d.started[0].playing {
		t.Error("the first click was not stopped")
	}
	q := &fakeDeck{}
	(&sfx{dev: q}).ui(uiChime)
	if len(q.started) != 0 {
		t.Errorf("volume 0 played %v", q.names())
	}
}

// A Space tap clicks once; holding for auto-days plays no further UI
// sound.
func TestSpaceTapClicksHoldDoesNot(t *testing.T) {
	a, _, n0 := idleHoldApp(t)
	if n0 < 5 {
		t.Fatalf("growth in %d days is too soon", n0)
	}
	d := withSFX(a)
	updateSpace(t, a, false, true)
	if got := d.names(); len(got) != 1 || got[0] != uiClick {
		t.Fatalf("tap: played %v, want one click", got)
	}
	n := len(d.started)
	updateSpace(t, a, true, true)
	// press+hold: the tap's click, then delay+rate auto-days with none
	for range spaceHoldDelay + spaceHoldRate*3 {
		updateSpace(t, a, true, false)
	}
	if len(d.started) != n+1 {
		t.Errorf("hold added UI sounds: %v (had %d, now %d)", d.names(), n, len(d.started))
	}
}

// A dialog's Yes chimes, No ticks; back ticks.
func TestPromptAndBackSounds(t *testing.T) {
	a, _, _ := idleHoldApp(t)
	d := withSFX(a)
	p := prompt{[]string{"Go?"}, "Yes", "No"}
	pressing(t, ebiten.KeyEnter)
	if ok, yes := p.update(a); !ok || !yes || len(d.names()) != 1 || d.names()[0] != uiChime {
		t.Fatalf("Enter: ok %v yes %v played %v", ok, yes, d.names())
	}
	pressing(t, ebiten.KeyEscape)
	if ok, yes := p.update(a); !ok || yes || d.names()[1] != uiCancel {
		t.Fatalf("Esc: ok %v yes %v played %v", ok, yes, d.names())
	}
	n := len(d.started)
	if err := a.back(); err != nil {
		t.Fatal(err)
	}
	if a.quitting != true || d.names()[n] != uiCancel {
		t.Fatalf("back on the starmap: quitting %v played %v", a.quitting, d.names())
	}
}
