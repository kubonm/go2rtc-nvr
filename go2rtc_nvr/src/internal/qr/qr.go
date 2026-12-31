// Package qr makes QR codes of short texts: up to 213 bytes, versions 1 to 10 with
// the error correction M of ISO/IEC 18004, always as bytes.
package qr

import (
	"errors"
	"fmt"
	"strings"
)

// Code is a square of dark and light modules.
type Code struct {
	Size  int
	dark  []bool
	fixed []bool // not a place for data
}

// By version: bytes of error correction in each block, and how many blocks with
// how many bytes of data there are. Blocks of the second kind have one byte more.
var versions = [...]struct{ ecc, blocks, data, more int }{
	{}, {10, 1, 16, 0}, {16, 1, 28, 0}, {26, 1, 44, 0}, {18, 2, 32, 0}, {24, 2, 43, 0},
	{16, 4, 27, 0}, {18, 4, 31, 0}, {22, 2, 38, 2}, {22, 3, 36, 2}, {26, 4, 43, 1},
}

// Centres of the small squares.
var alignment = [...][]int{nil, nil, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

var errTooLong = errors.New("text is too long for a QR code")

// New makes the smallest code for a text.
func New(text string) (*Code, error) {
	for v := 1; v < len(versions); v++ {
		head := 12 // bits: the mode and the length
		if v >= 10 {
			head = 20
		}
		k := versions[v]
		if room := k.blocks*k.data + k.more*(k.data+1); head+len(text)*8 <= room*8 {
			return build(v, blocks(v, pack(text, head, room))), nil
		}
	}
	return nil, errTooLong
}

// pack puts the text in as many bytes as there are.
func pack(text string, head, room int) []byte {
	var out []byte
	bits, n := 0, 0
	put := func(value, count int) {
		for i := count - 1; i >= 0; i-- {
			bits = bits<<1 | value>>i&1
			if n++; n%8 == 0 {
				out = append(out, byte(bits))
			}
		}
	}
	put(4, 4)
	put(len(text), head-4)
	for i := range len(text) {
		put(int(text[i]), 8)
	}
	put(0, min(4, room*8-n))
	put(0, (8-n%8)%8)
	for i := 0; len(out) < room; i++ {
		out = append(out, [...]byte{0xEC, 0x11}[i%2])
	}
	return out
}

// blocks splits the data, adds the error correction and mixes both.
func blocks(v int, data []byte) []byte {
	k := versions[v]
	var parts, checks [][]byte
	for i := range k.blocks + k.more {
		n := k.data
		if i >= k.blocks {
			n++
		}
		parts, checks = append(parts, data[:n]), append(checks, correction(data[:n], k.ecc))
		data = data[n:]
	}
	var out []byte
	mix := func(from [][]byte, n int) {
		for i := range n {
			for _, part := range from {
				if i < len(part) {
					out = append(out, part[i])
				}
			}
		}
	}
	mix(parts, k.data+1)
	mix(checks, k.ecc)
	return out
}

// times multiplies in GF(256) with the polynomial 0x11D.
func times(a, b byte) byte {
	x, out := int(a), 0
	for ; b > 0; b >>= 1 {
		if b&1 > 0 {
			out ^= x
		}
		if x <<= 1; x > 255 {
			x ^= 0x11D
		}
	}
	return byte(out)
}

// correction is the remainder of the data after the division by the generator of Reed-Solomon.
func correction(data []byte, n int) []byte {
	gen := make([]byte, n) // without the first one, which is 1
	gen[n-1] = 1
	root := byte(1)
	for range n {
		for i := range gen {
			gen[i] = times(gen[i], root)
			if i+1 < n {
				gen[i] ^= gen[i+1]
			}
		}
		root = times(root, 2)
	}
	rest := make([]byte, n)
	for _, b := range data {
		lead := b ^ rest[0]
		copy(rest, rest[1:])
		rest[n-1] = 0
		for i := range rest {
			rest[i] ^= times(gen[i], lead)
		}
	}
	return rest
}

func (c *Code) set(x, y int, dark bool) { c.dark[y*c.Size+x], c.fixed[y*c.Size+x] = dark, true }

// Dark tells the colour of a module.
func (c *Code) Dark(x, y int) bool { return c.dark[y*c.Size+x] }

func build(v int, data []byte) *Code {
	n := 17 + 4*v
	c := &Code{Size: n, dark: make([]bool, n*n), fixed: make([]bool, n*n)}
	for i := range n {
		c.set(6, i, i%2 == 0)
		c.set(i, 6, i%2 == 0)
	}
	square := func(cx, cy, radius int) {
		for y := max(0, cy-radius); y <= min(n-1, cy+radius); y++ {
			for x := max(0, cx-radius); x <= min(n-1, cx+radius); x++ {
				d := max(x-cx, cx-x, y-cy, cy-y)
				if radius == 4 {
					c.set(x, y, d != 2 && d != 4)
				} else {
					c.set(x, y, d != 1)
				}
			}
		}
	}
	at := alignment[v]
	for i, y := range at {
		for j, x := range at {
			last := len(at) - 1
			if !(i == 0 && j == 0 || i == 0 && j == last || i == last && j == 0) {
				square(x, y, 2)
			}
		}
	}
	square(3, 3, 4)
	square(n-4, 3, 4)
	square(3, n-4, 4)
	if v >= 7 {
		bits := v << 12
		for r, i := v<<12, 17; i >= 12; i-- {
			if r>>i&1 > 0 {
				r ^= 0x1F25 << (i - 12)
			}
			bits = v<<12 | r&0xFFF
		}
		for i := range 18 {
			dark := bits>>i&1 > 0
			c.set(n-11+i%3, i/3, dark)
			c.set(i/3, n-11+i%3, dark)
		}
	}
	c.format(0)

	i := 0
	for right := n - 1; right > 0; right -= 2 {
		if right == 6 {
			right--
		}
		for step := range n {
			y := step
			if (right+1)&2 == 0 { // upwards
				y = n - 1 - step
			}
			for _, x := range [2]int{right, right - 1} {
				if c.fixed[y*n+x] {
					continue
				}
				if i < len(data)*8 {
					c.dark[y*n+x] = data[i/8]>>(7-i%8)&1 > 0
				}
				i++
			}
		}
	}

	best, least := 0, 1<<30
	for mask := range 8 {
		c.mask(mask)
		c.format(mask)
		if p := c.penalty(); p < least {
			best, least = mask, p
		}
		c.mask(mask) // takes it back
	}
	c.mask(best)
	c.format(best)
	return c
}

// format writes the kind of the error correction and the mask, twice.
func (c *Code) format(mask int) {
	r := mask << 10 // M is 00
	for i := 14; i >= 10; i-- {
		if r>>i&1 > 0 {
			r ^= 0x537 << (i - 10)
		}
	}
	bits, n := (mask<<10|r)^0x5412, c.Size
	for i := range 15 {
		dark := bits>>i&1 > 0
		switch { // down the left side and around the corner
		case i < 6:
			c.set(8, i, dark)
		case i < 8:
			c.set(8, i+1, dark)
		case i == 8:
			c.set(7, 8, dark)
		default:
			c.set(14-i, 8, dark)
		}
		if i < 8 {
			c.set(n-1-i, 8, dark)
		} else {
			c.set(8, n-15+i, dark)
		}
	}
	c.set(8, n-8, true)
}

func (c *Code) mask(kind int) {
	for y := range c.Size {
		for x := range c.Size {
			on := false
			switch kind {
			case 0:
				on = (x+y)%2 == 0
			case 1:
				on = y%2 == 0
			case 2:
				on = x%3 == 0
			case 3:
				on = (x+y)%3 == 0
			case 4:
				on = (x/3+y/2)%2 == 0
			case 5:
				on = x*y%2+x*y%3 == 0
			case 6:
				on = (x*y%2+x*y%3)%2 == 0
			case 7:
				on = ((x+y)%2+x*y%3)%2 == 0
			}
			if i := y*c.Size + x; on && !c.fixed[i] {
				c.dark[i] = !c.dark[i]
			}
		}
	}
}

// penalty tells how hard the pattern is to read.
func (c *Code) penalty() int {
	n, sum, dark := c.Size, 0, 0
	for _, down := range []bool{false, true} {
		for a := range n {
			var line strings.Builder
			run, before := 0, false
			for b := range n {
				d := c.Dark(b, a)
				if down {
					d = c.Dark(a, b)
				}
				if b == 0 || d != before {
					run, before = 0, d
				}
				if run++; run == 5 {
					sum += 3
				} else if run > 5 {
					sum++
				}
				if d {
					line.WriteByte('1')
				} else {
					line.WriteByte('0')
				}
			}
			for _, corner := range []string{"10111010000", "00001011101"} { // looks like one of the corners
				for i := 0; i+11 <= n; i++ {
					if line.String()[i:i+11] == corner {
						sum += 40
					}
				}
			}
		}
	}
	for y := range n {
		for x := range n {
			if c.Dark(x, y) {
				dark++
			}
			if x+1 < n && y+1 < n && c.Dark(x, y) == c.Dark(x+1, y) && c.Dark(x, y) == c.Dark(x, y+1) && c.Dark(x, y) == c.Dark(x+1, y+1) {
				sum += 3
			}
		}
	}
	off := dark*20 - n*n*10
	return sum + max(off, -off)/(n*n)*10
}

// Path draws the dark modules for the attribute d of a path in SVG, where a module is 1 × 1.
func (c *Code) Path() string {
	var out strings.Builder
	for y := range c.Size {
		for x := 0; x < c.Size; x++ {
			from := x
			for x < c.Size && c.Dark(x, y) {
				x++
			}
			if x > from {
				fmt.Fprintf(&out, "M%d %dh%dv1h-%dz", from, y, x-from, x-from)
			}
		}
	}
	return out.String()
}
