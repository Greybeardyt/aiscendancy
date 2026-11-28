package main

import (
	"strings"
	"testing"

	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// Every species gets a short Focus category from its special ability,
// not a restatement of AbilityText, and the line still fits the facts box.
func TestSpeciesFocus(t *testing.T) {
	for sp := range game.NumSpecies {
		in := sp.Info()
		got := speciesFocus(in)
		if !strings.HasPrefix(got, "Focus: ") {
			t.Errorf("%s: %q does not start with Focus:", in.Name, got)
		}
		label := strings.TrimPrefix(got, "Focus: ")
		if label == "" || label == in.AbilityText {
			t.Errorf("%s: unmapped or restated ability %s (%q) -> %q", in.Name, in.Ability, in.AbilityText, got)
		}
		if strings.Contains(label, ":") {
			t.Errorf("%s: Focus should be the category only, got %q", in.Name, got)
		}
		if words := strings.Fields(label); len(words) == 0 || len(words) > 3 {
			t.Errorf("%s: Focus label %q should be 1-3 words", in.Name, label)
		}
	}
}

func TestNewGameFactsIncludeFocus(t *testing.T) {
	for sp := range game.NumSpecies {
		in := sp.Info()
		lines, playFrom := ngFactsFitParts(in)
		joined := strings.Join(lines, "\n")
		if !strings.Contains(joined, "Focus: ") {
			t.Errorf("%s: no Focus line in %q", in.Name, joined)
		}
		if !strings.Contains(joined, "Ability:") {
			t.Errorf("%s: Ability line dropped", in.Name)
		}
		if playFrom <= 0 || playFrom >= len(lines) {
			t.Errorf("%s: playFrom %d, lines %d", in.Name, playFrom, len(lines))
		} else if !strings.HasPrefix(lines[playFrom], "Ability:") {
			t.Errorf("%s: gameplay should start at Ability, got %q", in.Name, lines[playFrom])
		}
		for _, l := range lines {
			if w := ui.Width(l, smallFace); w > ngDescX1-ngDescX0 {
				t.Errorf("%s: %q is %.0f px wide", in.Name, l, w)
			}
		}
	}
}
