package motion

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/bits"

	"go2rtc-nvr/internal/config"
)

const (
	gridW = 64
	gridH = 36

	// Where something moved is kept on a coarser 16x9 grid.
	mapCell = 4
	mapW    = gridW / mapCell
	mapH    = gridH / mapCell
)

// Map marks the parts of the picture in which something moved: one number per
// row from the top, its lowest bit is the leftmost of 16 columns.
type Map []uint16

// Add merges another map into this one.
func (m *Map) Add(other Map) {
	if len(other) != mapH {
		return
	}
	if len(*m) != mapH {
		*m = make(Map, mapH)
	}
	for y, row := range other {
		(*m)[y] |= row
	}
}

// Share says how much of a box, relative to the picture, something moved in.
func (m Map) Share(x, y, w, h float64) float64 {
	if len(m) != mapH {
		return 0
	}
	column := func(v float64) int { return min(max(int(v*mapW), 0), mapW-1) }
	row := func(v float64) int { return min(max(int(v*mapH), 0), mapH-1) }
	moved, all := 0, 0
	for cy := row(y); cy <= row(y+h); cy++ {
		for cx := column(x); cx <= column(x+w); cx++ {
			all++
			moved += int(m[cy] >> cx & 1)
		}
	}
	return float64(moved) / float64(all)
}

// Box is the smallest box, relative to the picture, around everything that moved.
func (m Map) Box() (x, y, w, h float64) {
	x0, y0, x1, y1 := mapW, mapH, 0, 0
	for cy, row := range m {
		if row != 0 {
			y0, y1 = min(y0, cy), cy+1
			x0, x1 = min(x0, bits.TrailingZeros16(row)), max(x1, bits.Len16(row))
		}
	}
	if x1 == 0 {
		return 0, 0, 0, 0
	}
	return float64(x0) / mapW, float64(y0) / mapH, float64(x1-x0) / mapW, float64(y1-y0) / mapH
}

// Part says how much of the whole picture something moved in. Most of it changes
// at once when a light is turned on.
func (m Map) Part() float64 {
	moved := 0
	for _, row := range m {
		moved += bits.OnesCount16(row)
	}
	return float64(moved) / (mapW * mapH)
}

// Scene is the brightness of a picture in a coarse grid.
type Scene []uint8

// Change describes the difference between two snapshots.
type Change struct {
	Moved bool
	Area  float64 // changed part of the watched area in percent
	Size  float64 // largest connected change in percent of the whole picture
	Where Map

	Before, Scene Scene // the pictures that were compared, Before is nil for the first one
}

// JPEGDetector compares the brightness of consecutive snapshots on a 64x36 grid.
type JPEGDetector struct {
	threshold   int
	areaPercent float64
	minSize     float64 // smaller things are ignored, in percent of the picture
	light       bool    // counts as motion, too
	zones       []config.Zone

	prev     Scene
	prevTint tint
}

func NewJPEGDetector(threshold int, areaPercent, minSize float64, light bool, zones []config.Zone) *JPEGDetector {
	d := &JPEGDetector{threshold: 15, areaPercent: 1}
	d.UpdateParams(threshold, areaPercent, minSize, light, zones)
	return d
}

func (d *JPEGDetector) UpdateParams(threshold int, areaPercent, minSize float64, light bool, zones []config.Zone) {
	if threshold > 0 {
		d.threshold = threshold
	}
	if areaPercent > 0 {
		d.areaPercent = areaPercent
	}
	d.minSize = max(minSize, 0)
	d.light = light
	d.zones = zones
}

func (d *JPEGDetector) Reset() { d.prev, d.prevTint = nil, unknown }

// Observe compares the snapshot with the previous one. When the camera has turned its
// night vision on or off in between, everything looks different and nothing can be
// told. Whoever is there is seen in the next one.
func (d *JPEGDetector) Observe(jpegData []byte) (Change, error) {
	img, err := jpeg.Decode(bytes.NewReader(jpegData))
	if err != nil {
		return Change{}, err
	}
	scene, prev := Scene(lumaGrid(img)), d.prev
	now, before := tintOf(img), d.prevTint
	d.prev, d.prevTint = scene, now
	var c Change
	if d.light || now == before || now == unknown || before == unknown {
		c = d.Compare(prev, scene)
	}
	c.Before, c.Scene = prev, scene
	return c, nil
}

