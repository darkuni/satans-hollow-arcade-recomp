// Package board is the Satan's Hollow PCB set (Bally Midway MCR: 90010 CPU
// board, 91399 video gen, SSIO sound board): a Z80 at 2.5 MHz with a Z80
// CTC, a 32x30 tilemap of 16x16 tiles that also holds the palette, 128
// 32x32 sprites, battery RAM, and the SSIO (its own Z80 and two
// AY-3-8910s). Memory map, video and sound follow MAME's mcr driver.
package board

import (
	"image/color"

	"github.com/darkuni/satans-hollow-arcade-recomp/internal/assets"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/ay8910"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/z80"
)

// Input bits (active low).
const (
	Coin1   = 0x01 // IP0
	Coin2   = 0x02
	Start1  = 0x04
	Start2  = 0x08
	Tilt    = 0x20
	Service = 0x80
	Left    = 0x01 // IP1
	Right   = 0x02
	Shield  = 0x04 // button 2
	Fire    = 0x08 // button 1
)

// Timing: 19.968 MHz / 8 for the main CPU; the picture is 512x480 at 30
// frames (60 fields) a second. The SSIO's Z80 and AY-8910s run at 2 MHz.
const (
	CPUClock   = 2496000
	SoundClock = 2000000
	Lines      = 480
	mainLine   = CPUClock / 30 / Lines // 173 clocks a line
	sndLine    = SoundClock / 30 / Lines
	W, H       = 512, 480
)


// Board is the whole machine.
type Board struct {
	cpu, snd *z80.CPU
	roms     *assets.ROMs
	mbus     mainBus
	sbus     soundBus
	ctc      ctc

	NVRAM  [0x800]byte // $c000, battery backed
	SprRAM [0x200]byte // $e000
	VRAM   [0x800]byte // $e800: 32x30 tiles, 2 bytes each; the palette at $f80
	SndRAM [0x400]byte
	pal    [64]color.RGBA

	// Inputs, active low (IP0, IP1, IP3 = the DIP bank at B3).
	IP0, IP1, IP3 byte
	// NVDirty is set when the battery RAM changes.
	NVDirty bool

	toSnd  [4]byte
	status byte
	cnt    int // the SSIO's 14024 counter
	sint   int // clocks to the next 14024 step
	duty   [2][3]byte
	mute   bool
	volLUT [16]float64

	AY                [2]*ay8910.Chip
	Rate              int64
	sum, sumN         float64
	acc               int64
	hp, hpPrev        float64
	lp1, lp2          float64
	samples           []float32
	line, field       int
	tiles             [512][64]byte
	spr               [64][1024]byte
	mainDebt, sndDebt int
	ayFrac            int

	// Frame is the last picture, 512x480, palette indices (0-63).
	Frame [W * H]byte
	// Tiles is the tile layer alone.
	Tiles [W * H]byte

	// HideHUD, if set, leaves those tiles (upright column, row) out of
	// Frame: the widescreen layout moves those read-outs to its side bars.
	HideHUD func(cx, cy int) bool

	Frames  uint64
	OnWrite func(addr uint16, v byte)
	OnPC    func(pc uint16)
	watch   [0x10000]bool
}

// Watch registers main CPU addresses for OnPC.
func (b *Board) Watch(addrs ...uint16) {
	for _, a := range addrs {
		b.watch[a] = true
	}
}

type mainBus struct{ b *Board }
type soundBus struct{ b *Board }

