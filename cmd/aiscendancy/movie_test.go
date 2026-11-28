package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/cob"
	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/sound"
)

// subtitle.txt read: the rates and tunes at their FRAMENUMBER, tunes 6
// and 7 being intro00 and intro01, eighteen subtitles from frame 55, none
// before; the test skips without the game.
func TestMovieScript(t *testing.T) {
	dir := cob.DefaultDir()
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("no game at %s", dir)
	}
	g, err := cob.OpenGame(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	b, err := g.Read(movieScriptF)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := parseMovieScript(string(b))
	if err != nil {
		t.Fatal(err)
	}
	if want := []movieCue{{1, 12}, {474, 10}, {544, 10}, {604, 12}, {669, 12}}; !slices.Equal(ms.rates, want) {
		t.Errorf("rates %v, want %v", ms.rates, want)
	}
	if want := []movieCue{{20, 6}, {988, 7}}; !slices.Equal(ms.tunes, want) {
		t.Errorf("tunes %v, want %v", ms.tunes, want)
	}
	if want := []movieCue{{966, 100}, {971, 80}, {976, 60}, {981, 30}, {988, 127}}; !slices.Equal(ms.fades, want) {
		t.Errorf("fades %v, want %v", ms.fades, want)
	}
	lib, err := sound.OpenLibrary(g)
	if err != nil {
		t.Fatal(err)
	}
	if n := lib.Names(); n[6] != "intro00" || n[7] != "intro01" {
		t.Errorf("tunes 6, 7: %s, %s", n[6], n[7])
	}
	if len(ms.subs) != 18 {
		t.Errorf("%d subtitles", len(ms.subs))
	}
	for f, want := range map[int]string{54: "", 55: "THIS GALAXY CONSISTS", 119: "THIS GALAXY CONSISTS",
		120: "OF THREE HUNDRED BILLION STARS.", 1143: "WOULD GAIN"} {
		if got := ms.subAt(f); got != want {
			t.Errorf("frame %d: %q, want %q", f, got, want)
		}
	}
}

// Held, the jukebox stops its theme and starts none; a tune plays; the
// release closes it and a drawn theme starts at the next update.
func TestJukeboxHold(t *testing.T) {
	d := &fakeDeck{}
	j := &jukebox{dev: d, on: true, pick: func(n int) int { return 2 }}
	j.update()
	th := d.last()
	j.hold(true)
	j.update()
	if !th.closed || len(d.started) != 1 {
		t.Fatalf("held: theme %+v, %d started", th, len(d.started))
	}
	j.tune("intro00")
	in := d.last()
	if in.name != "intro00" || !in.playing {
		t.Fatalf("tune %+v", in)
	}
	in.playing = false // its end: still nothing
	j.update()
	if len(d.started) != 2 {
		t.Fatalf("%d started while held", len(d.started))
	}
	j.hold(false)
	j.update()
	if !in.closed || d.last().name != themes[2] {
		t.Fatalf("released: tune %+v, last %s", in, d.last().name)
	}
}

// F9 under the introduction loads the quick save (restart drops the
// stack, the movie with it, no leave): the jukebox's hold goes too, a
// theme plays on the loaded game.
func TestMovieLeftByLoad(t *testing.T) {
	dir := t.TempDir()
	g := game.NewGame(1, game.PickSpecies(1, game.Snovemdomas, 3), game.Average)
	w := testApp(g)
	w.savePath = filepath.Join(dir, "quick.json.gz")
	if !w.saveTo(w.savePath) {
		t.Fatal(w.toast)
	}
	a := &app{savePath: w.savePath, music: &jukebox{dev: &fakeDeck{}, on: true}}
	a.open([]screen{newOpeningScreen(), newMovieScreen()})
	a.music.hold(true) // the movie's Enter, which needs the assets
	pressing(t, ebiten.KeyF9)
	if err := a.Update(); err != nil || !a.inGame() {
		t.Fatalf("F9: %v, game %v (toast %q)", err, a.inGame(), a.toast)
	}
	if a.music.held {
		t.Error("the jukebox still held after the movie was dropped")
	}
}

