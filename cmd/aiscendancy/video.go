package main

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/rewk/aiscendancy/assets"
)

// The logical canvas is baseW×baseH (the original 640×480 at zoom 2)
// unless widescreen is on, when it is wideW×baseH (16:9 at the same
// height). Views that can grow (the system, the starmap and the lists
// that use them, the research tree, the planet screen) expand into the
// extra width; remaining fixed chrome screens stay 4:3 and are
// pillarboxed with a starfield.
const (
	baseW, baseH = 1280, 960
	wideW        = 1708 // 854×2, 16:9 at height 960
)

var screenW, screenH = baseW, baseH

// The original chrome's split: the big view's right edge, and the
// research tree's.
const (
	viewChromeSplit = 466 * zoom
	resChromeSplit  = 477 * zoom
)

// scaleMode is how the logical canvas is fitted to the window.
type scaleMode int

const (
	scaleFit     scaleMode = iota // uniform, letterbox or pillarbox
	scaleInteger                  // whole-pixel scale, starfield in the margins
	scaleStretch                  // fill the window, aspect may change
)

func (m scaleMode) String() string {
	switch m {
	case scaleInteger:
		return "integer"
	case scaleStretch:
		return "stretch"
	default:
		return "fit"
	}
}

func parseScaleMode(s string) scaleMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "integer", "pixel", "pixel-perfect":
		return scaleInteger
	case "stretch", "fill":
		return scaleStretch
	default:
		return scaleFit
	}
}

func (m scaleMode) label() string {
	switch m {
	case scaleInteger:
		return "Integer"
	case scaleStretch:
		return "Stretch"
	default:
		return "Fit"
	}
}

func (m scaleMode) next() scaleMode { return (m + 1) % 3 }

// filterMode is the blit filter when the canvas is scaled.
type filterMode int

const (
	filterNearest filterMode = iota
	filterLinear
)

func (m filterMode) String() string {
	if m == filterLinear {
		return "linear"
	}
	return "nearest"
}

func parseFilterMode(s string) filterMode {
	if strings.ToLower(strings.TrimSpace(s)) == "linear" {
		return filterLinear
	}
	return filterNearest
}

func (m filterMode) label() string {
	if m == filterLinear {
		return "Linear"
	}
	return "Nearest"
}

func (m filterMode) next() filterMode { return (m + 1) % 2 }

// windowSizes are the windowed sizes the settings cycle, native px.
var windowSizes = [][2]int{
	{1280, 960},
	{1708, 960},
	{1920, 1080},
	{1920, 1200},
	{2560, 1440},
}

func windowSizeLabel(w, h int) string {
	if w < 1 {
		w = baseW
	}
	if h < 1 {
		h = baseH
	}
	return strconv.Itoa(w) + "×" + strconv.Itoa(h)
}

func nextWindowSize(w, h int) (int, int) {
	for i, s := range windowSizes {
		if s[0] == w && s[1] == h {
			s = windowSizes[(i+1)%len(windowSizes)]
			return s[0], s[1]
		}
	}
	return windowSizes[0][0], windowSizes[0][1]
}

