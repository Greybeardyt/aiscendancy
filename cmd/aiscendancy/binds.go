package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Key bindings, with defaults in a left-hand cluster around WASD:
//
//	C  planets (colonies)
//	W  ships (warships)
//	R  research
//	S  species
//	A  galaxy map (atlas); on the starmap, the last system
//
// To free R and A, reset camera moved to Y and Auto to V. Select current
// on the research tree moved to B (it was R). 1–9 stay fleet groups and
// cannot be bound. Bindings live in aiscendancy.json under "keys",
// edited in Settings → Controls.

type bindID int

const bindNone bindID = -1

const (
	bindPlanets bindID = iota
	bindShips
	bindResearch
	bindSpecies
	bindGalaxy
	bindEndDay
	bindBack
	bindLog
	bindStats
	bindHelp
	bindSettings
	bindMusic
	bindQuickSave
	bindQuickLoad
	bindFullscreen
	bindScreenshot
	bindNavigate
	bindCancelOrder
	bindAuto
	bindFire
	bindShields
	bindGrid
	bindElevation
	bindResetCam
	bindLanes
	bindQueue
	bindQueueLeft
	bindQueueRight
	bindTreeTable
	bindResCurrent
	bindAutoAttack
	bindLeaveOrbit
	numBinds
)

const (
	ctxGlobal = 1 << iota
	ctxSystem
	ctxStarmap
	ctxResearch
	ctxLists
)

type bindInfo struct {
	name, label string
	ctx         int
}

var bindMeta = [numBinds]bindInfo{
	bindPlanets:     {"planets", "Planets", ctxGlobal},
	bindShips:       {"ships", "Ships", ctxGlobal},
	bindResearch:    {"research", "Research", ctxGlobal},
	bindSpecies:     {"species", "Species", ctxGlobal},
	bindGalaxy:      {"galaxy", "Galaxy map", ctxGlobal},
	bindEndDay:      {"end-day", "End the day", ctxGlobal},
	bindBack:        {"back", "Back / cancel", ctxGlobal},
	bindLog:         {"log", "Log", ctxGlobal},
	bindStats:       {"stats", "Stats", ctxGlobal},
	bindHelp:        {"help", "Key help", ctxGlobal},
	bindSettings:    {"settings", "Settings", ctxGlobal},
	bindMusic:       {"music", "Music on / off", ctxGlobal},
	bindQuickSave:   {"quick-save", "Quick save", ctxGlobal},
	bindQuickLoad:   {"quick-load", "Quick load", ctxGlobal},
	bindFullscreen:  {"fullscreen", "Fullscreen", ctxGlobal},
	bindScreenshot:  {"screenshot", "Screenshot", ctxGlobal},
	bindNavigate:    {"navigate", "Navigate", ctxSystem | ctxLists},
	bindCancelOrder: {"cancel-order", "Cancel order", ctxSystem | ctxLists},
	bindAuto:        {"auto", "Auto (ordered ships)", ctxSystem},
	bindFire:        {"fire", "Fire", ctxSystem},
	bindShields:     {"shields", "Shields on / off", ctxSystem},
	bindGrid:        {"grid", "Grid", ctxSystem},
	bindElevation:   {"elevation", "Elevation lines", ctxSystem},
	bindResetCam:    {"reset-camera", "Reset camera", ctxSystem | ctxStarmap},
	bindLanes:       {"lanes", "Lanes on / off", ctxStarmap},
	bindQueue:       {"queue", "Queue research", ctxResearch},
	bindQueueLeft:   {"queue-left", "Queue: earlier", ctxResearch},
	bindQueueRight:  {"queue-right", "Queue: later", ctxResearch},
	bindTreeTable:   {"tree-table", "Research table / tree", ctxResearch},
	bindResCurrent:  {"research-current", "Select current topic", ctxResearch},
	bindAutoAttack:  {"auto-attack", "Auto-attack on / off", ctxSystem},
	bindLeaveOrbit:  {"leave-orbit", "Leave orbit", ctxSystem | ctxLists},
}

