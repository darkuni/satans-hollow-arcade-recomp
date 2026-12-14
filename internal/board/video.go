package board

// decode pre-decodes the background tiles (8x8, 4 bits: two planes from
// each half of the ROMs, two bits a pixel) and the 32x32 sprites (each row
// a nibble a pixel, pixel pairs taken from the four ROM quarters in turn).
func (b *Board) decode() {
	g := b.roms.GFX1
	half := len(g) / 2
	for t := 0; t < 512; t++ {
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				// planes {half+0, half+1, 0, 1}; x step 2 bits, y step 16 bits
				off := t*128 + y*16 + x*2
				bit := func(base, o int) byte { return g[base+o/8] >> (7 - o%8) & 1 }
				v := bit(half, off)<<3 | bit(half, off+1)<<2 | bit(0, off)<<1 | bit(0, off+1)
				b.tiles[t][y*8+x] = v
			}
		}
	}
	s := b.roms.GFX2
	q := len(s) / 4
	for n := 0; n < 64; n++ {
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				k := x / 8           // byte within the quarter's row
				quarter := x % 8 / 2 // which ROM quarter
				hi := x%2 == 0
				v := s[quarter*q+n*128+y*4+k]
				if hi {
					v >>= 4
				}
				b.spr[n][y*32+x] = v & 15
			}
		}
	}
}

// tileHUD draws tile word d at (tx, ty) into the tile picture, its
// background (the pen in its corner) black.
func (b *Board) tileHUD(t *[W * H]byte, tx, ty, d int) {
	g := &b.tiles[d&0x1ff]
	bg := g[0]
	col := byte(d>>11&3) << 4
	fx, fy := d&0x200 != 0, d&0x400 != 0
	for y := 0; y < 16; y++ {
		gy := y / 2
		if fy {
			gy = 7 - gy
		}
		for x := 0; x < 16; x++ {
			gx := x / 2
			if fx {
				gx = 7 - gx
			}
			v := g[gy*8+gx]
			p := (ty*16+y)*W + tx*16 + x
			if v == bg {
				t[p] = 0xff
			} else {
				t[p] = col | v
			}
		}
	}
}

// render draws the frame (MAME screen_update_mcr with the 91399 sprites).
func (b *Board) render() {
	var pri [W * H]byte
	f := &b.Frame
	t := &b.Tiles
	for ty := 0; ty < 30; ty++ {
		for tx := 0; tx < 32; tx++ {
			i := (ty*32 + tx) * 2
			d := int(b.VRAM[i]) | int(b.VRAM[i+1])<<8
			hidden := b.HideHUD != nil && b.HideHUD(29-ty, tx)
			if hidden {
				// the read-out moves to a side bar: the scenery at the
				// left edge of the same row fills its place
				j := (28*32 + tx) * 2
				d0 := d
				d = int(b.VRAM[j]) | int(b.VRAM[j+1])<<8
				b.tileHUD(t, tx, ty, d0)
			}
			code := d & 0x1ff
			col := byte(d>>11&3) << 4
			cat := byte(d>>14&3) << 4
			fx, fy := d&0x200 != 0, d&0x400 != 0
			g := &b.tiles[code]
			for y := 0; y < 16; y++ {
				gy := y / 2
				if fy {
					gy = 7 - gy
				}
				row := (ty*16 + y) * W
				for x := 0; x < 16; x++ {
					gx := x / 2
					if fx {
						gx = 7 - gx
					}
					p := row + tx*16 + x
					v := g[gy*8+gx]
					f[p] = col | v
					pri[p] = cat
					if !hidden {
						if v == 0 {
							t[p] = 0xff
						} else {
							t[p] = col | v
						}
					}
				}
			}
		}
	}
	for offs := 0; offs < len(b.SprRAM); offs += 4 {
		code := int(b.SprRAM[offs+1] & 0x3f)
		hflip := 0
		if b.SprRAM[offs+1]&0x40 != 0 {
			hflip = 31
		}
		vflip := 0
		if b.SprRAM[offs+1]&0x80 != 0 {
			vflip = 31
		}
		sx := (int(b.SprRAM[offs+2]) - 4) * 2 & 0x1ff
		sy := (240 - int(b.SprRAM[offs])) * 2 & 0x1ff
		g := &b.spr[code]
		for y := 0; y < 32; y++ {
			py := (sy + y) & 0x1ff
			if py >= H {
				continue
			}
			src := g[(y^vflip)*32:]
			for x := 0; x < 32; x++ {
				px := (sx + x) & 0x1ff
				p := py*W + px
				pix := pri[p] | src[x^hflip]
				pri[p] = pix
				if pix&7 != 0 {
					f[p] = pix
				}
			}
		}
	}
}
