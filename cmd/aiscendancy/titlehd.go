package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"

	"github.com/hajimehoshi/ebiten/v2"
)

// The HD title backdrop: art/title-hd.jpg, an original painting made for
// this fork (the stone head over the orange canyon, after the 1995
// title), upscaled to 2048x1152. It covers the canvas, aspect kept,
// centred; the menu's frame and the ASCENDANCY lettering are cut from
// data/0opening.gif at load (openPanel, openTitle: the player's files,
// nothing of the original is embedded) and drawn at zoom where the old
// picture had them.

//go:embed art/title-hd.jpg
var titleHDJPG []byte

func titleHD() (image.Image, error) {
	im, _, err := image.Decode(bytes.NewReader(titleHDJPG))
	return im, err
}

// openPanelRect is the menu's stone frame in the 640x480 picture, the
// seven slots inside it.
var openPanelRect = image.Rect(152, 193, 485, 478)

// openTitleRect holds the ASCENDANCY lettering in the picture.
var openTitleRect = image.Rect(120, 128, 520, 192)

// openPanel is the frame cut out whole (the slots are filled over it).
func openPanel(pic image.Image) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, openPanelRect.Dx(), openPanelRect.Dy()))
	draw.Draw(out, out.Bounds(), pic, openPanelRect.Min, draw.Src)
	return out
}

// lettering reports c as the title's mauve (157,109,99 and 176,132,123
// in the palette), not the sky's orange or the head's brown: blue close
// to green, red well under the sky's.
func lettering(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	r, g, b = r>>8, g>>8, b>>8
	return g > 0 && b*100 >= g*80 && r < 215 && r > g && g > 70
}

// titleUp is openTitle's resolution over the picture's: the lettering
// is redrawn smooth at 4x and drawn at zoom/titleUp.
const titleUp = 4

// openTitle is the lettering redrawn for the HD art: its pixels keyed
// out of the picture (lettering), the fog's gaps closed (a 3x3 dilate
// then erode), upscaled smooth (bilinear, then a soft threshold), filled
// with the original's mauve top to bottom over a dark glow so it reads
// on the painted head.
func openTitle(pic image.Image) image.Image {
	w, h := openTitleRect.Dx(), openTitleRect.Dy()
	m := make([]float64, w*h)
	for y := range h {
		for x := range w {
			if lettering(pic.At(openTitleRect.Min.X+x, openTitleRect.Min.Y+y)) {
				m[y*w+x] = 1
			}
		}
	}
	m = morph(morph(m, w, h, true), w, h, false)
	W, H := w*titleUp, h*titleUp
	at := func(fx, fy float64) float64 { // bilinear, 0 outside
		x0, y0 := int(fx), int(fy)
		dx, dy := fx-float64(x0), fy-float64(y0)
		get := func(x, y int) float64 {
			if x < 0 || y < 0 || x >= w || y >= h {
				return 0
			}
			return m[y*w+x]
		}
		return (get(x0, y0)*(1-dx)+get(x0+1, y0)*dx)*(1-dy) + (get(x0, y0+1)*(1-dx)+get(x0+1, y0+1)*dx)*dy
	}
	cov := make([]float64, W*H)
	for y := range H {
		for x := range W {
			v := at((float64(x)+0.5)/titleUp-0.5, (float64(y)+0.5)/titleUp-0.5)
			cov[y*W+x] = smooth(0.35, 0.65, v)
		}
	}
	glow := boxBlur(cov, W, H, 2*titleUp)
	out := image.NewRGBA(image.Rect(0, 0, W, H))
	top, bot := [3]float64{226, 190, 178}, [3]float64{184, 136, 124}
	shade := [3]float64{30, 16, 10}
	for y := range H {
		t := float64(y) / float64(H-1)
		for x := range W {
			a := cov[y*W+x]
			g := min(1, 2.2*glow[y*W+x]) * 0.8 * (1 - a)
			al := a + g
			if al <= 0 {
				continue
			}
			var c [3]float64
			for k := range 3 {
				ink := top[k]*(1-t) + bot[k]*t
				c[k] = ink*a + shade[k]*g // premultiplied
			}
			out.SetRGBA(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), uint8(255 * min(al, 1))})
		}
	}
	return out
}

// morph is a 3x3 dilate (grow) or erode of the w x h mask m.
func morph(m []float64, w, h int, grow bool) []float64 {
	out := make([]float64, len(m))
	for y := range h {
		for x := range w {
			v := m[y*w+x]
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					xx, yy := x+dx, y+dy
					n := 0.0
					if xx >= 0 && yy >= 0 && xx < w && yy < h {
						n = m[yy*w+xx]
					}
					if grow {
						v = max(v, n)
					} else {
						v = min(v, n)
					}
				}
			}
			out[y*w+x] = v
		}
	}
	return out
}

// smooth is smoothstep from e0 to e1.
func smooth(e0, e1, v float64) float64 {
	t := min(max((v-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}

// boxBlur blurs the w x h field m with a (2r+1)-wide box, twice.
func boxBlur(m []float64, w, h, r int) []float64 {
	pass := func(src []float64, horiz bool) []float64 {
		out := make([]float64, len(src))
		n, l := h, w
		if !horiz {
			n, l = w, h
		}
		for i := range n {
			idx := func(j int) int {
				if horiz {
					return i*w + j
				}
				return j*w + i
			}
			sum := 0.0
			for j := -r; j <= r; j++ {
				if j >= 0 && j < l {
					sum += src[idx(j)]
				}
			}
			for j := range l {
				out[idx(j)] = sum / float64(2*r+1)
				if k := j - r; k >= 0 {
					sum -= src[idx(k)]
				}
				if k := j + r + 1; k < l {
					sum += src[idx(k)]
				}
			}
		}
		return out
	}
	for range 2 {
		m = pass(pass(m, true), false)
	}
	return m
}

// coverOp scales a w x h image to cover sw x sh, centred, aspect kept.
func coverOp(w, h, sw, sh int) ebiten.DrawImageOptions {
	k := max(float64(sw)/float64(w), float64(sh)/float64(h))
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(k, k)
	op.GeoM.Translate((float64(sw)-k*float64(w))/2, (float64(sh)-k*float64(h))/2)
	op.Filter = ebiten.FilterLinear
	return op
}

// draw paints the opening's backdrop: the HD art over the canvas, the
// frame and lettering at zoom over it; the old picture when no HD or
// original (the Settings' Original art).
func (o *openingArt) draw(sc *ebiten.Image, original bool) {
	if o.hd == nil || original {
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(zoom, zoom)
		sc.DrawImage(o.picture, &op)
		return
	}
	b, sb := o.hd.Bounds(), sc.Bounds()
	op := coverOp(b.Dx(), b.Dy(), sb.Dx(), sb.Dy())
	sc.DrawImage(o.hd, &op)
	var top ebiten.DrawImageOptions
	top.GeoM.Scale(float64(zoom)/titleUp, float64(zoom)/titleUp)
	top.GeoM.Translate(float64(zoom*openTitleRect.Min.X), float64(zoom*openTitleRect.Min.Y))
	top.Filter = ebiten.FilterLinear
	sc.DrawImage(o.title, &top)
	var pan ebiten.DrawImageOptions
	pan.GeoM.Scale(zoom, zoom)
	pan.GeoM.Translate(float64(zoom*openPanelRect.Min.X), float64(zoom*openPanelRect.Min.Y))
	sc.DrawImage(o.panel, &pan)
}
