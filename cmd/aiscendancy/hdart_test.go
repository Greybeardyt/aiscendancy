package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/assets"
	"github.com/rewk/aiscendancy/game"
)

// hdPath names every species' portrait and picture by its name, the
// portraits bank's frames and the lgraceNN banks only.
func TestHDPaths(t *testing.T) {
	old := hdDir
	hdDir = "/x/hd"
	defer func() { hdDir = old }()
	if got := hdPath(portraitBank, int(game.Minions)); got != "/x/hd/portraits/Minions.png" {
		t.Errorf("portrait: %s", got)
	}
	if got := hdPath(pictureBank(game.Nimbuloids), 0); got != "/x/hd/portraits/large/Nimbuloids.png" {
		t.Errorf("picture: %s", got)
	}
	for _, bad := range []struct {
		bank  string
		frame int
	}{{portraitBank, -1}, {portraitBank, int(game.NumSpecies)}, {pictureBank(game.Orfa), 1}, {"lgracexx", 0}, {"planitem", 3}} {
		if got := hdPath(bad.bank, bad.frame); got != "" {
			t.Errorf("%s %d: %s", bad.bank, bad.frame, got)
		}
	}
	// The art made for it covers every species (when present on this box).
	dir := "/workspace/aiscendancy/art/portraits-hd"
	if _, err := os.Stat(dir); err != nil {
		return
	}
	for sp := range game.NumSpecies {
		for _, p := range []string{filepath.Join(dir, sp.String()+".png"), filepath.Join(dir, "large", sp.String()+".png")} {
			if _, err := os.Stat(p); err != nil {
				t.Errorf("%s: %v", sp, err)
			}
		}
	}
}

// An HD file stands in for its frame at the frame's size and offset; a
// missing one, or Original art, keeps the original.
func TestHDSprite(t *testing.T) {
	old := hdDir
	hdDir = t.TempDir()
	defer func() { hdDir = old }()
	if err := os.MkdirAll(filepath.Join(hdDir, "portraits"), 0o755); err != nil {
		t.Fatal(err)
	}
	im := image.NewRGBA(image.Rect(0, 0, 400, 400))
	im.Set(200, 200, color.White)
	f, err := os.Create(filepath.Join(hdDir, "portraits", game.Orfa.String()+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
	f.Close()
	orig := &assets.Sprite{Image: ebiten.NewImage(100, 100), Offset: image.Pt(-50, -50)}
	a := &app{}
	h := a.hdSprite(portraitBank, int(game.Orfa), orig)
	if h == nil || h.Scale != 0.25 || h.Offset != orig.Offset || h.Image.Bounds().Dx() != 400 {
		t.Fatalf("hd sprite %+v", h)
	}
	if a.hdSprite(portraitBank, int(game.Minions), orig) != nil {
		t.Error("a missing file gave a stand-in")
	}
	a.set.originalArt = true
	if a.hdSprite(portraitBank, int(game.Orfa), orig) != nil {
		t.Error("Original art still drew the HD portrait")
	}
}

// The Video tab's Original art row toggles the setting, saved as
// "original-art".
func TestOriginalArtSetting(t *testing.T) {
	var s settings
	s = videoClick(s, float64(setCtrl(setArt).X0+2), float64(setCtrl(setArt).Y0+2))
	if !s.originalArt || s.videoKeys()["original-art"] != true {
		t.Errorf("toggled: %v, keys %v", s.originalArt, s.videoKeys()["original-art"])
	}
}
