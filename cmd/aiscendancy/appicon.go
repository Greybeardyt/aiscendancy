package main

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"
)

// The app icon (icon/: an original greybord image, generated for this
// fork, not the 1995 game's art). The exe carries icon/aiscendancy.ico
// as its resource icon (winres/winres.json, built into the
// rsrc_windows_*.syso by go-winres make); the window gets these PNGs, so
// the title bar and the taskbar show it on every platform.
//
//go:embed icon/icon-16.png icon/icon-32.png icon/icon-48.png icon/icon-64.png icon/icon-256.png
var iconFS embed.FS

// appIcons are the window icon's sizes, decoded (the bad ones skipped).
func appIcons() []image.Image {
	var out []image.Image
	for _, s := range []string{"16", "32", "48", "64", "256"} {
		b, err := iconFS.ReadFile("icon/icon-" + s + ".png")
		if err != nil {
			continue
		}
		if im, _, err := image.Decode(bytes.NewReader(b)); err == nil {
			out = append(out, im)
		}
	}
	return out
}
