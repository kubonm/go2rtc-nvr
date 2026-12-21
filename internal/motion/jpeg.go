package motion

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"

	"go2rtc-nvr/internal/config"
)

const (
	gridW = 64
	gridH = 36
)

// JPEGDetector performs pure-Go pixel-grid luma diffing on downsampled 64x36 frames.
type JPEGDetector struct {
	threshold   int
	areaPercent float64
	zones       []config.Zone

	prevGrid []uint8
}

func NewJPEGDetector(threshold int, areaPercent float64, zones []config.Zone) *JPEGDetector {
	if threshold <= 0 {
		threshold = 25
	}
	if areaPercent <= 0 {
		areaPercent = 1.5
	}
	return &JPEGDetector{
		threshold:   threshold,
		areaPercent: areaPercent,
		zones:       zones,
	}
}

func (d *JPEGDetector) UpdateParams(threshold int, areaPercent float64, zones []config.Zone) {
	if threshold > 0 {
		d.threshold = threshold
	}
	if areaPercent > 0 {
		d.areaPercent = areaPercent
	}
	d.zones = zones
}

func (d *JPEGDetector) Reset() {
	d.prevGrid = nil
}

// Observe decodes raw JPEG bytes and compares the 64x36 luma grid to the previous frame.
// Returns (triggered, changedPercent, err).
func (d *JPEGDetector) Observe(jpegData []byte) (bool, float64, error) {
	img, err := jpeg.Decode(bytes.NewReader(jpegData))
	if err != nil {
		return false, 0, err
	}

	grid := downsampleLuma(img)
	if d.prevGrid == nil {
		d.prevGrid = grid
		return false, 0, nil
	}

	totalCells := 0
	changedCells := 0

	for gy := 0; gy < gridH; gy++ {
		ny := (float64(gy) + 0.5) / float64(gridH)
		for gx := 0; gx < gridW; gx++ {
			nx := (float64(gx) + 0.5) / float64(gridW)
			if !inZones(nx, ny, d.zones) {
				continue
			}
			totalCells++
			idx := gy*gridW + gx
			diff := int(grid[idx]) - int(d.prevGrid[idx])
			if diff < 0 {
				diff = -diff
			}
			if diff >= d.threshold {
				changedCells++
			}
		}
	}

	d.prevGrid = grid
	if totalCells == 0 {
		return false, 0, nil
	}

	pct := (float64(changedCells) / float64(totalCells)) * 100.0
	pct = math.Round(pct*100) / 100
	return pct >= d.areaPercent, pct, nil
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

func downsampleLuma(img image.Image) []uint8 {
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	grid := make([]uint8, gridW*gridH)
	if w <= 0 || h <= 0 {
		return grid
	}

	// Fast path for YCbCr (standard output of image/jpeg).
	if ycbcr, ok := img.(*image.YCbCr); ok {
		for gy := 0; gy < gridH; gy++ {
			y0 := b.Min.Y + (gy*h)/gridH
			y1 := b.Min.Y + ((gy+1)*h)/gridH
			if y1 <= y0 {
				y1 = y0 + 1
			}
			for gx := 0; gx < gridW; gx++ {
				x0 := b.Min.X + (gx*w)/gridW
				x1 := b.Min.X + ((gx+1)*w)/gridW
				if x1 <= x0 {
					x1 = x0 + 1
				}
				// Sample 2x2 points inside the cell for speed while smoothing noise.
				sx0 := x0 + (x1-x0)/4
				sx1 := x0 + ((x1-x0)*3)/4
				sy0 := y0 + (y1-y0)/4
				sy1 := y0 + ((y1-y0)*3)/4
				sum := int(ycbcr.Y[ycbcr.YOffset(sx0, sy0)]) +
					int(ycbcr.Y[ycbcr.YOffset(sx1, sy0)]) +
					int(ycbcr.Y[ycbcr.YOffset(sx0, sy1)]) +
					int(ycbcr.Y[ycbcr.YOffset(sx1, sy1)])
				grid[gy*gridW+gx] = uint8(sum >> 2)
			}
		}
		return grid
	}

	// Generic image fallback.
	for gy := 0; gy < gridH; gy++ {
		sy := b.Min.Y + ((gy*2+1)*h)/(gridH*2)
		for gx := 0; gx < gridW; gx++ {
			sx := b.Min.X + ((gx*2+1)*w)/(gridW*2)
			r, g, bl, _ := img.At(sx, sy).RGBA()
			luma := (19595*r + 38470*g + 7471*bl) >> 24
			grid[gy*gridW+gx] = uint8(luma)
		}
	}
	return grid
}