// New builds the board and powers it on.
func New(r *assets.ROMs) *Board {
	b := &Board{roms: r, IP0: 0xff, IP1: 0xff, IP3: DefaultDSW}
	b.mbus.b, b.sbus.b = b, b
	b.cpu = &z80.CPU{Bus: &b.mbus}
	b.cpu.OnRETI = b.ctc.reti
	b.snd = &z80.CPU{Bus: &b.sbus}
	b.AY[0], b.AY[1] = ay8910.New(), ay8910.New()
	for i := range b.NVRAM {
		b.NVRAM[i] = 0xff // MAME: DEFAULT_ALL_1
	}
	b.AY[0].PortAWrite = func(v byte) { b.duty[0][0], b.duty[0][1] = v&15, v>>4 }
	b.AY[0].PortBWrite = func(v byte) { b.duty[0][2] = v & 15 }
	b.AY[1].PortAWrite = func(v byte) { b.duty[1][0], b.duty[1][1] = v&15, v>>4 }
	b.AY[1].PortBWrite = func(v byte) { b.duty[1][2] = v & 15; b.mute = v&0x80 != 0 }
	b.volumes()
	b.decode()
	b.Reset()
	return b
}

// volumes builds the SSIO's duty-cycle volume table from its PROM (MAME
// compute_ay8910_modulation).
func (b *Board) volumes() {
	p := b.roms.PROM
	for v := 0; v < 16; v++ {
		remaining := v
		prev := 1
		clk := 0
		for clk = 0; clk < 160 && remaining > 0; clk++ {
			cur := int(p[clk/8] & (0x80 >> (clk % 8)))
			if cur == 0 && prev != 0 {
				remaining--
			}
			prev = cur
		}
		b.volLUT[15-v] = float64(clk) / 160
	}
}

// Reset is the cabinet's reset.
func (b *Board) Reset() {
	b.cpu.Reset()
	b.cpu.IM = 0
	b.snd.Reset()
	b.ctc.reset()
	b.toSnd = [4]byte{}
	b.status = 0
	b.cnt = 0
	b.line, b.field = 0, 0
}

// Read is a debug read of the main CPU's memory.
func (b *Board) Read(a uint16) byte { return b.mbus.Read(a) }

// CPU exposes the main Z80.
func (b *Board) CPU() *z80.CPU { return b.cpu }

// PC is the main CPU's program counter.
func (b *Board) PC() uint16 { return b.cpu.PC }

func (m *mainBus) Read(a uint16) byte {
	b := m.b
	switch {
	case a < 0xc000:
		return b.roms.Main[a]
	case a < 0xe000:
		return b.NVRAM[a&0x7ff]
	case a < 0xe800 || a >= 0xf000 && a < 0xf800:
		return b.SprRAM[a&0x1ff]
	default:
		return b.VRAM[a&0x7ff]
	}
}

func (m *mainBus) Write(a uint16, v byte) {
	b := m.b
	switch {
	case a < 0xc000:
	case a < 0xe000:
		if b.NVRAM[a&0x7ff] != v {
			b.NVDirty = true
		}
		b.NVRAM[a&0x7ff] = v
		if b.OnWrite != nil {
			b.OnWrite(a&0x7ff|0xc000, v)
		}
	case a < 0xe800 || a >= 0xf000 && a < 0xf800:
		b.SprRAM[a&0x1ff] = v
	default:
		o := a & 0x7ff
		b.VRAM[o] = v
		if o&0x780 == 0x780 {
			d := int(v) | int(o&1)<<8
			p := func(x int) uint8 { x &= 7; return uint8(x<<5 | x<<2 | x>>1) }
			b.pal[(o/2)&0x3f] = color.RGBA{p(d >> 6), p(d), p(d >> 3), 255}
		}
	}
}

func (m *mainBus) In(port uint16) byte {
	b := m.b
	p := port & 0xff
	switch {
	case p&0xe0 == 0 && p&0x07 <= 4:
		switch p & 7 {
		case 0:
			return b.IP0
		case 1:
			return b.IP1
		case 3:
			return b.IP3
		}
		return 0xff
	case p&0xe7 == 0x07:
		return b.status
	case p >= 0xf0 && p <= 0xf3:
		return b.ctc.read(int(p & 3))
	}
	return 0xff
}

