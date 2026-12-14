package board

// SampleRate is the default audio output rate (Board.Rate overrides it).
const SampleRate = 44100

// runAY steps both AY-8910s n times and resamples their mix. Each voice's
// level is scaled by the SSIO's duty-cycle volume; port B bit 7 of the
// second chip mutes the board.
func (b *Board) runAY(n int) {
	rate := b.Rate
	if rate == 0 {
		rate = SampleRate
	}
	// the window runs at 60 fields a second
	tickRate := int64(SoundClock / 8) // ticks a second
	for i := 0; i < n; i++ {
		b.AY[0].Tick()
		b.AY[1].Tick()
		if !b.mute {
			a0, a1, a2 := b.AY[0].Output()
			c0, c1, c2 := b.AY[1].Output()
			l := b.volLUT
			b.sum += (a0*l[b.duty[0][0]] + a1*l[b.duty[0][1]] + a2*l[b.duty[0][2]] +
				c0*l[b.duty[1][0]] + c1*l[b.duty[1][1]] + c2*l[b.duty[1][2]]) / 3
		}
		b.sumN++
		b.acc += rate
		if b.acc >= tickRate {
			b.acc -= tickRate
			s := b.sum / b.sumN
			b.sum, b.sumN = 0, 0
			b.lp1 += (s - b.lp1) * 0.6
			b.lp2 += (b.lp1 - b.lp2) * 0.6
			y := b.lp2 - b.hpPrev + 0.9986*b.hp
			b.hpPrev, b.hp = b.lp2, y
			out := float32(y * 1.2 * Volume)
			b.samples = append(b.samples, out, out)
		}
	}
}

// Volume scales the output (1 = default).
var Volume = 1.0

// DrainSamples returns the stereo samples produced since the last call.
func (b *Board) DrainSamples() []float32 {
	s := b.samples
	b.samples = b.samples[len(b.samples):]
	if cap(b.samples) > 1<<16 {
		b.samples = nil
	}
	return s
}
