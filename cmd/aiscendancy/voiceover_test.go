package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// findIntroVO looks next to the exe (or introVOSearch in tests) and is
// silent when the file is missing.
func TestFindIntroVO(t *testing.T) {
	introVOSearch = []string{t.TempDir()}
	t.Cleanup(func() { introVOSearch = nil })
	if p := findIntroVO(); p != "" {
		t.Errorf("missing file: %q", p)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "voiceover"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "voiceover", introVOFile)
	if err := os.WriteFile(path, []byte("ogg"), 0o644); err != nil {
		t.Fatal(err)
	}
	introVOSearch = []string{dir}
	if p := findIntroVO(); p != path {
		t.Errorf("got %q, want %q", p, path)
	}
}

// The duck drops about introVODuckDB while speech is on, with a 150 ms
// attack and 400 ms return in the silence after.
func TestBuildDuck(t *testing.T) {
	sr := 22050
	sec := func(t float64) int { return int(t * float64(sr)) }
	n := sec(2)
	pcm := make([]byte, n*4)
	// A 400 ms tone from 0.5 s, well above the gate.
	amp := int16(8000)
	for i := sec(0.5); i < sec(0.9) && i < n; i++ {
		off := i * 4
		pcm[off], pcm[off+1] = byte(amp), byte(amp>>8)
		pcm[off+2], pcm[off+3] = byte(amp), byte(amp>>8)
	}
	d := buildDuck(pcm, sr)
	wantMin := math.Pow(10, -introVODuckDB/20)
	// Mid-tone (0.75 s): fully ducked after the 150 ms attack.
	if g := d.at(0.75); math.Abs(g-wantMin) > 0.02 {
		t.Errorf("during speech gain %v, want %v", g, wantMin)
	}
	// Before any speech: full.
	if g := d.at(0.2); math.Abs(g-1) > 0.02 {
		t.Errorf("before speech gain %v, want 1", g)
	}
	// 50 ms after the tone: still coming back (release is 400 ms).
	if g := d.at(0.95); g < wantMin+0.02 || g > 0.5 {
		t.Errorf("just after speech gain %v, want a partial release", g)
	}
	// Long after: full again.
	if g := d.at(1.6); math.Abs(g-1) > 0.02 {
		t.Errorf("after release gain %v, want 1", g)
	}
}

// A missing or disabled voice-over does not start; startIntroVO is
// silent and leaves the movie free to end on its last frame.
func TestStartIntroVOMissing(t *testing.T) {
	introVOSearch = []string{t.TempDir()}
	t.Cleanup(func() { introVOSearch = nil })
	a := &app{set: settings{introVO: true, voice: 0.6}, music: &jukebox{dev: &fakeDeck{}, on: true}}
	v, d, dur := startIntroVO(a, a.set.voice)
	if v != nil || d != nil || dur != 0 {
		t.Errorf("missing file started %v duck %v dur %v", v, d, dur)
	}
	a.set.introVO = false
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "voiceover"), 0o755)
	os.WriteFile(filepath.Join(dir, "voiceover", introVOFile), []byte("x"), 0o644)
	introVOSearch = []string{dir}
	v, d, dur = startIntroVO(a, a.set.voice)
	if v != nil || d != nil || dur != 0 {
		t.Errorf("disabled started %v", v)
	}
	s := &movieScreen{ended: true}
	if s.voActive() {
		t.Error("no voice still active")
	}
}

func TestIntroVOOffset(t *testing.T) {
	if introVOOffset < 0 {
		t.Errorf("offset %v starts before the movie", introVOOffset)
	}
}
