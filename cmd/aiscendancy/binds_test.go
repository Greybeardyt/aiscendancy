package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestDefaultKeymapCluster(t *testing.T) {
	km := defaultKeymap()
	want := map[bindID]ebiten.Key{
		bindPlanets:    ebiten.KeyC,
		bindShips:      ebiten.KeyW,
		bindResearch:   ebiten.KeyR,
		bindSpecies:    ebiten.KeyS,
		bindGalaxy:     ebiten.KeyA,
		bindAuto:       ebiten.KeyV,
		bindResetCam:   ebiten.KeyY,
		bindResCurrent: ebiten.KeyB,
	}
	for id, k := range want {
		if km[id] != k {
			t.Errorf("%s: %s, want %s", bindMeta[id].name, keyLabel(km[id]), keyLabel(k))
		}
	}
}

func TestSetBindSwapAndReserved(t *testing.T) {
	a := &app{}
	sw, err := a.setBind(bindPlanets, ebiten.KeyW)
	if err != nil || sw != bindShips || a.keyOf(bindPlanets) != ebiten.KeyW || a.keyOf(bindShips) != ebiten.KeyC {
		t.Fatalf("swap: swapped %v err %v planets %s ships %s", sw, err, a.keyLabel(bindPlanets), a.keyLabel(bindShips))
	}
	sw, err = a.setBind(bindPlanets, ebiten.Key1)
	if err == nil || sw != bindNone || a.keyOf(bindPlanets) != ebiten.KeyW {
		t.Fatalf("reserved: swapped %v err %v key %s", sw, err, a.keyLabel(bindPlanets))
	}
	a.resetBinds()
	if _, err := a.setBind(bindFire, ebiten.KeyQ); err != nil {
		t.Fatal(err)
	}
	if a.keyOf(bindQueue) != ebiten.KeyQ || a.keyOf(bindFire) != ebiten.KeyQ {
		t.Fatalf("non-overlapping share: fire %s queue %s", a.keyLabel(bindFire), a.keyLabel(bindQueue))
	}
}

func TestKeymapFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "aiscendancy.json")
	a := &app{}
	a.resetBinds()
	if _, err := a.setBind(bindPlanets, ebiten.KeyZ); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(map[string]any{"volume": 0.5, "keys": a.keymap().fileMap()}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadKeymap(p)
	if err != nil || got[bindPlanets] != ebiten.KeyZ || got[bindShips] != ebiten.KeyW {
		t.Fatalf("load: %v planets %s ships %s", err, keyLabel(got[bindPlanets]), keyLabel(got[bindShips]))
	}
	cl, file, _, _, _, _ := configFlags()
	if err := parseConfig(cl, file, "c", strings.NewReader(string(raw))); err != nil {
		t.Fatalf("parseConfig with keys: %v", err)
	}
}

func TestControlsRebind(t *testing.T) {
	savedJust := justPressedKeys
	savedDown := keyJustPressed
	t.Cleanup(func() {
		justPressedKeys = savedJust
		keyJustPressed = savedDown
	})
	a := &app{}
	a.openSettings()
	a.setUp.tab = setTabControls
	list := ctrlList()
	x := float64(list.X0 + 20)
	y := float64(list.Y0 + ctrlRowH + ctrlRowH/2)
	a.controlsInput(true, x, y, 0)
	if a.setUp.listen != bindPlanets {
		t.Fatalf("click: listen %v, want planets", a.setUp.listen)
	}
	justPressedKeys = func() []ebiten.Key { return []ebiten.Key{ebiten.KeyZ} }
	keyJustPressed = func(ebiten.Key) bool { return false }
	a.controlsListen()
	if a.setUp.listen != bindNone || a.keyOf(bindPlanets) != ebiten.KeyZ {
		t.Fatalf("after Z: listen %v key %s", a.setUp.listen, a.keyLabel(bindPlanets))
	}
	a.setUp.listen = bindShips
	justPressedKeys = func() []ebiten.Key { return nil }
	keyJustPressed = func(k ebiten.Key) bool { return k == ebiten.KeyEscape }
	a.controlsListen()
	if a.setUp.listen != bindNone || a.keyOf(bindShips) != ebiten.KeyW {
		t.Fatalf("esc: listen %v ships %s", a.setUp.listen, a.keyLabel(bindShips))
	}
	a.resetBinds()
	if a.keyOf(bindPlanets) != ebiten.KeyC {
		t.Fatalf("defaults: planets %s", a.keyLabel(bindPlanets))
	}
}

func TestSettingsCancelRestoresBinds(t *testing.T) {
	a := &app{}
	a.resetBinds()
	a.openSettings()
	if _, err := a.setBind(bindPlanets, ebiten.KeyZ); err != nil {
		t.Fatal(err)
	}
	a.closeSettings(false)
	if a.keyOf(bindPlanets) != ebiten.KeyC {
		t.Fatalf("cancel: planets %s, want C", a.keyLabel(bindPlanets))
	}
}