// The app-level keys pass under the introduction: F3 (the music) and
// F12 (the screenshot, of the movie's frame) do not end it; others do.
func TestMovieKeys(t *testing.T) {
	for _, k := range []ebiten.Key{ebiten.KeyF3, ebiten.KeyF12} {
		if movieLeaves([]ebiten.Key{k}) {
			t.Errorf("%v ends the movie", k)
		}
	}
	if !movieLeaves([]ebiten.Key{ebiten.KeyF12, ebiten.KeyA}) || movieLeaves(nil) {
		t.Error("A kept it, or no key ended it")
	}
}

// FADEMUSIC cues fade intro00 down, then reset to full at intro01.
func TestParseMovieFades(t *testing.T) {
	in := "" +
		"FADEMUSIC     11\nCHANNEL       0\nVOLUME        100\nFRAMENUMBER   966\n\n" +
		"FADEMUSIC     11\nCHANNEL       0\nVOLUME        80\nFRAMENUMBER   971\n\n" +
		"FADEMUSIC     11\nCHANNEL       0\nVOLUME        60\nFRAMENUMBER   976\n\n" +
		"FADEMUSIC     11\nCHANNEL       0\nVOLUME        30\nFRAMENUMBER   981\n\n" +
		"FADEMUSIC     11\nCHANNEL       0\nVOLUME        127\nFRAMENUMBER   988\n\n" +
		"TUNEID        7\nFRAMENUMBER   988\n"
	ms, err := parseMovieScript(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []movieCue{{966, 100}, {971, 80}, {976, 60}, {981, 30}, {988, 127}}
	if !slices.Equal(ms.fades, want) {
		t.Errorf("fades %v, want %v", ms.fades, want)
	}
	if got := []movieCue{{988, 7}}; !slices.Equal(ms.tunes, got) {
		t.Errorf("tunes %v, want %v", ms.tunes, got)
	}
	for n, g := range map[int]float64{1: 1, 965: 1, 966: 1, 971: 0.8, 976: 0.6, 981: 0.3, 988: 1, 1143: 1} {
		if got := ms.fadeAt(n); mathAbs(got-g) > 0.001 {
			t.Errorf("frame %d: fade %v, want %v", n, got, g)
		}
	}
	// Midway 966→971 is halfway from 1 to 0.8; 981→988 falls toward 0.
	if got := ms.fadeAt(968); mathAbs(got-0.92) > 0.02 {
		t.Errorf("frame 968: fade %v, want ~0.92", got)
	}
	if got := ms.fadeAt(987); got > 0.1 {
		t.Errorf("frame 987: fade %v, want near 0 before the cut", got)
	}
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// The introduction plays at the fixed default mix, ignoring the user's
// music and voice sliders, and plays its tunes even when the jukebox is
// off. leave must not rewrite those settings.
func TestIntroMixIgnoresSettings(t *testing.T) {
	d := &fakeDeck{}
	a := &app{
		set:   settings{music: false, volume: 0.1, voice: 0.2, sfx: 0.3, introVO: true},
		music: &jukebox{dev: d, on: false},
	}
	was := a.set
	a.open([]screen{newOpeningScreen()})
	v, err := a.music.playNamed("intro00", introMusicVol)
	if err != nil || v == nil || d.last().name != "intro00" {
		t.Fatalf("playNamed while off: %v voice %v started %v", err, v, d.names())
	}
	fv := d.last()
	s := &movieScreen{
		vo:  &fakeVoice{playing: true, vol: 0.2},
		mus: fv, duck: &duckEnv{dt: 1, gain: []float64{math.Pow(10, -introVODuckDB/20)}},
		started: true, clock: 1,
		script: movieScript{fades: []movieCue{{966, 100}, {988, 127}}},
	}
	a.push(s)
	s.applyMusicMix(a)
	wantDuck := introMusicVol * math.Pow(10, -introVODuckDB/20)
	if vo, ok := s.vo.(*fakeVoice); !ok || math.Abs(vo.vol-introVoiceVol) > 1e-9 {
		t.Errorf("voice vol %v, want %v", vo.vol, introVoiceVol)
	}
	if math.Abs(fv.vol-wantDuck) > 1e-9 {
		t.Errorf("music vol %v, want ducked %v (user volume %v)", fv.vol, wantDuck, a.set.volume)
	}
	s.leave(a)
	if a.set != was {
		t.Errorf("leave mutated settings: %+v", a.set)
	}
	if a.music.on {
		t.Error("leave turned the jukebox on")
	}
	if a.music.held {
		t.Error("leave left the jukebox held")
	}
}
