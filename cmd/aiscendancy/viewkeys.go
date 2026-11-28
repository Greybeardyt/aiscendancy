package main

// View-jump keys default to a left-hand cluster (rebindable in
// Settings → Controls; see binds.go):
//
//	C  planets (colonies)
//	W  ships (warships)
//	R  research
//	S  species — skipped in ship design (save as template) and negotiation
//	A  galaxy map (atlas); on the starmap, the last system

// viewKeys handles the jump keys at the app level so they work from the
// starmap, system, lists, planet screen and so on. True if a jump key
// was taken (the screen's Update must not also see it).
func (a *app) viewKeys() (bool, error) {
	if !a.canJumpViews() {
		return false, nil
	}
	switch {
	case a.bindDown(bindPlanets):
		return true, a.jumpTo(newPlanetsScreen())
	case a.bindDown(bindShips):
		return true, a.jumpTo(newFleetScreen())
	case a.bindDown(bindResearch):
		return true, a.jumpTo(newResearchScreen())
	case a.bindDown(bindSpecies):
		return true, a.jumpTo(newSpeciesScreen(-1))
	case a.bindDown(bindGalaxy):
		if _, ok := a.top().(*starmapScreen); ok {
			return true, a.goLastSystem()
		}
		return true, a.goGalaxy()
	}
	return false, nil
}

// canJumpViews is false on the intro, new game, opening, ship design,
// negotiation, movies, combat, a system replay, a navigate-pick, a
// planet or save-slot dialog, or any of the app-level modal popups.
func (a *app) canJumpViews() bool {
	if a == nil || a.g == nil || !a.inGame() || len(a.stack) == 0 {
		return false
	}
	if a.keysUp || a.setUp != nil || a.quitting || a.warn != nil {
		return false
	}
	if a.ending() || a.discovering() || a.exploring() || a.reporting() || a.contacting() || a.proposing() || a.charging() || a.winning() {
		return false
	}
	if t, ok := a.top().(interface{ typing() bool }); ok && t.typing() {
		return false
	}
	switch s := a.top().(type) {
	case *starmapScreen:
		return s.nav == nil
	case *systemScreen:
		return !s.inCombat(a) && s.replay == nil
	case *planetScreen:
		return s.confirm == nil && s.dlg == nil && s.pick == nil
	case *designScreen, *negotiateScreen, *introScreen, *openingScreen, *newGameScreen, *movieScreen:
		return false
	case *slotsScreen:
		return s.confirm == nil
	}
	return true
}

// jumpTo opens s, or pops it if it is already on top (toggle back).
// A located screen already in the stack is reused (stackOn).
func (a *app) jumpTo(s screen) error {
	if a.g == nil || s == nil {
		return nil
	}
	if p, ok := s.(located); ok {
		if q, ok := a.top().(located); ok && q.place() == p.place() {
			if len(a.stack) <= 1 {
				return nil
			}
			a.uiClick()
			return a.pop()
		}
	}
	a.uiClick()
	a.push(s)
	return nil
}
