package main

import (
	"bytes"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"

	"github.com/rewk/aiscendancy/sound"
)

// The introduction's voice-over, an optional file beside the executable
// (voiceover/intro_vo.ogg). It is not baked into the binary. Missing, it
// is skipped with no message; a decode failure is logged and the movie
// plays without it. The take is played at its original pace, started
// with the first movie frame (introVOOffset seconds later, never
// earlier than the movie): "Ascendancy" lands as the title sits on the
// last frames, which are held until the take finishes.
const (
	introVOFile    = "intro_vo.ogg"
	introVOOffset  = 0.0 // seconds after the first frame; must be >= 0
	introMusicVol  = 0.6 // fixed intro mix, independent of the user's sliders
	introVoiceVol  = 0.6
	introVODuckDB  = 8.0  // music drop while speech is on
	introVOAttack  = 0.15 // seconds to reach the duck
	introVORelease = 0.40 // seconds to return between lines
	introVOThresh  = 0.015
)

// introVOSearch, when set (tests), replaces the executable's directory
// and the working directory as the places that may contain voiceover/.
var introVOSearch []string

// findIntroVO is the path of intro_vo.ogg next to the exe or in the
// working directory, "" none.
func findIntroVO() string {
	dirs := introVOSearch
	if dirs == nil {
		dirs = introVODirs()
	}
	for _, dir := range dirs {
		p := filepath.Join(dir, "voiceover", introVOFile)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func introVODirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		dirs = append(dirs, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	return dirs
}

// loadIntroVO decodes the ogg to s16le stereo at the card's rate, for
// play and a duck envelope. path empty or a failure: nil, nil, 0, err
// (err nil when the file is simply absent).
func loadIntroVO(path string) ([]byte, *duckEnv, float64, error) {
	if path == "" {
		return nil, nil, 0, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, 0, err
	}
	defer f.Close()
	s, err := vorbis.DecodeWithSampleRate(sound.SampleRate, f)
	if err != nil {
		return nil, nil, 0, err
	}
	pcm, err := io.ReadAll(s)
	if err != nil {
		return nil, nil, 0, err
	}
	if n := int(s.Length()); n > 0 && len(pcm) > n {
		pcm = pcm[:n]
	}
	dur := float64(len(pcm)) / float64(sound.SampleRate*4)
	return pcm, buildDuck(pcm, sound.SampleRate), dur, nil
}

// duckEnv is a sidechain-style gain curve, one value every dt seconds,
// 1 between lines and 10^(-introVODuckDB/20) on speech.
type duckEnv struct {
	dt   float64
	gain []float64
}

func (d *duckEnv) at(t float64) float64 {
	if d == nil || len(d.gain) == 0 {
		return 1
	}
	if t <= 0 {
		return d.gain[0]
	}
	x := t / d.dt
	i := int(x)
	if i >= len(d.gain)-1 {
		return d.gain[len(d.gain)-1]
	}
	f := x - float64(i)
	return d.gain[i]*(1-f) + d.gain[i+1]*f
}

// buildDuck is the music's duck curve for pcm (s16le stereo at sr),
// 150 ms attack and 400 ms release around speech gates.
func buildDuck(pcm []byte, sr int) *duckEnv {
	hop := sr / 100 // 10 ms
	if hop < 1 {
		hop = 1
	}
	nFrames := len(pcm) / 4
	n := (nFrames + hop - 1) / hop
	if n == 0 {
		return &duckEnv{dt: 0.01, gain: []float64{1}}
	}
	speech := make([]bool, n)
	for i := range n {
		a := i * hop
		b := a + hop
		if b > nFrames {
			b = nFrames
		}
		var sum float64
		for f := a; f < b; f++ {
			off := f * 4
			l := int16(pcm[off]) | int16(pcm[off+1])<<8
			r := int16(pcm[off+2]) | int16(pcm[off+3])<<8
			xl := float64(l) / 32768
			xr := float64(r) / 32768
			sum += xl*xl + xr*xr
		}
		c := b - a
		if c == 0 {
			continue
		}
		speech[i] = math.Sqrt(sum/float64(2*c)) >= introVOThresh
	}
	dt := float64(hop) / float64(sr)
	gain := make([]float64, n)
	var db float64
	for i, on := range speech {
		target := 0.0
		if on {
			target = -introVODuckDB
		}
		if target < db {
			db -= introVODuckDB * dt / introVOAttack
			if db < target {
				db = target
			}
		} else if target > db {
			db += introVODuckDB * dt / introVORelease
			if db > target {
				db = target
			}
		}
		gain[i] = math.Pow(10, db/20)
	}
	return &duckEnv{dt: dt, gain: gain}
}

// startIntroVO loads and starts the voice-over at volume if the setting
// is on and the file is there. A failure is logged; missing is silent.
func startIntroVO(a *app, vol float64) (voice, *duckEnv, float64) {
	if a == nil || !a.set.introVO || vol <= 0 {
		return nil, nil, 0
	}
	path := findIntroVO()
	if path == "" {
		return nil, nil, 0
	}
	pcm, duck, dur, err := loadIntroVO(path)
	if err != nil {
		log.Printf("introduction voiceover: %v", err)
		return nil, nil, 0
	}
	if len(pcm) == 0 {
		return nil, nil, 0
	}
	v, err := a.music.playStream(bytes.NewReader(pcm), vol)
	if err != nil {
		log.Printf("introduction voiceover: %v", err)
		return nil, nil, 0
	}
	return v, duck, dur
}