func (m *mainBus) Out(port uint16, v byte) {
	b := m.b
	p := port & 0xff
	switch {
	case p >= 0x1c && p <= 0x1f:
		b.toSnd[p&3] = v
	case p >= 0xf0 && p <= 0xf3:
		b.ctc.write(int(p&3), v)
	}
}

func (m *soundBus) Read(a uint16) byte {
	b := m.b
	switch {
	case a < 0x3000:
		return b.roms.Sound[a]
	case a >= 0x8000 && a < 0x9000:
		return b.SndRAM[a&0x3ff]
	case a >= 0x9000 && a < 0xa000:
		return b.toSnd[a&3]
	case a >= 0xa000 && a < 0xa000+0x1000 && a&3 == 1:
		return b.AY[0].Read()
	case a >= 0xb000 && a < 0xc000 && a&3 == 1:
		return b.AY[1].Read()
	case a >= 0xe000 && a < 0xf000:
		b.cnt = 0
		return 0xff
	case a >= 0xf000:
		return 0xff // the SSIO's DIP switches (none used)
	}
	return 0xff
}

func (m *soundBus) Write(a uint16, v byte) {
	b := m.b
	switch {
	case a >= 0x8000 && a < 0x9000:
		b.SndRAM[a&0x3ff] = v
	case a >= 0xa000 && a < 0xb000:
		switch a & 3 {
		case 0:
			b.AY[0].Address(v)
		case 2:
			b.AY[0].Write(v)
		}
	case a >= 0xb000 && a < 0xc000:
		switch a & 3 {
		case 0:
			b.AY[1].Address(v)
		case 2:
			b.AY[1].Write(v)
		}
	case a >= 0xc000 && a < 0xd000:
		b.status = v
	}
}

func (m *soundBus) In(port uint16) byte     { return 0xff }
func (m *soundBus) Out(port uint16, v byte) {}

// RunField emulates one field (half a 30 Hz frame, 240 lines) and renders
// the picture at the end of each.
func (b *Board) RunField() {
	for i := 0; i < Lines/2; i++ {
		// CTC trigger 2: vblank, twice a frame; trigger 3: once a frame
		if b.line == 0 || b.line == 240 {
			b.ctc.trigger(2, true)
			b.ctc.trigger(2, false)
		}
		if b.line == 0 {
			b.ctc.trigger(3, true)
			b.ctc.trigger(3, false)
		}
		b.mainDebt += mainLine
		for b.mainDebt > 0 {
			if v, ok := b.ctc.irq(); ok && b.cpu.IFF1 {
				if b.cpu.IRQ(v) {
					b.ctc.ack(v)
				}
			}
			if b.watch[b.cpu.PC] && b.OnPC != nil {
				b.OnPC(b.cpu.PC)
			}
			n := b.cpu.Step()
			b.ctc.clock(n)
			b.mainDebt -= n
		}
		b.sndDebt += sndLine
		for b.sndDebt > 0 {
			n := b.snd.Step()
			b.sndDebt -= n
			// the 14024: stepped at 16 MHz / 320 = 50 kHz (every 40 CPU clocks)
			b.sint += n
			for b.sint >= 40 {
				b.sint -= 40
				b.cnt = (b.cnt + 1) & 0x7f
			}
			if b.cnt&0x40 != 0 {
				b.snd.IRQ(0xff)
			}
		}
		// the AY-8910s tick at 2 MHz / 8 = 250 kHz: 17.36 a line
		b.ayFrac += SoundClock / 8
		n := b.ayFrac / (30 * Lines)
		b.ayFrac -= n * 30 * Lines
		b.runAY(n)
		b.line = (b.line + 1) % Lines
	}
	b.render()
	b.Frames++
}


// Palette is the current palette.
func (b *Board) Palette() *[256]color.RGBA {
	var p [256]color.RGBA
	copy(p[:], b.pal[:])
	p[0xff] = color.RGBA{0, 0, 0, 255}
	return &p
}
