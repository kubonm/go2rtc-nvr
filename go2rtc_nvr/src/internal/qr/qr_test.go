package qr

import (
	"strings"
	"testing"
)

// read is a small reader of undamaged codes. It finds its way by the code itself: which mask and
// version there are, and whether the error correction agrees with the data.
func read(t *testing.T, c *Code) string {
	t.Helper()
	n, v := c.Size, (c.Size-17)/4
	bit := func(x, y int) int {
		if c.Dark(x, y) {
			return 1
		}
		return 0
	}
	// Format, from the most significant bit on.
	places := [][2]int{{0, 8}, {1, 8}, {2, 8}, {3, 8}, {4, 8}, {5, 8}, {7, 8}, {8, 8}, {8, 7}, {8, 5}, {8, 4}, {8, 3}, {8, 2}, {8, 1}, {8, 0}}
	format := 0
	for _, p := range places {
		format = format<<1 | bit(p[0], p[1])
	}
	// The table of the standard for the correction M.
	table := []int{0b101010000010010, 0b101000100100101, 0b101111001111100, 0b101101101001011, 0b100010111111001, 0b100000011001110, 0b100111110010111, 0b100101010100000}
	mask := -1
	for i, f := range table {
		if f == format {
			mask = i
		}
	}
	if mask < 0 {
		t.Fatalf("format %015b", format)
	}
	masks := []func(i, j int) bool{ // i is the row
		func(i, j int) bool { return (i+j)%2 == 0 }, func(i, _ int) bool { return i%2 == 0 }, func(_, j int) bool { return j%3 == 0 }, func(i, j int) bool { return (i+j)%3 == 0 },
		func(i, j int) bool { return (i/2+j/3)%2 == 0 }, func(i, j int) bool { return (i*j)%2+(i*j)%3 == 0 }, func(i, j int) bool { return ((i*j)%2+(i*j)%3)%2 == 0 }, func(i, j int) bool { return ((i+j)%2+(i*j)%3)%2 == 0 },
	}
	if v >= 7 {
		got := 0
		for i := 17; i >= 0; i-- {
			got = got<<1 | bit(n-11+i%3, i/3)
		}
		if want := map[int]int{7: 0x07C94, 8: 0x085BC, 9: 0x09A99, 10: 0x0A4D3}[v]; got != want {
			t.Fatalf("version %d is written as %05x", v, got)
		}
	}
	var raw []byte
	bits, count, up := 0, 0, true
	for x := n - 1; x > 0; x -= 2 {
		if x == 6 {
			x--
		}
		for i := range n {
			y := i
			if up {
				y = n - 1 - i
			}
			for _, col := range []int{x, x - 1} {
				if c.fixed[y*n+col] {
					continue
				}
				b := bit(col, y)
				if masks[mask](y, col) {
					b ^= 1
				}
				bits = bits<<1 | b
				if count++; count%8 == 0 {
					raw = append(raw, byte(bits))
				}
			}
		}
		up = !up
	}
	k := versions[v]
	total := k.blocks + k.more
	if want := []int{0, 26, 44, 70, 100, 134, 172, 196, 242, 292, 346}[v]; len(raw) != want || total*(k.data+k.ecc)+k.more != want {
		t.Fatalf("version %d has %d bytes, want %d", v, len(raw), want)
	}
	parts := make([][]byte, total)
	at := 0
	for i := range k.data + 1 + k.ecc {
		for p := range parts {
			if i == k.data && p < k.blocks {
				continue
			}
			parts[p] = append(parts[p], raw[at])
			at++
		}
	}
	var data []byte
	for p, part := range parts {
		root := byte(1)
		for range k.ecc { // all syndromes of a right block are 0
			sum := byte(0)
			for _, b := range part {
				sum = times(sum, root) ^ b
			}
			if sum != 0 {
				t.Fatalf("version %d, block %d is damaged", v, p)
			}
			root = times(root, 2)
		}
		data = append(data, part[:len(part)-k.ecc]...)
	}
	at = 0
	take := func(count int) (out int) {
		for ; count > 0; count-- {
			out = out<<1 | int(data[at/8]>>(7-at%8)&1)
			at++
		}
		return out
	}
	if mode := take(4); mode != 4 {
		t.Fatalf("mode %d", mode)
	}
	length := 8
	if v >= 10 {
		length = 16
	}
	out := make([]byte, take(length))
	for i := range out {
		out[i] = byte(take(8))
	}
	return string(out)
}

func TestCodes(t *testing.T) {
	seen := map[int]bool{}
	for n := 0; n <= 213; n++ {
		text := strings.Repeat("otpauth://totp/NVR:ann?secret=GEZDGNBVGY3TQOJQ&x=ž", 5)[:n]
		c, err := New(text)
		if err != nil {
			t.Fatal(n, err)
		}
		seen[c.Size] = true
		if got := read(t, c); got != text {
			t.Fatalf("%d bytes: %q", n, got)
		}
	}
	if len(seen) != 10 {
		t.Errorf("sizes = %v", seen)
	}
	if _, err := New(strings.Repeat("x", 214)); err == nil {
		t.Error("too long a text was accepted")
	}
	// The example of the standard for Reed-Solomon: 01234567 in version 1-M.
	data := []byte{0x10, 0x20, 0x0C, 0x56, 0x61, 0x80, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11}
	if got, want := string(correction(data, 10)), "\xA5\x24\xD4\xC1\xED\x36\xC7\x87\x2C\x55"; got != want {
		t.Errorf("correction = % x", got)
	}
	if c, _ := New("a"); !strings.HasPrefix(c.Path(), "M0 0h7v1h-7z") {
		t.Errorf("path = %.40s", c.Path())
	}
}