type keymap [numBinds]ebiten.Key

func defaultKeymap() keymap {
	return keymap{
		bindPlanets:     ebiten.KeyC,
		bindShips:       ebiten.KeyW,
		bindResearch:    ebiten.KeyR,
		bindSpecies:     ebiten.KeyS,
		bindGalaxy:      ebiten.KeyA,
		bindEndDay:      ebiten.KeySpace,
		bindBack:        ebiten.KeyEscape,
		bindLog:         ebiten.KeyTab,
		bindStats:       ebiten.KeyH,
		bindHelp:        ebiten.KeyF1,
		bindSettings:    ebiten.KeyF2,
		bindMusic:       ebiten.KeyF3,
		bindQuickSave:   ebiten.KeyF5,
		bindQuickLoad:   ebiten.KeyF9,
		bindFullscreen:  ebiten.KeyF11,
		bindScreenshot:  ebiten.KeyF12,
		bindNavigate:    ebiten.KeyN,
		bindCancelOrder: ebiten.KeyX,
		bindAuto:        ebiten.KeyV,
		bindFire:        ebiten.KeyF,
		bindShields:     ebiten.KeyD,
		bindGrid:        ebiten.KeyG,
		bindElevation:   ebiten.KeyE,
		bindResetCam:    ebiten.KeyY,
		bindLanes:       ebiten.KeyL,
		bindQueue:       ebiten.KeyQ,
		bindQueueLeft:   ebiten.KeyLeftBracket,
		bindQueueRight:  ebiten.KeyRightBracket,
		bindTreeTable:   ebiten.KeyT,
		bindResCurrent:  ebiten.KeyB,
		bindAutoAttack:  ebiten.KeyK,
		bindLeaveOrbit:  ebiten.KeyL,
	}
}

func (a *app) keymap() keymap {
	if a == nil || !a.bindSet {
		return defaultKeymap()
	}
	return a.bind
}

func (a *app) keyOf(id bindID) ebiten.Key { return a.keymap()[id] }

// bindDown is id's key just pressed, never while Ctrl is held: the
// bindings are plain keys, and Ctrl+A (select all), Ctrl+1..9 and
// Ctrl+click are the modifier's.
func (a *app) bindDown(id bindID) bool { return keyJustPressed(a.keyOf(id)) && !ctrlDown() }

func (a *app) bindHeld(id bindID) bool { return keyPressed(a.keyOf(id)) }

func (a *app) keyLabel(id bindID) string { return keyLabel(a.keyOf(id)) }

func bindOverlap(a, b bindID) bool {
	if a < 0 || b < 0 || a >= numBinds || b >= numBinds {
		return false
	}
	ca, cb := bindMeta[a].ctx, bindMeta[b].ctx
	if ca&ctxGlobal != 0 || cb&ctxGlobal != 0 {
		return true
	}
	return ca&cb != 0
}

func reservedKey(k ebiten.Key) bool {
	switch k {
	case ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5,
		ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9,
		ebiten.KeyNumpad1, ebiten.KeyNumpad2, ebiten.KeyNumpad3, ebiten.KeyNumpad4, ebiten.KeyNumpad5,
		ebiten.KeyNumpad6, ebiten.KeyNumpad7, ebiten.KeyNumpad8, ebiten.KeyNumpad9:
		return true
	}
	return false
}

func modifierKey(k ebiten.Key) bool {
	switch k {
	case ebiten.KeyShift, ebiten.KeyShiftLeft, ebiten.KeyShiftRight,
		ebiten.KeyControl, ebiten.KeyControlLeft, ebiten.KeyControlRight,
		ebiten.KeyAlt, ebiten.KeyAltLeft, ebiten.KeyAltRight,
		ebiten.KeyMeta, ebiten.KeyMetaLeft, ebiten.KeyMetaRight:
		return true
	}
	return false
}