// applyLayout sets every package-level rect that follows the logical
// width: a pad of 0 is the original 4:3, otherwise the views grow and
// the right-hand panels shift.
func applyLayout() {
	if screenW < baseW {
		screenW = baseW
	}
	screenH = baseH
	pad := screenW - baseW

	sysArea = growRight(orig(7, 7, 466, 473), pad)
	sysTop = shiftX(orig(466, 0, 640, 142), pad)
	sysInfo = shiftX(orig(474, 142, 633, 473), pad)
	sysInfoBox = shiftX(orig(474, 142, 633, 395), pad)
	sysTrim = rect{sysArea.X1, 0, screenW, screenH}

	sysPanel = shiftX(orig(466, 0, 640, 142), pad)
	sysStrip = shiftX(orig(466, 0, 640, 55), pad)
	sysEndTurn = shiftX(orig(479, 55, 523, 86), pad)
	sysRepeat = shiftX(orig(531, 55, 575, 86), pad)
	sysAuto = shiftX(orig(583, 55, 627, 86), pad)
	sysFilters = [2]rect{shiftX(orig(479, 103, 549, 134), pad), shiftX(orig(557, 103, 627, 134), pad)}
	stripIcon = shiftX(orig(474, 8, 500, 40), pad)

	mapArea = growRight(orig(7, 7, 466, 473), pad)
	mapTop = shiftX(orig(474, 7, 633, 44), pad)
	mapNext = shiftX(orig(474, 52, 549, 83), pad)
	mapSkip = shiftX(orig(557, 52, 633, 83), pad)
	for k := range mapStack {
		mapStack[k] = shiftX(orig(474, 130+39*k, 633, 161+39*k), pad)
	}
	mapTrim = rect{mapArea.X1, 0, screenW, screenH}
	newsBox = shiftX(orig(474, 364, 633, 473), pad)

	resArea = growRight(orig(7, 46, 477, 473), pad)
	resBox = shiftX(orig(485, 7, 633, 434), pad)
	resCurrent = shiftX(orig(524, 442, 594, 473), pad)
	resTitle = float64(resArea.X0+resArea.X1) / 2

	panelX0 = sysInfo.X0 + 12
	listX1 = sysInfo.X1 - 12
	planetPicCX = listX1 - planetPicD/2
	planetTextX1 = listX1 - planetPicD - 8

	negX0, negX1 = mapArea.X0+padX, mapArea.X1-padX
	negPortY = mapArea.Y0 + padY
	negBox = rect{negX0, negPortY + negPortSide + 16, negX1, negPortY + negPortSide + 16 + 2*padY + int(6*logLineH)}
	negMenuTop = float64(negBox.Y1) + logLineH

	keysButton = rect{screenW - 28, screenH - 28, screenW - 4, screenH - 4}
	keysBot = screenH - 10
	setBox = rect{(screenW - setW) / 2, (screenH - setH) / 2, (screenW + setW) / 2, (screenH + setH) / 2}
	layoutSetButtons()
	applyPlanetLayout(pad)
	svPanel = rect{mapTop.X0, mapTop.Y0, mapTop.X1, mapArea.Y1}
	svTitle = rect{svPanel.X0, svPanel.Y0, svPanel.X1, mapTop.Y1}
	statsBox = mapStack[2]
	negFlagX = negX0 + negPortSide + 24
	layoutQuit()
}

func shiftX(r rect, pad int) rect {
	r.X0 += pad
	r.X1 += pad
	return r
}

func growRight(r rect, pad int) rect {
	r.X1 += pad
	return r
}

// resetLayout puts the package rects back to 4:3. Tests that change
// screenW must call this when they finish.
func resetLayout() {
	screenW, screenH = baseW, baseH
	applyLayout()
}

// applyVideo makes the window match a.set's video fields: the logical
// canvas, the layout, fullscreen, vsync and the windowed size.
func (a *app) applyVideo() {
	if a == nil {
		return
	}
	w := baseW
	if a.set.wide {
		w = wideW
	}
	changed := screenW != w
	screenW, screenH = w, baseH
	applyLayout()
	if a.frame == nil || a.frame.Bounds().Dx() != screenW || a.frame.Bounds().Dy() != screenH {
		a.frame = ebiten.NewImage(screenW, screenH)
	}
	if a.quad != nil && (a.quad.Bounds().Dx() != baseW || a.quad.Bounds().Dy() != baseH) {
		a.quad = ebiten.NewImage(baseW, baseH)
	}
	ebiten.SetFullscreen(a.set.fullscreen)
	ebiten.SetVsyncEnabled(a.set.vsync)
	if !a.set.fullscreen {
		ww, wh := a.set.winW, a.set.winH
		if ww < 1 {
			ww = baseW
		}
		if wh < 1 {
			wh = baseH
		}
		ebiten.SetWindowSize(ww, wh)
	}
	if changed {
		relayoutCameras(a)
	}
}

// persistVideo writes the video keys into the config file, when the
// window has one (F11 toggles fullscreen without opening settings).
func (a *app) persistVideo() {
	if a == nil || a.configPath == "" {
		return
	}
	if err := writeConfig(a.configPath, a.set.videoKeys()); err != nil {
		a.toastFor("settings: "+err.Error(), true)
	}
}

