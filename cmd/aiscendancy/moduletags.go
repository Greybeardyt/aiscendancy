package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// Soft tags on the system ships list and the fleet list (W): COL for a
// Colonizer, INV for an Invasion Module, so those ships are obvious at
// a glance. Colours stay off the harsh yellow used for idle status.
var (
	colTagColour = color.RGBA{80, 168, 148, 255} // soft teal
	invTagColour = color.RGBA{196, 118, 96, 255} // soft terracotta
)

type moduleTag struct {
	text string
	col  color.RGBA
}

// moduleTags are the special-module marks on d, Colonizer then Invasion
// Module, nothing else: those two are the ones you hunt for in a list.
func moduleTags(d game.Design) []moduleTag {
	var out []moduleTag
	if d.Colonizers() > 0 {
		out = append(out, moduleTag{"COL", colTagColour})
	}
	if d.InvasionModules() > 0 {
		out = append(out, moduleTag{"INV", invTagColour})
	}
	return out
}

// hasColonyOrInvade reports d carries a Colonizer or an Invasion Module.
func hasColonyOrInvade(d game.Design) bool {
	return d.Colonizers() > 0 || d.InvasionModules() > 0
}

// entrySpecials is entry i's design for the colony/invade filter: a
// build's project design, else the ship's.
func entrySpecials(e *game.Empire, i int) game.Design {
	if c := build(e, i); c != nil && c.pj != nil && c.pj.Design != nil {
		return *c.pj.Design
	}
	if e != nil && i >= 0 && i < len(e.Ships) {
		return e.Ships[i].Design
	}
	return game.Design{}
}

// drawModuleTags paints the COL/INV marks from (x, y) left to right,
// smallFace, and returns the x just past the last one (x unchanged when
// there are none).
func drawModuleTags(frame *ebiten.Image, tags []moduleTag, x, y, x1 float64) float64 {
	for _, t := range tags {
		w := ui.Width(t.text, smallFace)
		if x+w > x1 {
			break
		}
		ui.Print(frame, t.text, smallFace, x, y, t.col)
		x += w + 6
	}
	return x
}
