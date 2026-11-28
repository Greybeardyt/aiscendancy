package main

import (
	"testing"

	"github.com/rewk/aiscendancy/game"
)

func TestPlanetLayoutFourThreeUnchanged(t *testing.T) {
	t.Cleanup(resetLayout)
	screenW, screenH = wideW, baseH
	applyLayout()
	resetLayout()
	wantPanels := [5]rect{
		orig(7, 7, 115, 107),
		orig(123, 7, 231, 107),
		orig(239, 7, 347, 107),
		orig(355, 7, 455, 107),
		orig(463, 7, 633, 107),
	}
	if panels != wantPanels {
		t.Errorf("panels %+v, want %+v", panels, wantPanels)
	}
	if planetArea != orig(7, 115, 633, 473) {
		t.Errorf("planetArea %+v", planetArea)
	}
	if planetInfo != (rect{}) {
		t.Errorf("planetInfo should be empty in 4:3, got %+v", planetInfo)
	}
	if projColX1 != 1258 {
		t.Errorf("projColX1 %d", projColX1)
	}
	if queueX0 != 1258-queueIconW {
		t.Errorf("queueX0 %d", queueX0)
	}
	if cancelRect != (rect{panels[4].X0 + 4, panels[4].Y0 + 4, panels[4].X0 + 26, panels[4].Y0 + 26}) {
		t.Errorf("cancelRect %+v", cancelRect)
	}
	if pickFull != (rect{8, 8, 1272, 952}) {
		t.Errorf("pickFull %+v", pickFull)
	}
	if dlgBox != orig(152, 120, 488, 376) {
		t.Errorf("dlgBox %+v", dlgBox)
	}
	gx, gy := gridCentre()
	if gx != zoom*410 || gy != zoom*297 {
		t.Errorf("gridCentre %v,%v, want %v,%v", gx, gy, zoom*410, zoom*297)
	}
}

func TestPlanetLayoutWidescreen(t *testing.T) {
	t.Cleanup(resetLayout)
	screenW = wideW
	applyLayout()
	pad := wideW - baseW
	if planetArea != growRight(orig(7, 115, 633, 473), pad) {
		t.Fatalf("planetArea %+v", planetArea)
	}
	if planetArea.X1 != screenW-orig(7, 115, 633, 473).X0 && planetArea.X1 != orig(7, 115, 633, 473).X1+pad {
		t.Errorf("planetArea.X1 %d, screenW %d", planetArea.X1, screenW)
	}
	for i, r := range [4]rect{
		orig(7, 7, 115, 107),
		orig(123, 7, 231, 107),
		orig(239, 7, 347, 107),
		orig(355, 7, 455, 107),
	} {
		if panels[i] != r {
			t.Errorf("panel %d %+v, want %+v", i, panels[i], r)
		}
	}
	wantProj := shiftX(orig(463, 7, 633, 107), pad)
	if panels[4] != wantProj {
		t.Errorf("project panel %+v, want %+v", panels[4], wantProj)
	}
	gap := 8 * zoom
	wantInfo := rect{panels[3].X1 + gap, panels[3].Y0, panels[4].X0 - gap, panels[3].Y1}
	if planetInfo != wantInfo || planetInfo.X1-planetInfo.X0 < 100 {
		t.Errorf("planetInfo %+v, want %+v", planetInfo, wantInfo)
	}
	if projColX1 != screenW-(baseW-1258) {
		t.Errorf("projColX1 %d, want %d", projColX1, screenW-(baseW-1258))
	}
	if queueX0 != projColX1-queueIconW {
		t.Errorf("queueX0 %d", queueX0)
	}
	if cancelRect.X0 != panels[4].X0+4 || cancelRect.X1 != panels[4].X0+26 {
		t.Errorf("cancelRect %+v vs panel %+v", cancelRect, panels[4])
	}
	if pickFull != (rect{8, 8, screenW - 8, screenH - 8}) {
		t.Errorf("pickFull %+v", pickFull)
	}
	if dlgBox != shiftX(orig(152, 120, 488, 376), pad/2) {
		t.Errorf("dlgBox %+v, not centred", dlgBox)
	}
	gx, gy := gridCentre()
	if gx != float64(zoom*410)+float64(pad)/2 || gy != zoom*297 {
		t.Errorf("gridCentre %v,%v", gx, gy)
	}
	g := newGrid(game.MaxSize)
	for _, c := range game.Layout(game.MaxSize) {
		x, y := g.Centre(c)
		if x-halfW < float64(planetArea.X0) || x+halfW > float64(planetArea.X1) || y-halfH < float64(planetArea.Y0) || y+halfH > float64(planetArea.Y1) {
			t.Errorf("cell %v at (%v,%v) leaves the wide planetArea %+v", c, x, y, planetArea)
		}
		got, ok := g.CellAt(x, y)
		if !ok || got != c {
			t.Errorf("wide CellAt %v: got %v %v", c, got, ok)
		}
	}
	for k := 0; k < game.OrbitSlots; k++ {
		x, y := slotCentre(k)
		if x-slotHalf < float64(planetArea.X0) || y-slotHalf < float64(planetArea.Y0) || y+slotHalf > float64(planetArea.Y1) {
			t.Errorf("slot %d left the area", k)
		}
		if got, ok := SlotAt(x, y); !ok || got != k {
			t.Errorf("slot %d: got %d %v", k, got, ok)
		}
	}
}

func TestPlanetScreenExtends(t *testing.T) {
	t.Cleanup(resetLayout)
	a := &app{stack: []screen{&planetScreen{}}}
	if a.pillarboxed() {
		t.Fatal("4:3 planet should not pillarbox")
	}
	screenW = wideW
	applyLayout()
	if a.pillarboxed() {
		t.Fatal("widescreen planet should extend")
	}
	a.stack = []screen{newNewGameScreen()}
	if !a.pillarboxed() {
		t.Fatal("widescreen new game should still pillarbox")
	}
}

func TestSquareCounts(t *testing.T) {
	p := game.NewHomePlanet(1, "Test")
	w, ind, pros, res, black, built := squareCounts(p)
	if w+ind+pros+res+black != len(p.Cells()) {
		t.Errorf("counts %d+%d+%d+%d+%d != %d cells", w, ind, pros, res, black, len(p.Cells()))
	}
	if built != 1 {
		t.Errorf("home should have the colony base, buildings %d", built)
	}
}