// Compare tells what differs between two pictures, nothing when one is missing.
func (d *JPEGDetector) Compare(prev, grid Scene) Change {
	if prev == nil || grid == nil {
		return Change{}
	}

	// Clouds and automatic exposure change the brightness of the whole picture.
	shift := medianShift(grid, prev)
	var changed [gridW * gridH]bool
	for i := range changed {
		diff := int(grid[i]) - int(prev[i]) - shift
		changed[i] = max(diff, -diff) >= d.threshold
	}

	var moving [gridW * gridH]bool
	watched, count := 0, 0
	for y := range gridH {
		for x := range gridW {
			if !inZones((float64(x)+0.5)/gridW, (float64(y)+0.5)/gridH, d.zones) {
				continue
			}
			watched++
			// Raindrops, insects and noise change single cells, objects several.
			if changed[y*gridW+x] && hasNeighbour(&changed, x, y) {
				moving[y*gridW+x] = true
				count++
			}
		}
	}
	if watched == 0 {
		return Change{}
	}
	enough, single := d.areaPercent, 0.0
	if !d.light {
		if left, light := d.withoutLight(prev, grid, &moving); light {
			count, enough, single = left, 0, d.areaPercent/2 // one thing, but a smaller one is enough
			if count == 0 {
				return Change{}
			}
		}
	}
	c := Change{Area: percent(count, watched)}
	if count > 0 {
		largest, where := measure(&moving)
		c.Size, c.Where = percent(largest, len(moving)), where
	}
	c.Moved = c.Area >= enough && c.Size >= max(single, d.minSize)
	return c
}

// sameShapes is how alike the shapes in a changed part of two pictures are, from -1 to
// 1, when only the light on them is another. Measured on real clips of an evening with
// infrared light and of a sunny day: 0.74 to 0.99, and mostly below 0.6 with somebody
// in the picture.
const sameShapes = 0.75

// compact is how many of the 8 cells around one have changed, too, in a thing. The
// edge of a sunny spot is only a line.
const compact = 3

// withoutLight takes the light out of a change that is nearly all light, and leaves the
// cells in which the shapes are others, like a cat that walks by while the sun comes
// out. It returns how many are left, and whether it was light at all.
func (d *JPEGDetector) withoutLight(prev, now Scene, moving *[gridW * gridH]bool) (left int, light bool) {
	gain, light := onlyLight(prev, now, moving)
	if !light {
		return 0, false
	}
	var other [gridW * gridH]bool
	for i, m := range moving {
		other[i] = m && math.Abs(relief(now, i)-gain*relief(prev, i)) >= float64(d.threshold)
	}
	for i := range moving {
		if moving[i] = other[i] && neighbours(&other, i%gridW, i/gridW) >= compact; moving[i] {
			left++
		}
	}
	return left, true
}

// onlyLight tells whether what is there stays the same and only the light changes: the
// sun comes out, the camera adapts to the dark, a lamp is turned on. Then a cell is
// still brighter or darker than those around it as it was before, only gain times more.
func onlyLight(prev, now Scene, moving *[gridW * gridH]bool) (gain float64, light bool) {
	var both, before, after float64
	for i, m := range moving {
		if m {
			a, b := relief(prev, i), relief(now, i)
			both += a * b
			before += a * a
			after += b * b
		}
	}
	if both <= 0 || both < sameShapes*math.Sqrt(before*after) {
		return 0, false
	}
	return both / before, true
}

// relief is how much brighter a cell is than the 5x5 cells around it.
func relief(s Scene, cell int) float64 {
	x, y, sum := cell%gridW, cell/gridW, 0
	for dy := -2; dy <= 2; dy++ {
		row := min(max(y+dy, 0), gridH-1) * gridW
		for dx := -2; dx <= 2; dx++ {
			sum += int(s[row+min(max(x+dx, 0), gridW-1)])
		}
	}
	return float64(s[cell]) - float64(sum)/25
}

func percent(part, whole int) float64 {
	return math.Round(float64(part)/float64(whole)*1e4) / 100
}