func relayoutCameras(a *app) {
	if a == nil {
		return
	}
	for _, s := range a.stack {
		switch s := s.(type) {
		case *systemScreen:
			s.cam.Cx = float64(sysArea.X0+sysArea.X1) / 2
			s.cam.Cy = float64(sysArea.Y0+sysArea.Y1)/2 + zoom*95
		case *starmapScreen:
			s.cam.Cx = float64(mapArea.X0+mapArea.X1) / 2
			s.cam.Cy = float64(mapArea.Y0+mapArea.Y1) / 2
		}
	}
}

// pillarboxed is whether the top screen is a fixed 4:3 chrome, drawn in
// a centred block with a starfield in the side bands.
func (a *app) pillarboxed() bool {
	if a == nil || screenW <= baseW || len(a.stack) == 0 {
		return false
	}
	for i := len(a.stack) - 1; i >= 0; i-- {
		switch a.stack[i].(type) {
		case *logScreen:
			continue
		case *systemScreen, *starmapScreen, *fleetScreen, *planetsScreen,
			*speciesScreen, *slotsScreen, *statsScreen, *negotiateScreen,
			*researchScreen, *planetScreen:
			return false
		default:
			return true
		}
	}
	return true
}

func (a *app) ensureQuad() *ebiten.Image {
	if a.quad == nil || a.quad.Bounds().Dx() != baseW || a.quad.Bounds().Dy() != baseH {
		a.quad = ebiten.NewImage(baseW, baseH)
	}
	return a.quad
}

func pillarDX() int {
	if screenW <= baseW {
		return 0
	}
	return (screenW - baseW) / 2
}

// destRect is where the logical canvas sits in the window, in window
// pixels. A window of size 0 (tests, or before the first Layout) is 1:1.
func (a *app) destRect() (x, y, w, h float64) {
	lw, lh := float64(screenW), float64(screenH)
	ow, oh := float64(a.winW), float64(a.winH)
	if ow < 1 || oh < 1 {
		return 0, 0, lw, lh
	}
	switch a.set.scale {
	case scaleStretch:
		return 0, 0, ow, oh
	case scaleInteger:
		s := math.Floor(min(ow/lw, oh/lh))
		if s < 1 {
			s = min(ow/lw, oh/lh)
		}
		w, h = lw*s, lh*s
		return (ow - w) / 2, (oh - h) / 2, w, h
	default:
		s := min(ow/lw, oh/lh)
		w, h = lw*s, lh*s
		return (ow - w) / 2, (oh - h) / 2, w, h
	}
}

func (a *app) blitFilter() ebiten.Filter {
	if a.set.filter == filterLinear {
		return ebiten.FilterLinear
	}
	return ebiten.FilterNearest
}

// logicalMouse is the cursor in logical canvas pixels, after the
// window-to-canvas scale (not the 4:3 pillar offset).
func (a *app) logicalMouse() (float64, float64) {
	mx, my := ebiten.CursorPosition()
	x, y, w, h := a.destRect()
	if w < 1 || h < 1 {
		return float64(mx), float64(my)
	}
	return (float64(mx) - x) / w * float64(screenW), (float64(my) - y) / h * float64(screenH)
}

func (a *app) contentMouse() (float64, float64) {
	lx, ly := a.logicalMouse()
	if a.pillarboxed() {
		lx -= float64(pillarDX())
	}
	return lx, ly
}

func (a *app) fullFrameOverlay() bool {
	return a.setUp != nil || a.keysUp
}

