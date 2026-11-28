package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/assets"
	"github.com/rewk/aiscendancy/cob"
)

// TestWideShots dumps widescreen frames when WIDE_SHOT is a directory.
// ASCEND_DIR or cob.DefaultDir must hold the game; WIDE_SAVE is a save
// to load (else the New Game screen only).
func TestWideShots(t *testing.T) {
	dir := os.Getenv("WIDE_SHOT")
	if dir == "" {
		t.Skip("WIDE_SHOT not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gameDir := os.Getenv("ASCEND_DIR")
	if gameDir == "" {
		gameDir = cob.DefaultDir()
	}
	as, err := assets.Open(gameDir)
	if err != nil {
		t.Skipf("no game at %s: %v", gameDir, err)
	}
	defer as.Close()

	t.Cleanup(resetLayout)
	a := newApp(as, nil, 0, "")
	a.set.wide = true
	a.set.scale = scaleFit
	a.applyVideo()
	if a.frame == nil || a.frame.Bounds().Dx() != screenW {
		a.frame = ebiten.NewImage(screenW, screenH)
	}

	shoot := func(name string) {
		t.Helper()
		if len(a.stack) == 0 {
			t.Fatalf("shoot %s: empty stack", name)
		}
		dst := a.frame
		if a.pillarboxed() {
			dst = a.ensureQuad()
		}
		dst.Fill(color.Black)
		a.top().Render(a, dst)
		a.top().Text(a, dst)
		if dst != a.frame {
			drawStarfield(a.frame)
			var op ebiten.DrawImageOptions
			op.GeoM.Translate(float64(pillarDX()), 0)
			a.frame.DrawImage(dst, &op)
		}
		img := image.NewRGBA(a.frame.Bounds())
		a.frame.ReadPixels(img.Pix)
		writePNG(filepath.Join(dir, name+".png"), img)
	}

	// New Game is pillarboxed; no save needed.
	a.open([]screen{newNewGameScreen()})
	shoot("newgame")

	savePath := os.Getenv("WIDE_SAVE")
	if savePath == "" {
		return
	}
	if err := a.loadFrom(savePath); err != nil {
		t.Fatal(err)
	}
	a.preload()

	a.open([]screen{newStarmapScreen()})
	shoot("starmap")

	a.push(newPlanetsScreen())
	shoot("planets")
	if err := a.back(); err != nil {
		t.Fatal(err)
	}

	a.push(newFleetScreen())
	shoot("fleet")
	if err := a.back(); err != nil {
		t.Fatal(err)
	}

	a.push(newResearchScreen())
	shoot("research")
	if err := a.back(); err != nil {
		t.Fatal(err)
	}

	a.push(newSpeciesScreen(0))
	shoot("species")
	if err := a.back(); err != nil {
		t.Fatal(err)
	}

	a.push(newStatsScreen())
	shoot("stats")
	if err := a.back(); err != nil {
		t.Fatal(err)
	}

	star := a.e.HomeStar()
	a.push(newSystemScreen(star))
	shoot("system")

	a.push(newPlanetScreen(star, 0))
	shoot("planet")
	if err := a.back(); err != nil {
		t.Fatal(err)
	}
	if err := a.pop(); err != nil {
		t.Fatal(err)
	}

	a.push(newSlotsScreen(false))
	shoot("slots")
}
