// Command upshot runs Satan's Hollow headless and saves the upright picture
// (coin at 300, start at 400, then moving and firing).
//
//	upshot <roms> <outprefix> field ...
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/satans-hollow-arcade-recomp/internal/assets"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/board"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/stats"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/video"
)

func main() {
	roms, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(roms)
	if os.Getenv("WIDE") != "" {
		b.HideHUD = video.HUDCell
	}
	tr := stats.New()
	tr.Attach(b)
	hud := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	land := image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH))
	want := map[int]bool{}
	last := 0
	for _, a := range os.Args[3:] {
		n, _ := strconv.Atoi(a)
		want[n] = true
		last = max(last, n)
	}
	up := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	for f := 0; f <= last; f++ {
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
		}
		b.RunField()
		b.DrainSamples()
		tr.Frame()
		if want[f] {
			video.Upright(up, b.Frame[:], b.Palette())
			o, _ := os.Create(fmt.Sprintf("%s%05d.png", os.Args[2], f))
			if b.HideHUD != nil {
				video.Upright(hud, b.Tiles[:], b.Palette())
				video.Landscape(land, up, hud)
				stats.DrawPanels(land, tr)
				png.Encode(o, land)
			} else {
				png.Encode(o, up)
			}
			o.Close()
		}
	}
}
