package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// pushRecent: most recent first, a building once, recentMax at most.
func TestPushRecent(t *testing.T) {
	var l []game.Item
	for _, it := range []game.Item{game.Factory, game.Laboratory, game.Factory, game.Agriplot} {
		l = pushRecent(l, it)
	}
	if want := []game.Item{game.Agriplot, game.Factory, game.Laboratory}; !slices.Equal(l, want) {
		t.Fatalf("list %v, want %v", l, want)
	}
	var surf []game.Item
	for it := game.Item(0); it < game.NumItems; it++ {
		if it.Surface() && it != game.ColonyBase {
			surf = append(surf, it)
		}
	}
	if len(surf) <= recentMax {
		t.Fatalf("fixture: %d surface buildings", len(surf))
	}
	l = nil
	for _, it := range surf {
		l = pushRecent(l, it)
	}
	if len(l) != recentMax || l[0] != surf[len(surf)-1] {
		t.Errorf("capped list %v", l)
	}
}

// The config form round-trips; unknown names, orbitals, projects and the
// Colony Base are dropped, and so are repeats.
func TestRecentConfig(t *testing.T) {
	l := []game.Item{game.Factory, game.Laboratory, game.Agriplot}
	if got := parseRecent(formatRecent(l)); !slices.Equal(got, l) {
		t.Fatalf("round trip %v, want %v", got, l)
	}
	s := "Factory, Bogus," + game.Shipyard.String() + "," + game.ColonyBase.String() + "," + game.Terraforming.String() + ",Factory,Laboratory"
	if got, want := parseRecent(s), []game.Item{game.Factory, game.Laboratory}; !slices.Equal(got, want) {
		t.Errorf("parse %q: %v, want %v", s, got, want)
	}
	if got := parseRecent(""); len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
}

// recentItems: the recent list first, then the colonies' running and
// queued surface buildings, those research allows only.
func TestRecentItems(t *testing.T) {
	a, s, col := pickerHome(t)
	col.Pop += 4
	if got := a.recentItems(); len(got) != 0 {
		t.Fatalf("fresh game: %v", got)
	}
	if err := col.Start(a.e.Research, game.Agriplot, accepting(t, a, s, game.Agriplot)); err != nil {
		t.Fatal(err)
	}
	if err := col.Enqueue(a.e.Research, game.Laboratory, accepting(t, a, s, game.Laboratory)); err != nil {
		t.Fatal(err)
	}
	locked := game.NoItem
	for it := game.Item(0); it < game.NumItems; it++ {
		if it.Surface() && it != game.ColonyBase && !a.e.Research.Allows(it) {
			locked = it
			break
		}
	}
	if locked == game.NoItem {
		t.Fatal("fixture: every surface building allowed")
	}
	a.recent = []game.Item{game.Factory, locked, game.Laboratory}
	if got, want := a.recentItems(), []game.Item{game.Factory, game.Laboratory, game.Agriplot}; !slices.Equal(got, want) {
		t.Errorf("items %v, want %v", got, want)
	}
}

// Picking in the per-square picker feeds the list, most recent first.
func TestRecentFedByPicker(t *testing.T) {
	a, s, _ := pickerHome(t)
	for _, it := range []game.Item{game.Factory, game.Laboratory} {
		s.cell, s.cellOK, s.slotOK = accepting(t, a, s, it), true, false
		if err := s.start(a, it); err != nil {
			t.Fatalf("start %s: %v", it, err)
		}
	}
	if want := []game.Item{game.Laboratory, game.Factory}; !slices.Equal(a.recent, want) {
		t.Errorf("recent %v, want %v", a.recent, want)
	}
}