// blitFrame draws the logical canvas onto the window, with a starfield
// in any leftover bands.
func (a *app) blitFrame(screen *ebiten.Image) {
	if screen == nil {
		return
	}
	x, y, w, h := a.destRect()
	if w < 1 || h < 1 {
		return
	}
	if a.set.scale != scaleStretch && (x > 0.5 || y > 0.5 || x+w < float64(a.winW)-0.5 || y+h < float64(a.winH)-0.5) {
		drawStarfield(screen)
	} else {
		screen.Fill(color.Black)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(w/float64(screenW), h/float64(screenH))
	op.GeoM.Translate(x, y)
	op.Filter = a.blitFilter()
	screen.DrawImage(a.frame, &op)
}

// drawSplitChrome paints a 640×480 chrome sprite split at splitNative:
// the left piece stays put, the right-hand panel moves with the
// widescreen pad, and the top and bottom frame are tiled across the new
// gap so the bar stays continuous.
func drawSplitChrome(dst *ebiten.Image, sp *assets.Sprite, splitNative, viewY0, viewY1 int) {
	if sp == nil || sp.Image == nil {
		return
	}
	pad := screenW - baseW
	if pad <= 0 {
		drawSprite(dst, sp, 0, 0)
		return
	}
	splitSrc := splitNative / zoom
	if splitSrc < 1 {
		drawSprite(dst, sp, 0, 0)
		return
	}
	b := sp.Image.Bounds()
	if splitSrc > b.Dx() {
		splitSrc = b.Dx()
	}
	part := func(src *ebiten.Image, dx float64) {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(sp.Offset.X), float64(sp.Offset.Y))
		op.GeoM.Scale(zoom, zoom)
		op.GeoM.Translate(dx, 0)
		dst.DrawImage(src, &op)
	}
	left := sp.Image.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Min.X+splitSrc, b.Max.Y)).(*ebiten.Image)
	right := sp.Image.SubImage(image.Rect(b.Min.X+splitSrc, b.Min.Y, b.Max.X, b.Max.Y)).(*ebiten.Image)
	part(left, 0)
	part(right, float64(splitNative+pad))
	// Tile the existing top and bottom frame across the gap, using a
	// strip just left of the split so the joint matches the left piece.
	if viewY0 > 0 {
		tileChromeBar(dst, sp, b, splitSrc, 0, viewY0/zoom, splitNative, 0, pad, viewY0)
	}
	if viewY1 < screenH {
		srcY0 := viewY1 / zoom
		tileChromeBar(dst, sp, b, splitSrc, srcY0, b.Dy(), splitNative, viewY1, pad, screenH-viewY1)
	}
}

// tileChromeBar tiles a horizontal strip of sp, just left of splitSrc,
// into the dest bar [dx,dx+dw)×[dy,dy+dh).
func tileChromeBar(dst *ebiten.Image, sp *assets.Sprite, b image.Rectangle, splitSrc, srcY0, srcY1, dx, dy, dw, dh int) {
	if dw < 1 || dh < 1 || srcY1 <= srcY0 {
		return
	}
	tw := 16
	if tw > splitSrc {
		tw = splitSrc
	}
	if tw < 1 {
		return
	}
	src := image.Rect(b.Min.X+splitSrc-tw, b.Min.Y+srcY0, b.Min.X+splitSrc, b.Min.Y+srcY1)
	sub := sp.Image.SubImage(src).(*ebiten.Image)
	sh := src.Dy()
	if sh < 1 {
		return
	}
	tileW := tw * zoom
	sy := float64(dh) / float64(sh)
	clip := dst.SubImage(image.Rect(dx, dy, dx+dw, dy+dh)).(*ebiten.Image)
	for x := 0; x < dw; x += tileW {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(sp.Offset.X), float64(sp.Offset.Y))
		op.GeoM.Scale(zoom, sy)
		op.GeoM.Translate(float64(dx+x), float64(dy))
		clip.DrawImage(sub, &op)
	}
}

var (
	starCache  *ebiten.Image
	starCacheW int
	starCacheH int
)

func drawStarfield(dst *ebiten.Image) {
	if dst == nil {
		return
	}
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return
	}
	if starCache == nil || starCacheW != w || starCacheH != h {
		starCache = ebiten.NewImage(w, h)
		starCacheW, starCacheH = w, h
		starCache.Fill(color.RGBA{2, 4, 12, 255})
		n := w * h / 1600
		if n < 80 {
			n = 80
		}
		for i := 0; i < n; i++ {
			x := (i*1_258_291_7 + 17) % w
			y := (i*2_971_215_073 + 31) % h
			c := uint8(120 + (i*17)%100)
			if i%9 == 0 {
				c = 230
			}
			starCache.Set(x, y, color.RGBA{c, c, uint8(min(255, int(c)+20)), 255})
		}
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	dst.DrawImage(starCache, &op)
}
