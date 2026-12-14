// Package video turns the board's 256x256 frame into the pictures the player
// sees: the original upright (portrait) screen or the widescreen layout.
package video

import (
	"image"
	"image/color"
)

// Upright picture: the board's 512x480 turned 90 degrees (MAME ROT90) and
// halved, so 240 wide and 256 tall, each pixel the average of four.
const (
	ScreenW = 240
	ScreenH = 256
	boardW  = 512
	boardH  = 480
)

// Upright converts a board frame (palette indices) into the upright picture.
func Upright(dst *image.RGBA, frame []byte, pal *[256]color.RGBA) {
	for oy := 0; oy < ScreenH; oy++ {
		do := oy * dst.Stride
		for ox := 0; ox < ScreenW; ox++ {
			// upright (ux, uy) is board (x = uy, y = boardH-1-ux)
			var r, g, b int
			for k := 0; k < 4; k++ {
				ux, uy := ox*2+k&1, oy*2+k>>1
				c := pal[frame[(boardH-1-ux)*boardW+uy]]
				r += int(c.R)
				g += int(c.G)
				b += int(c.B)
			}
			dst.Pix[do], dst.Pix[do+1], dst.Pix[do+2], dst.Pix[do+3] = uint8(r/4), uint8(g/4), uint8(b/4), 255
			do += 4
		}
	}
}

// Widescreen layout: the whole 240x256 upright picture sits in the middle
// of a 456x256 (16:9) canvas, without the read-outs the cabinet draws into
// the scenery; those move into the two 108 pixel side bars.
const (
	LandW    = 456
	LandH    = 256
	SideW    = 108
	FieldTop = 0
	FieldH   = 256
	FieldY   = 0
	RightX   = SideW + ScreenW

	LeftStatsY  = 62 // where the stats panels start
	RightStatsY = 6
)

type Rect struct{ X, Y, W, H int }

// HUD pieces of the upright picture (8x8 cells: see HUDCell).
var (
	HudScore  = Rect{24, 8, 80, 32}  // 1ST, the score, HISCORE and the high score
	HudShield = Rect{16, 232, 72, 8} // SHIELD n
)

// HUDCell reports whether an 8x8 cell of the upright picture belongs to a
// read-out that the widescreen layout moves to a side bar.
func HUDCell(cx, cy int) bool {
	switch {
	case cy >= 1 && cy <= 4:
		return cx >= 3 && cx <= 12
	case cy == 29:
		return cx >= 2 && cx <= 10
	}
	return false
}

// Blit copies src rectangle r to (dx, dy) in dst.
func Blit(dst, src *image.RGBA, r Rect, dx, dy int) {
	for y := 0; y < r.H; y++ {
		so := src.PixOffset(r.X, r.Y+y)
		do := dst.PixOffset(dx, dy+y)
		copy(dst.Pix[do:do+r.W*4], src.Pix[so:so+r.W*4])
	}
}

// Fill paints a rectangle.
func Fill(dst *image.RGBA, r Rect, c color.RGBA) {
	for y := r.Y; y < r.Y+r.H; y++ {
		o := dst.PixOffset(r.X, y)
		for x := 0; x < r.W; x++ {
			dst.Pix[o+4*x], dst.Pix[o+4*x+1], dst.Pix[o+4*x+2], dst.Pix[o+4*x+3] = c.R, c.G, c.B, c.A
		}
	}
}

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{40, 60, 40, 255}
)

// clipBlit copies src rectangle r to (dx, dy), keeping it inside x0 .. x1-1.
func clipBlit(dst, src *image.RGBA, r Rect, dx, dy, x0, x1 int) {
	if dx < x0 {
		r.X += x0 - dx
		r.W -= x0 - dx
		dx = x0
	}
	if dx+r.W > x1 {
		r.W = x1 - dx
	}
	if r.W > 0 {
		Blit(dst, src, r, dx, dy)
	}
}

// Landscape builds the widescreen picture from the upright one. hud is the
// upright picture of the tile layer with the read-outs on black.
func Landscape(dst, up, hud *image.RGBA) {
	Fill(dst, Rect{0, 0, LandW, LandH}, black)
	Blit(dst, up, Rect{0, FieldTop, ScreenW, FieldH}, SideW, FieldY)
	l := func(r Rect, x, y int) { clipBlit(dst, hud, r, x, y, 0, SideW-2) }
	l(HudScore, 14, 6)
	l(HudShield, 18, 44)
	for y := 0; y < LandH; y++ {
		dst.SetRGBA(SideW-1, y, divider)
		dst.SetRGBA(RightX, y, divider)
	}
}
