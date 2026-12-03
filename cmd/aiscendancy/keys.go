package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/rewk/aiscendancy/ui"
)

// The key help (F1): keyTable is THE list of the window's bindings, the
// overlay draws it as is; a binding changed in a screen's Update changes
// here too. The overlay is modal over any screen, popups included:
// F1, Esc, the mouse's back button or a left click close it, F3 and F12
// pass (app.Update reads them first), the rest is swallowed. It never
// runs a day.

// keysButton is the "?" button, the mouse's way to F1: the frame's
// bottom-right corner, over the chrome's border, drawn by app.Draw over
// any screen and read by app.Update before it.
var keysButton = rect{screenW - 28, screenH - 28, screenW - 4, screenH - 4}

// keyJustPressed is inpututil.IsKeyJustPressed behind a seam: the tests
// swap it to fake a key.
var keyJustPressed = inpututil.IsKeyJustPressed

// keyPressed is ebiten.IsKeyPressed behind a seam: the tests swap it to
// fake a hold (Space's auto-repeat).
var keyPressed = ebiten.IsKeyPressed

// mouseJustPressed is inpututil.IsMouseButtonJustPressed behind a seam:
// the tests swap it to fake a press. The system lists and the planet
// screen act on the press, not the release.
var mouseJustPressed = inpututil.IsMouseButtonJustPressed

// testCursor, when set, is the cursor in native px (app.mouse); tests
// set it so a click can be driven through Update.
var testCursor func() (float64, float64)

type keyRow struct{ keys, what string }

type keySection struct {
	title string
	rows  []keyRow
}

// The sections keysSection names.
const (
	keysEverywhere = "Everywhere"
	keysStarmap    = "Starmap"
	keysSystem     = "System"
	keysPlanet     = "Planet"
	keysResearch   = "Research"
	keysDesign     = "Ship design"
	keysLists      = "Lists (planets, ships, log, news, saves, stats)"
	keysSpecies    = "Species"
	keysPopups     = "Popups"
)

func keyTableFor(km keymap) []keySection {
	k := func(id bindID) string { return keyLabel(km[id]) }
	return []keySection{
		{keysEverywhere, []keyRow{
			{k(bindEndDay) + ", mouse forward", "end the day (warns if combat waits);"},
			{"", "skip a replay; next round in combat"},
			{k(bindEndDay) + " (hold)", "keep ending days until an event"},
			{k(bindBack) + ", mouse back", "back, cancel; galaxy/system: menu; other screens: back"},
			{k(bindLog), "log"},
			{k(bindPlanets) + " / " + k(bindShips) + " / " + k(bindResearch), "planets / ships / research"},
			{k(bindSpecies), "species (not in design, negotiation)"},
			{k(bindGalaxy), "galaxy map; starmap: last system"},
			{k(bindStats), "stats: the history's graphs"},
			{k(bindHelp) + ", ? (bottom right)", "this help"},
			{k(bindSettings), "settings: sound, video and controls"},
			{k(bindMusic), "music on / off"},
			{k(bindQuickSave) + " / " + k(bindQuickLoad), "quick save / load"},
			{k(bindFullscreen) + " / " + k(bindScreenshot), "fullscreen / screenshot"},
			{"wheel", "scroll lists, zoom 3D views"},
		}},
		{keysStarmap, []keyRow{
			{"drag", "rotate"},
			{"wheel", "zoom"},
			{"arrows", "pan"},
			{"click a star", "its system"},
			{"Navigate…: click a star", "send the ship; right click: cancel"},
			{k(bindLanes), "lanes on / off"},
			{k(bindResetCam), "reset camera"},
		}},
		{keysSystem, []keyRow{
			{"drag", "rotate"},
			{"wheel", "zoom; over the lists, scroll"},
			{"arrows", "pan"},
			{k(bindGrid) + " / " + k(bindElevation), "grid / elevation lines"},
			{k(bindResetCam), "reset camera"},
			{"click", "select; a selected planet: open"},
			{"Ctrl+click / Ctrl+A", "add, drop / all; 2-click in orbit: all there"},
			{"ship: click", "send every selected ship to a planet, lane end"},
			{"ship: click nothing", "ship selected: height step; click: go"},
			{"right click", "end the step or aim, deselect"},
			{k(bindCancelOrder), "cancel the order (the panel's Stop)"},
			{k(bindLeaveOrbit) + " / " + k(bindNavigate), "leave orbit / navigate (a group: as a convoy)"},
			{k(bindAuto), "auto: every ordered ship"},
			{k(bindFire) + " / " + k(bindAutoAttack), "fire at the hovered / auto-attack"},
			{"click a weapon tile", "aim, then click the target"},
			{k(bindShields), "shields on / off"},
			{k(bindBack), "as right click; none left: menu"},
		}},
		{keysPlanet, []keyRow{
			{"click", "build; ship: select, later: dialog"},
			{"click the project panel", "build on several squares"},
			{"right click, Esc", "close the picker; end placing"},
			{"click outside, Esc", "close a dialog"},
		}},
		{keysResearch, []keyRow{
			{"drag, arrows", "turn; move along the tree"},
			{"wheel / " + k(bindResCurrent), "zoom / the topic (Select current)"},
			{"click / " + k(bindTreeTable) + " / Ctrl+click", "study / table or tree / queue a chain"},
		}},
		{keysDesign, []keyRow{
			{"click a part", "add it"},
			{"right click a slot", "remove its part"},
			{"click the hull", "next hull"},
			{"F2, click the title", "edit the name"},
			{"Backspace", "erase"},
			{"Enter", "build (shipyard); end the edit"},
			{"S", "save as template"},
		}},
		{keysLists, []keyRow{
			{"Up, Down / PgUp, PgDn", "a line / a page"},
			{"Home", "top"},
			{"click, right click", "go to the planet, ship, line"},
			{"Ctrl, Shift, " + k(bindNavigate) + ", 1-9", "fleet: add, range, send; save / recall"},
			{"F6-F8, F4, Ctrl+F/A, " + k(bindLeaveOrbit), "filter, clear, name, all, leave orbit"},
			{"click outside the log", "close it"},
			{"click a save", "select it; Load or double-click plays"},
			{"Delete", "the selected save, after a confirm"},
			{"click a series", "graph it (stats)"},
		}},
		{keysSpecies, []keyRow{
			{"click a row", "talk to that species"},
			{"Up / Down", "scroll"},
			{"click a line", "say it (negotiation)"},
		}},
		{keysPopups, []keyRow{
			{"Enter, Esc, mouse back", "close (OK)"},
			{"R", "research (discovery)"},
			{"G", "go to the system (exploration)"},
			{"T", "talk (first contact, proposal)"},
			{"A / R", "accept / refuse (proposal)"},
			{"Enter, Y / Esc, N", "yes / no"},
			{"click a star's line", "its system (day's end warning)"},
			{"Space", "nothing: close the popup first"},
			{"any key, click", "skip the intro"},
		}},
	}
}

