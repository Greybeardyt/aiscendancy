package main

import "testing"

func TestAppIcons(t *testing.T) {
	ims := appIcons()
	want := []int{16, 32, 48, 64, 256}
	if len(ims) != len(want) {
		t.Fatalf("%d icons, want %d", len(ims), len(want))
	}
	for k, im := range ims {
		b := im.Bounds()
		if b.Dx() != want[k] || b.Dy() != want[k] {
			t.Errorf("icon %d is %v, want %d px square", k, b, want[k])
		}
		if _, _, _, a := im.At(b.Min.X, b.Min.Y).RGBA(); a != 0 {
			t.Errorf("icon %d: the corner is not transparent (alpha %d)", k, a)
		}
	}
}
