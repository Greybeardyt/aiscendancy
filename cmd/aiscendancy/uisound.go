package main

import (
	"log"
	"math"
	"time"

	"github.com/rewk/aiscendancy/cob"
	"github.com/rewk/aiscendancy/sound"
)

// UI sounds (docs/screens.md "Sound effects"): a quiet click, a short
// confirm chime, a lower cancel tick. They play at uiVolume of the
// config's sfx volume (F2, 0: none), quieter than the music and the
// combat cues. The click is the original's button.voc (the ting the
// remake used not to play) when that file opens and is short; else a
// synthesized blip. The chime and the tick are synthesized: nothing in
// the archives is a gentle confirm or a soft cancel.
const (
	uiClick  = "ui-click"
	uiChime  = "ui-chime"
	uiCancel = "ui-tick"

	// uiVolume is the fraction of the sfx volume used for UI sounds.
	uiVolume = 0.5
)

func (a *app) uiClick() {
	if a != nil {
		a.sfx.ui(uiClick)
	}
}
func (a *app) uiOK() {
	if a != nil {
		a.sfx.ui(uiChime)
	}
}
func (a *app) uiCancel() {
	if a != nil {
		a.sfx.ui(uiCancel)
	}
}

// ui plays a UI sound, restarting it if the same one is still going
// (each press should tick). Nil-safe; volume 0 plays none. A card
// failure mutes the effects for good, as play does.
func (x *sfx) ui(name string) {
	if x == nil || x.dead || x.volume <= 0 {
		return
	}
	v, err := x.dev.effect(name, x.volume*uiVolume)
	if err == nil {
		err = x.dev.err()
	}
	if err != nil {
		log.Printf("sound effects: %v; muted", err)
		x.dead = true
		return
	}
	if x.playing == nil {
		x.playing = map[string]voice{}
	}
	if old := x.playing[name]; old != nil {
		old.Close()
	}
	x.playing[name] = v
}

// loadUISounds is the raw PCM for the UI names: synthesized, the click
// replaced by button.voc when it loads and lasts under 200ms.
func loadUISounds(g *cob.Game) map[string][]byte {
	out := map[string][]byte{
		uiClick:  synthClick(),
		uiChime:  synthChime(),
		uiCancel: synthTick(),
	}
	if g == nil {
		return out
	}
	t, err := sound.Effect(g, "button")
	if err != nil {
		return out
	}
	if d := t.Duration(); d >= 20*time.Millisecond && d <= 200*time.Millisecond {
		out[uiClick] = append([]byte(nil), t.PCM()...)
	}
	return out
}

func synthSample(ms int, at func(t, dur float64) float64) []byte {
	n := sound.SampleRate * ms / 1000
	if n < 1 {
		n = 1
	}
	dur := float64(n) / sound.SampleRate
	raw := make([]byte, n)
	for i := 0; i < n; i++ {
		s := at(float64(i)/sound.SampleRate, dur)
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		raw[i] = byte(int(math.Round(128 + s*127)))
	}
	return raw
}

func envAD(t, att, dec, dur float64) float64 {
	switch {
	case t < att:
		return t / att
	case t > dur:
		return 0
	}
	u := (t - att) / max(dur-att, 1e-9)
	return math.Exp(-dec * u)
}

// synthClick is a 30ms soft blip, the fallback when button.voc is away.
func synthClick() []byte {
	return synthSample(30, func(t, dur float64) float64 {
		e := envAD(t, 0.002, 6, dur)
		return 0.28 * e * math.Sin(2*math.Pi*1400*t)
	})
}

// synthChime is a 200ms gentle two-tone confirm (C5 and E5).
func synthChime() []byte {
	return synthSample(200, func(t, dur float64) float64 {
		e := envAD(t, 0.006, 4.2, dur)
		a := math.Sin(2 * math.Pi * 523.25 * t)
		b := 0.7 * math.Sin(2*math.Pi*659.25*t)
		return 0.22 * e * (a + b) / 1.7
	})
}

// synthTick is a 40ms lower, quieter cancel tick.
func synthTick() []byte {
	return synthSample(40, func(t, dur float64) float64 {
		e := envAD(t, 0.002, 7, dur)
		hz := 420 - 80*t/dur
		return 0.18 * e * math.Sin(2*math.Pi*hz*t)
	})
}
