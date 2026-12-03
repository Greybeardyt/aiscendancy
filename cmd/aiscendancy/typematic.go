package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Typematic repeat for text fields, in ticks at 60 per second: 400ms
// before the first repeat, then about 33ms between characters, as a
// usual OS key repeat.
const (
	keyRepeatDelay = 24
	keyRepeatRate  = 2
)

// keyRepeat reports a typematic fire from held, the ticks the key has
// been down (inpututil.KeyPressDuration): once on the press (held == 1),
// then after keyRepeatDelay further ticks, then every keyRepeatRate.
func keyRepeat(held int) bool {
	switch {
	case held <= 0:
		return false
	case held == 1:
		return true
	case held < keyRepeatDelay+1:
		return false
	}
	return (held-(keyRepeatDelay+1))%keyRepeatRate == 0
}

// keyRepeating is keyRepeat of k's current hold.
func keyRepeating(k ebiten.Key) bool {
	return keyRepeat(inpututil.KeyPressDuration(k))
}
