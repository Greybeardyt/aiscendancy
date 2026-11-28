package main

import (
	"math"
	"testing"
)

// destRect maps the logical canvas into the window for each scale mode.
func TestVideoDestRect(t *testing.T) {
	a := &app{winW: 1920, winH: 1080}
	a.set.scale = scaleFit
	x, y, w, h := a.destRect()
	if math.Abs(w-1440) > 0.5 || math.Abs(h-1080) > 0.5 || math.Abs(x-240) > 0.5 || math.Abs(y) > 0.5 {
		t.Errorf("fit 1920x1080: %v,%v %vx%v, want 240,0 1440x1080", x, y, w, h)
	}
	a.set.scale = scaleInteger
	x, y, w, h = a.destRect()
	if w != 1280 || h != 960 || x != 320 || y != 60 {
		t.Errorf("integer 1920x1080: %v,%v %vx%v, want 320,60 1280x960", x, y, w, h)
	}
	a.set.scale = scaleStretch
	x, y, w, h = a.destRect()
	if x != 0 || y != 0 || w != 1920 || h != 1080 {
		t.Errorf("stretch: %v,%v %vx%v", x, y, w, h)
	}
	a.winW, a.winH = 0, 0
	x, y, w, h = a.destRect()
	if x != 0 || y != 0 || w != float64(baseW) || h != float64(baseH) {
		t.Errorf("unset window: %v,%v %vx%v", x, y, w, h)
	}
}

// applyLayout grows the 3D views and shifts the right-hand UI; 4:3 is
// the original rects.
func TestApplyLayoutWide(t *testing.T) {
	t.Cleanup(resetLayout)
	resetLayout()
	areaW := sysArea.X1 - sysArea.X0
	infoX0 := sysInfo.X0
	if sysArea.X1 != 466*zoom || panelX0 != 960 || listX1 != 1254 || newsBox != orig(474, 364, 633, 473) {
		t.Fatalf("4:3 layout: sysArea %+v panelX0 %d listX1 %d newsBox %+v", sysArea, panelX0, listX1, newsBox)
	}
	screenW = wideW
	applyLayout()
	pad := wideW - baseW
	if pad != 428 {
		t.Fatalf("pad %d", pad)
	}
	if sysArea.X1-sysArea.X0 != areaW+pad || mapArea.X1-mapArea.X0 != areaW+pad || resArea.X1-mapArea.X0 != (orig(7, 46, 477, 473).X1-mapArea.X0)+pad {
		t.Errorf("views did not grow: sys %v map %v res %v", sysArea, mapArea, resArea)
	}
	if sysInfo.X0 != infoX0+pad || mapNext.X0 != orig(474, 52, 549, 83).X0+pad || newsBox.X0 != orig(474, 364, 633, 473).X0+pad {
		t.Errorf("right UI not shifted: sysInfo %v mapNext %v newsBox %v", sysInfo, mapNext, newsBox)
	}
	if panelX0 != sysInfo.X0+12 || listX1 != sysInfo.X1-12 {
		t.Errorf("panelX0 %d listX1 %d", panelX0, listX1)
	}
	if sysTrim.X0 != sysArea.X1 || sysTrim.X1 != wideW || keysButton.X1 != wideW-4 {
		t.Errorf("trim/keys: sysTrim %v keys %v", sysTrim, keysButton)
	}
	if setBox.X0+(setBox.X1-setBox.X0)/2 != wideW/2 && (setBox.X0+setBox.X1)/2 != wideW/2 {
		t.Errorf("setBox not centred: %+v", setBox)
	}
	resetLayout()
	if sysArea.X1 != 466*zoom || panelX0 != 960 || keysButton.X1 != baseW-4 {
		t.Errorf("reset failed: sysArea %v panelX0 %d keys %v", sysArea, panelX0, keysButton)
	}
}

func TestParseScaleFilter(t *testing.T) {
	if parseScaleMode("integer") != scaleInteger || parseScaleMode("FIT") != scaleFit || parseScaleMode("stretch") != scaleStretch {
		t.Fatal("scale parse")
	}
	if parseFilterMode("linear") != filterLinear || parseFilterMode("nearest") != filterNearest {
		t.Fatal("filter parse")
	}
}

func TestPillarboxed(t *testing.T) {
	t.Cleanup(resetLayout)
	a := &app{stack: []screen{newOpeningScreen()}}
	if a.pillarboxed() {
		t.Fatal("4:3 opening should not pillarbox")
	}
	screenW = wideW
	applyLayout()
	if !a.pillarboxed() {
		t.Fatal("wide opening should pillarbox")
	}
	a.stack = []screen{newStarmapScreen()}
	if a.pillarboxed() {
		t.Fatal("wide starmap should extend")
	}
	a.stack = []screen{newStarmapScreen(), newLogScreen()}
	if a.pillarboxed() {
		t.Fatal("log over starmap should extend")
	}
	a.stack = []screen{newNewGameScreen()}
	if !a.pillarboxed() {
		t.Fatal("wide new game should pillarbox")
	}
	a.stack = []screen{&planetScreen{}}
	if a.pillarboxed() {
		t.Fatal("wide planet should extend")
	}
}

func TestSettingsVideoTab(t *testing.T) {
	t.Cleanup(resetLayout)
	a := &app{}
	a.set = settings{music: true, volume: 0.6, sfx: 0.5, vsync: true, winW: baseW, winH: baseH}
	if !a.settingsInput(true, false, false, false, 0, 0) || a.setUp == nil || a.setUp.tab != setTabSound {
		t.Fatal("F2 should open on the Sound tab")
	}
	x, y := mid(setTabBox(setTabVideo))
	a.settingsInput(false, false, true, true, x, y)
	if a.setUp.tab != setTabVideo {
		t.Fatal("Video tab not selected")
	}
	// Stay on Sound's rows: a click on Fullscreen (row 0 of the Video tab)
	// should toggle, not the music.
	fx, fy := mid(setCtrl(setFullscreen))
	a.settingsInput(false, false, true, true, fx, fy)
	if !a.set.fullscreen {
		t.Fatal("Fullscreen not toggled")
	}
	ax, ay := mid(setCtrl(setAspect))
	a.settingsInput(false, false, true, true, ax, ay)
	if !a.set.wide || screenW != wideW {
		t.Errorf("widescreen: set.wide %v screenW %d", a.set.wide, screenW)
	}
	cx, cy := mid(setCancel)
	a.settingsInput(false, false, true, true, cx, cy)
	if a.set.fullscreen || a.set.wide || screenW != baseW || a.setUp != nil {
		t.Errorf("Cancel did not restore video: %+v screenW %d up %v", a.set, screenW, a.setUp != nil)
	}
}

func TestVideoConfigKeys(t *testing.T) {
	s := settings{fullscreen: true, wide: true, scale: scaleInteger, filter: filterLinear, vsync: true, winW: 1920, winH: 1080}
	m := s.videoKeys()
	if m["fullscreen"] != true || m["widescreen"] != true || m["scale"] != "integer" || m["filter"] != "linear" || m["vsync"] != true || m["window-width"] != 1920 || m["window-height"] != 1080 {
		t.Errorf("%v", m)
	}
}