// The bar: a click on an icon arms its building (the placement mode);
// each click on an accepting square then starts or queues it, the mode
// staying; a refused square does nothing; the armed icon disarms.
func TestRecentArmAndPlace(t *testing.T) {
	a, s, col := pickerHome(t)
	col.Pop += 4
	a.recent = []game.Item{game.Factory, game.Laboratory}
	s.layoutRecent(a)
	if len(s.recent) != 2 || s.recent[0].item != game.Factory || s.recent[1].item != game.Laboratory {
		t.Fatalf("bar %+v", s.recent)
	}
	b := s.recent[0]
	s.hoverAt(a, float64(b.r.X0+b.r.X1)/2, float64(b.r.Y0+b.r.Y1)/2)
	if s.recentOn != game.Factory || s.cellOK || s.slotOK {
		t.Fatalf("hover: on %v, cell %v, slot %v", s.recentOn, s.cellOK, s.slotOK)
	}
	if line := s.recentLine(b); !strings.HasPrefix(line, "Factory") {
		t.Errorf("line %q", line)
	}
	if _, err := s.leftClick(a); err != nil || s.placeItem != game.Factory {
		t.Fatalf("arm: %v, placing %v", err, s.placeItem)
	}
	var at []game.Cell
	for range 4 {
		c := accepting(t, a, s, game.Factory)
		s.cell, s.cellOK, s.slotOK, s.recentOn = c, true, false, game.NoItem
		if _, err := s.leftClick(a); err != nil || s.placeItem != game.Factory {
			t.Fatalf("click %v: %v, placing %v", c, err, s.placeItem)
		}
		at = append(at, c)
	}
	if col.Project == nil || col.Project.Item != game.Factory || col.Project.Cell != at[0] || len(col.Queue) != 3 {
		t.Fatalf("project %+v, queue %+v", col.Project, col.Queue)
	}
	for i, q := range col.Queue {
		if q.Item != game.Factory || q.Cell != at[i+1] {
			t.Errorf("queue %d: %+v, want Factory at %v", i, q, at[i+1])
		}
	}
	// A structure's square: refused, nothing queued, still armed.
	for _, c := range s.planet.Cells() {
		if s.planet.Surface[c].Item != game.NoItem {
			s.cell = c
			break
		}
	}
	if _, err := s.leftClick(a); err != nil || len(col.Queue) != 3 || s.placeItem != game.Factory || s.dlg != nil {
		t.Errorf("structure: %v, queue %d, placing %v, dialog %v", err, len(col.Queue), s.placeItem, s.dlg)
	}
	// Another icon switches; the armed icon again disarms.
	s.layoutRecent(a)
	lab, _ := s.recentButton(game.Laboratory)
	s.hoverAt(a, float64(lab.r.X0+lab.r.X1)/2, float64(lab.r.Y0+lab.r.Y1)/2)
	if _, err := s.leftClick(a); err != nil || s.placeItem != game.Laboratory {
		t.Fatalf("switch: %v, placing %v", err, s.placeItem)
	}
	if _, err := s.leftClick(a); err != nil || s.placing() {
		t.Errorf("disarm: %v, placing %v", err, s.placeItem)
	}
}

// An icon no free square accepts is refused: its click says why, nothing
// armed.
func TestRecentRefused(t *testing.T) {
	a, s, _ := pickerHome(t)
	a.recent = []game.Item{game.Factory}
	pl := s.plan()
	for _, c := range pl.Cells() { // fill every free square
		if pl.Surface[c].Item == game.NoItem {
			pl.Surface[c].Item = game.Habitat
		}
	}
	s.layoutRecent(a)
	if len(s.recent) != 1 || s.recent[0].err == nil {
		t.Fatalf("bar %+v", s.recent)
	}
	if err := s.clickRecent(a, s.recent[0]); err == nil || s.placing() {
		t.Errorf("refused click: %v, placing %v", err, s.placeItem)
	}
}

// The bar sits right under the project buttons in their column, on the
// screen, clear of the squares, the buttons and the queue stack (which
// gives up rows to it), at 4:3 and 16:9, with every project button and a
// full bar and queue.
func TestRecentLayout(t *testing.T) {
	defer resetLayout()
	for _, w := range []int{baseW, wideW} {
		screenW = w
		applyLayout()
		a, s, col := pickerHome(t)
		col.Pop += 20
		for it := game.Item(0); it < game.NumItems; it++ {
			if r := int(it.Info().ResearchReq); r >= 0 && r < len(a.e.Research.Known) && (it.PlanetWide() || it.Surface()) {
				a.e.Research.Known[r] = true
			}
		}
		for it := game.Item(0); it < game.NumItems && len(a.recent) < recentMax; it++ {
			if it.Surface() && it != game.ColonyBase {
				a.recent = append(a.recent, it)
			}
		}
		s.layoutRecent(a)
		pbs := s.projButtons(a)
		if len(s.recent) != recentMax {
			t.Fatalf("w %d: %d icons", w, len(s.recent))
		}
		top := projColY0
		if len(pbs) > 0 {
			top = pbs[len(pbs)-1].r.Y1
		}
		for _, b := range s.recent {
			r := b.r
			if r.Y0 < top || r.X1 > projColX1 || r.X0 < projColX1-projBtnW || r.X1 > screenW || r.Y1 > planetArea.Y1 {
				t.Errorf("w %d: icon %v at %+v outside the column under the buttons (top %d)", w, b.item, r, top)
			}
			for _, pb := range pbs {
				if overlaps(pb.r, float64(r.X0), float64(r.Y0), float64(r.X1), float64(r.Y1)) {
					t.Errorf("w %d: icon %+v over project button %+v", w, r, pb.r)
				}
			}
			for x := r.X0; x <= r.X1; x += 4 {
				for y := r.Y0; y <= r.Y1; y += 4 {
					if c, ok := s.grid.CellAt(float64(x), float64(y)); ok && s.planet.Size >= 0 {
						t.Errorf("w %d: icon %+v over square %v", w, r, c)
						x, y = r.X1+1, r.Y1+1
					}
				}
			}
		}
		for len(col.Queue) < queueRows+3 {
			col.Queue = append(col.Queue, game.Queued{Item: game.Factory})
		}
		shown, more := s.queueShownNow(len(col.Queue))
		if shown < 1 || more == 0 {
			t.Errorf("w %d: queue shown %d more %d", w, shown, more)
		}
		last := s.recent[len(s.recent)-1].r
		for k := 0; k <= shown; k++ {
			q := queueRect(k)
			if q.Y0 < last.Y1 {
				t.Errorf("w %d: queue row %d %+v under the bar's bottom %d", w, k, q, last.Y1)
			}
		}
	}
}
