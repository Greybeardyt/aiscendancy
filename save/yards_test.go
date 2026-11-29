package save

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/rewk/aiscendancy/game"
)

// yardGame is a game whose home builds a ship in its main project and
// one in a second Shipyard's yard.
func yardGame(t *testing.T) (*game.Game, *game.Colony) {
	t.Helper()
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	e := g.Empires[0]
	for _, tc := range []game.Tech{game.OrbitalStructures, game.InterplanetaryExploration, game.TonklinDiary,
		game.Xenobiology, game.EnvironmentalEncapsulation, game.SpacetimeSurfing} {
		e.Research.Grant(tc)
	}
	home := e.Colonies[0]
	for slot := range 2 {
		if err := home.Planet.BuildOrbital(slot, game.Shipyard); err != nil {
			t.Fatal(err)
		}
	}
	home.Pop = home.Busy() + 2*game.Ship.Info().UsePop + 1
	d, ok := game.ScoutShip(e.Research)
	if !ok {
		t.Fatal("no scout")
	}
	for _, name := range []string{"Main", "Yard"} {
		if err := e.BuildShipNamed(home, d, name); err != nil {
			t.Fatal(err)
		}
	}
	if len(home.Yards) != 1 {
		t.Fatalf("%d yards", len(home.Yards))
	}
	return g, home
}

// The yards round-trip and the loaded game plays on as the original:
// both ships launch on the same day in both.
func TestRoundTripYards(t *testing.T) {
	g, home := yardGame(t)
	g.EndDay()
	path := filepath.Join(t.TempDir(), "y.json")
	if err := Write(path, &File{Version: Version, Game: g}); err != nil {
		t.Fatal(err)
	}
	f, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	lc := f.Game.Empires[0].Colonies[0]
	if !reflect.DeepEqual(lc.Yards, home.Yards) || !reflect.DeepEqual(lc.Project, home.Project) || lc.Yards[0].Progress == 0 {
		t.Fatalf("loaded yards %+v, want %+v", lc.Yards, home.Yards)
	}
	for day := 2; day <= 300; day++ {
		a, b := g.EndDay(), f.Game.EndDay()
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("day %d: %v vs %v", day, a, b)
		}
		if len(home.ShipProjects()) == 0 {
			if n := len(f.Game.Empires[0].Ships); n != 2 || len(lc.ShipProjects()) != 0 {
				t.Fatalf("loaded game: %d ships, %d building", n, len(lc.ShipProjects()))
			}
			return
		}
	}
	t.Fatal("the ships never launched")
}

// A save from before the yards (no "Yards" key anywhere, as every older
// save) loads with none, and a game without yards writes none.
func TestOldSaveNoYards(t *testing.T) {
	g := game.NewGame(1, []game.Species{game.Snovemdomas}, game.Average)
	path := filepath.Join(t.TempDir(), "old.json")
	if err := Write(path, &File{Version: Version, Game: g}); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(unzip(t, path), []byte(`"Yards"`)) {
		t.Fatal("a game without yards wrote a Yards key: older builds would see it")
	}
	f, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Game.Empires[0].Colonies {
		if c.Yards != nil {
			t.Errorf("%s loaded yards %+v", c.Planet.Name, c.Yards)
		}
	}
}

func unzip(t *testing.T, path string) []byte {
	t.Helper()
	fh, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	zr, err := gzip.NewReader(fh)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