// measure returns the number of cells of the largest connected change and the
// map of all of them. It clears the given grid.
func measure(moving *[gridW * gridH]bool) (largest int, where Map) {
	where = make(Map, mapH)
	var stack []int
	for start := range moving {
		if !moving[start] {
			continue
		}
		size := 0
		moving[start] = false
		stack = append(stack[:0], start)
		for len(stack) > 0 {
			cell := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			x, y := cell%gridW, cell/gridW
			where[y/mapCell] |= 1 << (x / mapCell)
			for ny := max(y-1, 0); ny <= min(y+1, gridH-1); ny++ {
				for nx := max(x-1, 0); nx <= min(x+1, gridW-1); nx++ {
					if next := ny*gridW + nx; moving[next] {
						moving[next] = false
						stack = append(stack, next)
					}
				}
			}
		}
		largest = max(largest, size)
	}
	return largest, where
}

func medianShift(a, b []uint8) int {
	var histogram [511]int
	for i := range a {
		histogram[int(a[i])-int(b[i])+255]++
	}
	seen := 0
	for i, n := range histogram {
		if seen += n; seen > len(a)/2 {
			return i - 255
		}
	}
	return 0
}

func hasNeighbour(changed *[gridW * gridH]bool, x, y int) bool { return neighbours(changed, x, y) > 0 }

func neighbours(changed *[gridW * gridH]bool, x, y int) (n int) {
	for ny := max(y-1, 0); ny <= min(y+1, gridH-1); ny++ {
		for nx := max(x-1, 0); nx <= min(x+1, gridW-1); nx++ {
			if (nx != x || ny != y) && changed[ny*gridW+nx] {
				n++
			}
		}
	}
	return n
}

func inZones(nx, ny float64, zones []config.Zone) bool {
	if len(zones) == 0 {
		return true
	}
	for _, z := range zones {
		if nx >= z.X && nx <= z.X+z.W && ny >= z.Y && ny <= z.Y+z.H {
			return true
		}
	}
	return false
}

// tint tells apart pictures with colours from those of infrared night vision.
type tint uint8

const (
	unknown tint = iota // hardly any colours, like a snowy day
	grey
	coloured
)

// tintOf looks at a sample of the picture. Night vision has no colour at all, not
// even noise, while in a dull picture there is always some.
func tintOf(img image.Image) tint {
	m, ok := img.(*image.YCbCr)
	if !ok {
		return grey // the decoder leaves the colours out when the picture has none
	}
	const step, off = 37, 4
	seen, tinted := 0, 0
	for i := 0; i < min(len(m.Cb), len(m.Cr)); i += step {
		seen++
		if b, r := int(m.Cb[i])-128, int(m.Cr[i])-128; max(b, -b, r, -r) > off {
			tinted++
		}
	}
	switch {
	case tinted*1000 <= seen:
		return grey
	case tinted*10 >= seen:
		return coloured
	}
	return unknown
}

// lumaGrid averages the brightness of each cell. Up to 8x8 evenly spread pixels
// per cell are enough to suppress sensor noise.
func lumaGrid(img image.Image) []uint8 {
	luma := func(x, y int) int { return int(color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y) }
	switch m := img.(type) { // the types produced by image/jpeg
	case *image.YCbCr:
		luma = func(x, y int) int { return int(m.Y[m.YOffset(x, y)]) }
	case *image.Gray:
		luma = func(x, y int) int { return int(m.Pix[m.PixOffset(x, y)]) }
	}
	b := img.Bounds()
	grid := make([]uint8, gridW*gridH)
	if b.Empty() {
		return grid
	}
	stepX, stepY := max(1, b.Dx()/gridW/8), max(1, b.Dy()/gridH/8)
	for gy := range gridH {
		y0 := b.Min.Y + gy*b.Dy()/gridH
		y1 := max(b.Min.Y+(gy+1)*b.Dy()/gridH, y0+1)
		for gx := range gridW {
			x0 := b.Min.X + gx*b.Dx()/gridW
			x1 := max(b.Min.X+(gx+1)*b.Dx()/gridW, x0+1)
			sum, n := 0, 0
			for y := y0; y < y1; y += stepY {
				for x := x0; x < x1; x += stepX {
					sum += luma(x, y)
					n++
				}
			}
			grid[gy*gridW+gx] = uint8(sum / n)
		}
	}
	return grid
}
