package main

import (
	"os"
	"testing"

	"github.com/rewk/aiscendancy/bot"
	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/save"
)

// TestYardsSave writes a save whose home has three Shipyards, two
// building, when YARDS_SAVE is a path: the colony screen's shot is
// aiscendancy -load it -star S -planet P -shot out.png.
func TestYardsSave(t *testing.T) {
	path := os.Getenv("YARDS_SAVE")
	if path == "" {
		t.Skip("YARDS_SAVE not set")
	}

	g := game.NewGame(7, []game.Species{game.Snovemdomas, game.Orfa}, game.Average)
	e := g.Empires[0]
	for _, tc := range []game.Tech{game.OrbitalStructures, game.InterplanetaryExploration, game.TonklinDiary,
		game.Xenobiology, game.EnvironmentalEncapsulation, game.SpacetimeSurfing} {
		e.Research.Grant(tc)
	}
	home := e.Colonies[0]
	for range 3 {
		if at, ok := home.Planet.BestCell(game.Factory, game.Base); ok {
			_ = home.Planet.Build(at, game.Factory)
		}
	}
	for slot := range 3 {
		if err := home.Planet.BuildOrbital(slot, game.Shipyard); err != nil {
			t.Fatal(err)
		}
	}
	home.Pop = home.Busy() + 3*game.Ship.Info().UsePop + 1
	scout, _ := game.ScoutShip(e.Research)
	ark, _ := game.ColonyShip(e.Research, false)
	if err := e.BuildShipNamed(home, ark, "Ark of Hope"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		e.EndDay()
	}
	if err := e.BuildShipNamed(home, scout, "Pathfinder"); err != nil {
		t.Fatal(err)
	}
	e.EndDay()
	if len(home.ShipProjects()) != 2 {
		t.Fatalf("%d ships building", len(home.ShipProjects()))
	}

	if err := save.Write(path, &save.File{Version: save.Version, Seed: g.Seed, Game: g, Bots: make([]*bot.State, len(g.Empires))}); err != nil {
		t.Fatal(err)
	}
	t.Logf("star %d planet %d", home.Star, home.PlanetIdx)
}