// setBind assigns k to id. If another overlapping action already uses k,
// the two swap. 1–9 (fleet groups) and modifiers-only are refused.
func (a *app) setBind(id bindID, k ebiten.Key) (swapped bindID, err error) {
	if id < 0 || id >= numBinds {
		return bindNone, fmt.Errorf("no such action")
	}
	if modifierKey(k) {
		return bindNone, fmt.Errorf("that is a modifier key")
	}
	if reservedKey(k) {
		return bindNone, fmt.Errorf("1–9 are fleet groups")
	}
	km := a.keymap()
	old := km[id]
	if old == k {
		a.bind, a.bindSet = km, true
		return bindNone, nil
	}
	swapped = bindNone
	for i := bindID(0); i < numBinds; i++ {
		if i != id && km[i] == k && bindOverlap(id, i) {
			km[i] = old
			swapped = i
			break
		}
	}
	km[id] = k
	a.bind, a.bindSet = km, true
	return swapped, nil
}

func (a *app) resetBinds() {
	a.bind, a.bindSet = defaultKeymap(), true
}

func (km keymap) fileMap() map[string]string {
	m := make(map[string]string, numBinds)
	for i := bindID(0); i < numBinds; i++ {
		m[bindMeta[i].name] = keyFileName(km[i])
	}
	return m
}

func (km keymap) conflict(id bindID) bool {
	k := km[id]
	for i := bindID(0); i < numBinds; i++ {
		if i != id && km[i] == k && bindOverlap(id, i) {
			return true
		}
	}
	return false
}

func loadKeymap(path string) (keymap, error) {
	km := defaultKeymap()
	if path == "" {
		return km, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return km, nil
	}
	if err != nil {
		return km, err
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(b, &root); err != nil {
		return km, fmt.Errorf("%s: %v", path, err)
	}
	raw, ok := root["keys"]
	if !ok {
		return km, nil
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return km, fmt.Errorf("%s: keys: %v", path, err)
	}
	byName := map[string]bindID{}
	for i := bindID(0); i < numBinds; i++ {
		byName[bindMeta[i].name] = i
	}
	for name, vs := range m {
		id, ok := byName[name]
		if !ok {
			continue
		}
		k, ok := parseKeyName(vs)
		if !ok || reservedKey(k) || modifierKey(k) {
			continue
		}
		km[id] = k
	}
	return km, nil
}

func parseKeyName(s string) (ebiten.Key, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	switch strings.ToLower(s) {
	case "esc":
		s = "Escape"
	case "[":
		s = "LeftBracket"
	case "]":
		s = "RightBracket"
	case "return":
		s = "Enter"
	}
	var k ebiten.Key
	if err := k.UnmarshalText([]byte(s)); err != nil {
		return 0, false
	}
	return k, true
}

func keyFileName(k ebiten.Key) string {
	switch k {
	case ebiten.KeyLeftBracket:
		return "["
	case ebiten.KeyRightBracket:
		return "]"
	}
	if s := keyLabel(k); s != "" && s != k.String() {
		if _, ok := parseKeyName(s); ok {
			return s
		}
	}
	return k.String()
}

func keyLabel(k ebiten.Key) string {
	switch k {
	case ebiten.KeyEscape:
		return "Esc"
	case ebiten.KeyLeftBracket:
		return "["
	case ebiten.KeyRightBracket:
		return "]"
	case ebiten.KeyDigit0:
		return "0"
	case ebiten.KeyDigit1:
		return "1"
	case ebiten.KeyDigit2:
		return "2"
	case ebiten.KeyDigit3:
		return "3"
	case ebiten.KeyDigit4:
		return "4"
	case ebiten.KeyDigit5:
		return "5"
	case ebiten.KeyDigit6:
		return "6"
	case ebiten.KeyDigit7:
		return "7"
	case ebiten.KeyDigit8:
		return "8"
	case ebiten.KeyDigit9:
		return "9"
	}
	return k.String()
}

// justPressedKeys is the keys pressed this tick, behind a seam for tests.
var justPressedKeys = func() []ebiten.Key {
	return inpututil.AppendJustPressedKeys(nil)
}