func (a *app) keyTable() []keySection { return keyTableFor(a.keymap()) }

// keysInput is the overlay's input, without Ebiten: F1 or button (a left
// press in keysButton) opens it; up, it takes the tick (true), closing on
// F1 or close (Esc, back, left click, the button's press included).
func (a *app) keysInput(f1, close, button bool) bool {
	if a.keysUp {
		if f1 || close {
			a.keysUp = false
		}
		return true
	}
	a.keysUp = f1 || button
	return a.keysUp
}

// keysSection is the section of what is up: a popup, else the top screen.
func (a *app) keysSection() string {
	if a.quitting || a.warn != nil || a.ending() || a.discovering() || a.exploring() || a.reporting() || a.contacting() || a.proposing() || a.charging() || a.winning() {
		return keysPopups
	}
	switch s := a.top().(type) {
	case *starmapScreen:
		return keysStarmap
	case *systemScreen:
		return keysSystem
	case *planetScreen:
		if s.confirm != nil {
			return keysPopups
		}
		return keysPlanet
	case *researchScreen:
		return keysResearch
	case *designScreen:
		return keysDesign
	case *slotsScreen:
		if s.confirm != nil {
			return keysPopups
		}
		return keysLists
	case *planetsScreen, *fleetScreen, *logScreen, *statsScreen:
		return keysLists
	case *speciesScreen, *negotiateScreen:
		return keysSpecies
	case *introScreen:
		return keysPopups
	}
	return keysEverywhere
}

// The overlay's layout, native px: two columns from keysX0 and keysX1,
// the keys then the what at keysWhat; sections flow down a column whole.
const (
	keysTop  = 40
	keysX0   = 40
	keysX1   = 660
	keysWhat = 250
)

// keysBot is just above the "?" button; applyLayout keeps it at screenH − 10.
var keysBot = screenH - 10

// drawKeys paints the dimmed backdrop and keyTable over the frame, the
// current section bright, the others dim.
func (a *app) drawKeys(frame *ebiten.Image) {
	vector.FillRect(frame, 0, 0, float32(screenW), float32(screenH), color.RGBA{0, 0, 0, 216}, false)
	lh := bigFace.Size * 1.25
	ui.Print(frame, "Keys   (F1, Esc or a click: close)", bigFace, keysX0, keysTop, footColour)
	cur := a.keysSection()
	x, y := float64(keysX0), keysTop+2*lh
	for _, sec := range a.keyTable() {
		h := float64(len(sec.rows)+1) * lh
		if y+h > float64(keysBot) && x == keysX0 {
			x, y = keysX1, keysTop+2*lh
		}
		title, keys, what := textColour, dim(textColour, 0.6), dim(textColour, 0.6)
		if sec.title == cur {
			title, keys, what = yellow, yellow, footColour
		}
		ui.Print(frame, sec.title, bigFace, x, y, title)
		y += lh
		for _, r := range sec.rows {
			ui.Print(frame, r.keys, bigFace, x+12, y, keys)
			ui.Print(frame, r.what, bigFace, x+keysWhat, y, what)
			y += lh
		}
		y += lh / 2
	}
}
