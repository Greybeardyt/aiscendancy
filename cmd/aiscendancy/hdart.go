package main

import (
	"fmt"
	"image"
	_ "image/png" // the HD portraits
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/assets"
	"github.com/rewk/aiscendancy/game"
)

// HD race portraits: 4x upscales of the original's portraits (smraces,
// 100x100) and large pictures (lgraceNN, 297x200), read at run time from
// hd/portraits/<Species>.png and hd/portraits/large/<Species>.png beside
// the exe (never embedded: they are derived from the original art). Each
// stands in for its frame in app.spr, drawn at the frame's size and place
// (Sprite.Scale, smooth); a missing or unreadable file, or the Settings'
// Original art, draws the original frame.

// hdDir is the HD art's folder: hd beside the executable.
var hdDir = func() string {
	exe, err := os.Executable()
	if err != nil {
		return "hd"
	}
	return filepath.Join(filepath.Dir(exe), "hd")
}()

type hdKey struct {
	bank  string
	frame int
}

// hdPath is the HD file standing in for bank's frame, "" none.
func hdPath(bank string, frame int) string {
	switch {
	case bank == portraitBank && frame >= 0 && frame < int(game.NumSpecies):
		return filepath.Join(hdDir, "portraits", game.Species(frame).String()+".png")
	case strings.HasPrefix(bank, "lgrace") && frame == 0:
		n, err := strconv.Atoi(strings.TrimPrefix(bank, "lgrace"))
		if err != nil || n < 0 || n >= int(game.NumSpecies) || bank != pictureBank(game.Species(n)) {
			return ""
		}
		return filepath.Join(hdDir, "portraits", "large", game.Species(n).String()+".png")
	}
	return ""
}

// hdSprite is the HD stand-in for orig (bank's frame), nil when there is
// none, it cannot be read, or the original art is asked for. Loaded once
// (a failure too).
func (a *app) hdSprite(bank string, frame int, orig *assets.Sprite) *assets.Sprite {
	if a.set.originalArt || orig == nil || orig.Image == nil {
		return nil
	}
	path := hdPath(bank, frame)
	if path == "" {
		return nil
	}
	k := hdKey{bank, frame}
	if s, ok := a.hdCache[k]; ok {
		return s
	}
	if a.hdCache == nil {
		a.hdCache = map[hdKey]*assets.Sprite{}
	}
	s, err := loadHD(path, orig)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "hd art: %v\n", err)
	}
	a.hdCache[k] = s
	return s
}

// loadHD reads path as a stand-in for orig: scaled to orig's width, at
// orig's offset.
func loadHD(path string, orig *assets.Sprite) (*assets.Sprite, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	w := im.Bounds().Dx()
	if w == 0 {
		return nil, fmt.Errorf("%s: empty", path)
	}
	scale := float64(orig.Image.Bounds().Dx()) / float64(w)
	return &assets.Sprite{Image: ebiten.NewImageFromImage(im), Offset: orig.Offset, Frame: orig.Frame, Scale: scale}, nil
}
