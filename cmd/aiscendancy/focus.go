package main

import "github.com/rewk/aiscendancy/game"

// speciesFocus is the New Game panel's Focus line: the playstyle
// category the species' special ability leans toward, without restating
// the ability itself.
func speciesFocus(in game.SpeciesInfo) string {
	return "Focus: " + speciesFocusLabel(in)
}

// speciesFocusLabel is the short category for in's special ability.
func speciesFocusLabel(in game.SpeciesInfo) string {
	switch in.Ability {
	case "SA_SuperMarines":
		return "Conquest"
	case "SA_DoubleHull":
		return "Warships"
	case "SA_BuildOnBlack":
		return "Industry"
	case "SA_KnowHomeWorlds":
		return "Scouting"
	case "SA_KnowRaces":
		return "Diplomacy"
	case "SA_HealShips":
		return "Recovery"
	case "SA_ForcePeace":
		return "Diplomacy"
	case "SA_DoublePower":
		return "Combat"
	case "SA_RepelAlienShips":
		return "Defence"
	case "SA_SapAlienPower":
		return "Combat"
	case "SA_Cornucopia":
		return "Growth"
	case "SA_BumpShipsInLanes":
		return "Interdiction"
	case "SA_StealResearch":
		return "Research"
	case "SA_ShieldPlanets":
		return "Defence"
	case "SA_MoreMaxPop":
		return "Expansion"
	case "SA_KnowStarLanes":
		return "Exploration"
	case "SA_BlockStarLanes":
		return "Defence"
	case "SA_CauseWar":
		return "Diplomacy"
	case "SA_FastLaneTravel":
		return "Mobility"
	case "SA_FreeResearch":
		return "Research"
	case "SA_IndustryBoost":
		return "Industry"
	default:
		return in.AbilityText
	}
}
