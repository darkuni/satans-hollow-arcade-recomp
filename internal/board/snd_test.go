package board_test

import (
	"math"
	"os"
	"testing"

	"github.com/darkuni/satans-hollow-arcade-recomp/internal/assets"
	"github.com/darkuni/satans-hollow-arcade-recomp/internal/board"
)

// TestSound checks the SSIO makes noise once a game starts. ROM: $ROM_ZIP.
func TestSound(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	var e float64
	n := 0
	for f := 0; f < 1500; f++ {
		b.IP0, b.IP1 = 0xff, 0xff
		if f >= 300 && f < 306 {
			b.IP0 &^= board.Coin1
		}
		if f >= 400 && f < 406 {
			b.IP0 &^= board.Start1
		}
		if f > 500 && f%10 < 3 {
			b.IP1 &^= board.Fire
		}
		b.RunField()
		s := b.DrainSamples()
		if f > 400 {
			for _, v := range s {
				e += float64(v) * float64(v)
				n++
			}
		}
	}
	rms := math.Sqrt(e / float64(n))
	t.Logf("rms %.4f over %d samples (%d a field)", rms, n, n/1099)
	if rms < 0.005 {
		t.Fatal("silent")
	}
}
