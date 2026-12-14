package board

// ctc is a Z80 CTC as the MCR board uses it: four channels that count
// trigger edges or, in timer mode, the CPU clock (/16 or /256), each able to
// interrupt with a vector from the CTC's base. Channel 0's zero count drives
// channel 1's trigger. The interrupt daisy chain follows the Z80 rules:
// channel 0 has priority, and a channel being serviced holds off the ones
// below it until the CPU's RETI.
type ctc struct {
	vector byte
	ch     [4]ctcChannel
}

type ctcChannel struct {
	ctrl      byte
	tc        byte
	count     int
	needTC    bool
	running   bool
	pending   bool
	inService bool
	prescale  int // CPU clocks left until the next timer tick
	trigLevel bool
}

const (
	ctcIntEnable = 0x80
	ctcCounter   = 0x40
	ctcPre256    = 0x20
	ctcRising    = 0x10
	ctcTrigger   = 0x08
	ctcTCFollows = 0x04
	ctcReset     = 0x02
	ctcControl   = 0x01
)

func (c *ctc) write(n int, v byte) {
	ch := &c.ch[n]
	if ch.needTC {
		ch.needTC = false
		ch.tc = v
		ch.count = int(v)
		if ch.count == 0 {
			ch.count = 256
		}
		ch.running = ch.ctrl&ctcCounter != 0 || ch.ctrl&ctcTrigger == 0
		ch.prescale = ch.pre()
		return
	}
	if v&ctcControl == 0 {
		if n == 0 {
			c.vector = v & 0xf8
		}
		return
	}
	ch.ctrl = v
	if v&ctcIntEnable == 0 {
		ch.pending = false
	}
	if v&ctcReset != 0 {
		ch.running = false
	}
	if v&ctcTCFollows != 0 {
		ch.needTC = true
	}
}

func (c *ctc) read(n int) byte { return byte(c.ch[n].count) }

func (ch *ctcChannel) pre() int {
	if ch.ctrl&ctcPre256 != 0 {
		return 256
	}
	return 16
}

// zero is a channel reaching zero: reload, interrupt, and the chain.
func (c *ctc) zero(n int) {
	ch := &c.ch[n]
	ch.count = int(ch.tc)
	if ch.count == 0 {
		ch.count = 256
	}
	if ch.ctrl&ctcIntEnable != 0 {
		ch.pending = true
	}
	if n == 0 {
		c.trigger(1, true)
		c.trigger(1, false)
	}
}

// trigger sets channel n's trigger input.
func (c *ctc) trigger(n int, level bool) {
	ch := &c.ch[n]
	if level == ch.trigLevel {
		return
	}
	ch.trigLevel = level
	rising := ch.ctrl&ctcRising != 0
	if level != rising {
		return
	}
	if ch.ctrl&ctcCounter != 0 {
		if !ch.running {
			return
		}
		ch.count--
		if ch.count == 0 {
			c.zero(n)
		}
		return
	}
	// timer mode waiting for a trigger to start
	if !ch.running && !ch.needTC && ch.ctrl&ctcTrigger != 0 {
		ch.running = true
		ch.prescale = ch.pre()
	}
}

// clock runs the timer-mode channels for n CPU clocks.
func (c *ctc) clock(n int) {
	for i := range c.ch {
		ch := &c.ch[i]
		if !ch.running || ch.ctrl&ctcCounter != 0 || ch.ctrl&ctcControl == 0 {
			continue
		}
		ch.prescale -= n
		for ch.prescale <= 0 {
			ch.prescale += ch.pre()
			ch.count--
			if ch.count == 0 {
				c.zero(i)
			}
		}
	}
}

// irq returns the vector of the interrupt to raise, if one is allowed.
func (c *ctc) irq() (byte, bool) {
	for i := range c.ch {
		ch := &c.ch[i]
		if ch.inService {
			return 0, false
		}
		if ch.pending {
			return c.vector | byte(i)<<1, true
		}
	}
	return 0, false
}

// ack marks the interrupt for vector v as taken.
func (c *ctc) ack(v byte) {
	i := int(v>>1) & 3
	c.ch[i].pending = false
	c.ch[i].inService = true
}

// reti ends the highest-priority interrupt in service.
func (c *ctc) reti() {
	for i := range c.ch {
		if c.ch[i].inService {
			c.ch[i].inService = false
			return
		}
	}
}

func (c *ctc) reset() {
	for i := range c.ch {
		c.ch[i] = ctcChannel{ctrl: ctcReset}
	}
}
