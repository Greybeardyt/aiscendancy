package main

import (
	"image"
	"image/color"
	"testing"
)

func TestTitleHD(t *testing.T) {
	im, err := titleHD()
	if err != nil {
		t.Fatal(err)
	}
	if b := im.Bounds(); b.Dx()*9 != b.Dy()*16 {
		t.Errorf("HD art %v is not 16:9", b)
	}
	// Cover: 16:9 on the 4:3 canvas fills the height, crops the sides evenly.
	op := coverOp(2048, 1152, 1280, 960)
	x0, y0 := op.GeoM.Apply(0, 0)
	x1, y1 := op.GeoM.Apply(2048, 1152)
	if y0 != 0 || y1 != 960 || x0 > 0 || x1 < 1280 || int(-x0) != int(x1-1280) {
		t.Errorf("cover maps to (%v,%v)-(%v,%v)", x0, y0, x1, y1)
	}
	// The lettering key keeps the title's mauves, drops the sky and the head.
	for c, want := range map[color.RGBA]bool{
		{157, 109, 99, 255}: true, {176, 132, 123, 255}: true,
		{254, 177, 96, 255}: false, {243, 170, 92, 255}: false, {147, 102, 55, 255}: false,
	} {
		if lettering(c) != want {
			t.Errorf("lettering(%v) = %v", c, !want)
		}
	}
	// A picture with one mauve block in the title rect: the overlay has ink
	// there and none in a far corner.
	pic := image.NewRGBA(image.Rect(0, 0, 640, 480))
	for y := range 480 {
		for x := range 640 {
			pic.Set(x, y, color.RGBA{254, 177, 96, 255})
		}
	}
	for y := 150; y < 170; y++ {
		for x := 200; x < 220; x++ {
			pic.Set(x, y, color.RGBA{157, 109, 99, 255})
		}
	}
	ov := openTitle(pic)
	cx, cy := (210-openTitleRect.Min.X)*titleUp, (160-openTitleRect.Min.Y)*titleUp
	if _, _, _, a := ov.At(cx, cy).RGBA(); a < 0xf000 {
		t.Errorf("no ink in the block: alpha %x", a)
	}
	if _, _, _, a := ov.At(ov.Bounds().Max.X-1, ov.Bounds().Max.Y-1).RGBA(); a != 0 {
		t.Errorf("ink in the corner: alpha %x", a)
	}
}
