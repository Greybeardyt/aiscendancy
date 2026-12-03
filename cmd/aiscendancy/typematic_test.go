package main

import "testing"

// Holding a key fires once at the press, waits ~400ms (24 ticks), then
// repeats every 2 ticks (~33ms).
func TestKeyRepeat(t *testing.T) {
	if keyRepeat(0) || keyRepeat(-1) {
		t.Fatal("a released key fired")
	}
	if !keyRepeat(1) {
		t.Fatal("the press did not fire")
	}
	for held := 2; held < keyRepeatDelay+1; held++ {
		if keyRepeat(held) {
			t.Fatalf("fired at tick %d, during the delay", held)
		}
	}
	if !keyRepeat(keyRepeatDelay + 1) {
		t.Fatal("no first repeat after the delay")
	}
	if keyRepeat(keyRepeatDelay + 2) {
		t.Fatal("a repeat in the gap")
	}
	if !keyRepeat(keyRepeatDelay + 1 + keyRepeatRate) {
		t.Fatal("no second repeat")
	}
	// A long hold: only the press, then every rate ticks after the delay.
	var n int
	for held := 1; held <= 1+keyRepeatDelay+10*keyRepeatRate; held++ {
		if keyRepeat(held) {
			n++
		}
	}
	if want := 1 + 11; n != want { // the press plus 11 repeats (0..10)
		t.Errorf("fired %d times, want %d", n, want)
	}
}
