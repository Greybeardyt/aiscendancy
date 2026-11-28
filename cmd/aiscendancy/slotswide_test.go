package main

import "testing"

func TestSlotsWideLayout(t *testing.T) {
	t.Cleanup(resetLayout)
	// 4:3 baseline: the panel sits right of the list, not over it.
	if svPanel.X0 < mapArea.X1 {
		t.Fatalf("4:3 panel %+v overlaps the list %+v", svPanel, mapArea)
	}
	wantPanel := rect{mapTop.X0, mapTop.Y0, mapTop.X1, mapArea.Y1}
	wantTitle := rect{svPanel.X0, svPanel.Y0, svPanel.X1, mapTop.Y1}
	if svPanel != wantPanel || svTitle != wantTitle {
		t.Fatalf("4:3 svPanel %+v svTitle %+v", svPanel, svTitle)
	}

	screenW = wideW
	applyLayout()
	pad := wideW - baseW
	if mapArea.X1 != orig(7, 7, 466, 473).X1+pad {
		t.Fatalf("wide mapArea %+v", mapArea)
	}
	if svPanel != (rect{mapTop.X0, mapTop.Y0, mapTop.X1, mapArea.Y1}) {
		t.Fatalf("wide svPanel %+v, mapTop %+v mapArea %+v", svPanel, mapTop, mapArea)
	}
	if svTitle != (rect{svPanel.X0, svPanel.Y0, svPanel.X1, mapTop.Y1}) {
		t.Fatalf("wide svTitle %+v", svTitle)
	}
	if svPanel.X0 < mapArea.X1 {
		t.Fatalf("wide panel %+v overlaps the list %+v", svPanel, mapArea)
	}
	if svPanel.X1 != mapTop.X1 || svPanel.X0 != mapTop.X0 {
		t.Fatalf("panel should sit in the right chrome, svPanel %+v mapTop %+v", svPanel, mapTop)
	}
	if svTitle.X0 < svPanel.X0 || svTitle.X1 > svPanel.X1 || svTitle.Y0 != svPanel.Y0 {
		t.Fatalf("title %+v outside panel %+v", svTitle, svPanel)
	}
	m := svMap()
	if m.X0 < svPanel.X0 || m.X1 > svPanel.X1 || m.Y0 < svTitle.Y1 {
		t.Fatalf("map %+v outside the panel under the title", m)
	}
	for k := range statSeries {
		g := svGraph(k)
		if g.X0 < svPanel.X0 || g.X1 > svPanel.X1 || g.Y0 < m.Y1 || g.Y1 > svPanel.Y1 {
			t.Fatalf("graph %d %+v outside the panel under the map", k, g)
		}
		if g.X1-g.X0 < 40 || g.Y1-g.Y0 < 40 {
			t.Fatalf("graph %d too small: %+v", k, g)
		}
	}
	// Hit-testing: a click on the wide title is not in the list, and a
	// list click is not in the panel.
	if mapArea.has(float64(svTitle.X0+svTitle.X1)/2, float64(svTitle.Y0+svTitle.Y1)/2) {
		t.Fatal("the Load title is still over the list")
	}
	if svPanel.has(float64(mapArea.X0+50), float64(svY0(0)+10)) {
		t.Fatal("a list row sits in the panel")
	}
}

func TestSpeciesStatsBoxFollowsLayout(t *testing.T) {
	t.Cleanup(resetLayout)
	if statsBox != mapStack[2] {
		t.Fatalf("4:3 statsBox %+v, mapStack[2] %+v", statsBox, mapStack[2])
	}
	screenW = wideW
	applyLayout()
	if statsBox != mapStack[2] {
		t.Fatalf("wide statsBox %+v, mapStack[2] %+v", statsBox, mapStack[2])
	}
	if statsBox.X0 < mapArea.X1 {
		t.Fatalf("Stats button %+v overlaps the list %+v", statsBox, mapArea)
	}
}
