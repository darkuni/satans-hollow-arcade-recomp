// Command explore plays Satan's Hollow headless for RAM research.
//
//	explore shollow.zip fields ram.bin
//
// Writes the 2 KB of RAM ($c000) after every field. WRITES=addr,.. logs
// writes there with the PC; WATCH=pc,.. logs those PCs with registers.
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/darkuni/satans-hollow-arcade-recomp/internal/assets"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/board"
)

func hexes(s string) []uint16 {
	var o []uint16
	for _, p := range strings.Split(s, ",") {
		if v, err := strconv.ParseUint(p, 16, 16); err == nil {
			o = append(o, uint16(v))
		}
	}
	return o
}

func main() {
	roms, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	n, _ := strconv.Atoi(os.Args[2])
	out, _ := os.Create(os.Args[3])
	defer out.Close()
	b := board.New(roms)
	f := 0
	if w := hexes(os.Getenv("WATCH")); len(w) > 0 {
		b.Watch(w...)
		b.OnPC = func(pc uint16) {
			c := b.CPU()
			hl := uint16(c.H)<<8 | uint16(c.L)
			fmt.Printf("f%d pc %04x a%02x bc%02x%02x de%02x%02x hl%04x [% x] sp%04x ret %02x%02x\n", f, pc, c.A, c.B, c.C, c.D, c.E, hl, []byte{b.Read(hl), b.Read(hl + 1), b.Read(hl + 2), b.Read(hl + 3), b.Read(hl + 4)}, c.SP, b.Read(c.SP+1), b.Read(c.SP))
		}
	}
	if w := hexes(os.Getenv("WRITES")); len(w) > 0 {
		set := map[uint16]bool{}
		for _, a := range w {
			set[a] = true
		}
		b.OnWrite = func(a uint16, v byte) {
			if set[a] {
				c := b.CPU()
				fmt.Printf("f%d w %04x=%02x pc %04x ret %02x%02x\n", f, a, v, b.PC(), b.Read(c.SP+1), b.Read(c.SP))
			}
		}
	}
	for f = 0; f < n; f++ {
		b.IP0, b.IP1 = 0xff, 0xff
		if f >= 300 && f < 306 {
			b.IP0 &^= board.Coin1
		}
		if f >= 400 && f < 406 {
			b.IP0 &^= board.Start1
		}
		if f > 500 {
			if (f/50)%2 == 0 {
				b.IP1 &^= board.Left
			} else {
				b.IP1 &^= board.Right
			}
			if f%10 < 3 {
				b.IP1 &^= board.Fire
			}
			if f%400 < 20 {
				b.IP1 &^= board.Shield
			}
		}
		if hold := os.Getenv("HOLD"); hold != "" && f > 600 {
			for _, p := range strings.Split(hold, ",") {
				var a, v int
				fmt.Sscanf(p, "%x:%x", &a, &v)
				b.NVRAM[a&0x7ff] = byte(v)
			}
		}
		b.RunField()
		b.DrainSamples()
		out.Write(b.NVRAM[:])
		if os.Getenv("VR") != "" {
			out.Write(b.VRAM[:])
		}
	}
}
