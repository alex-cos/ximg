package ximg_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
)

// stepImage is dark on one side of an edge and bright on the other.
func stepImage(width, height int, dark, bright uint8, isBright func(x, y int) bool) *ximg.Ximg {
	return grayImage(width, height, func(x, y int) uint8 {
		if isBright(x, y) {
			return bright
		}
		return dark
	})
}

func TestSobelDetectsBothPolarities(t *testing.T) {
	t.Parallel()

	var edges = []struct {
		name     string
		isBright func(x, y int) bool
		edge     image.Point
	}{
		{"bright right", func(x, _ int) bool { return x >= 8 }, image.Pt(8, 3)},
		{"bright left", func(x, _ int) bool { return x < 8 }, image.Pt(8, 3)},
		{"bright bottom", func(_, y int) bool { return y >= 8 }, image.Pt(3, 8)},
		{"bright top", func(_, y int) bool { return y < 8 }, image.Pt(3, 8)},
	}
	filters := map[string]filterFunc{"Sobel": (*ximg.Ximg).Sobel, "Sobel5": (*ximg.Ximg).Sobel5}

	for filterName, filter := range filters {
		for _, test := range edges {
			t.Run(filterName+", "+test.name, func(t *testing.T) {
				t.Parallel()

				res := filter(stepImage(16, 16, 0, 200, test.isBright))

				assert.Equal(t, uint8(255), grayAt(res, test.edge.X, test.edge.Y), "edge")
				assert.Zero(t, grayAt(res, 3, 3), "flat area")
				assert.Equal(t, uint8(255), res.AlphaAt(3, 3))
			})
		}
	}
}

func TestSobelUniformImageHasNoEdge(t *testing.T) {
	t.Parallel()

	filters := map[string]filterFunc{
		"Sobel":  (*ximg.Ximg).Sobel,
		"Sobel5": (*ximg.Ximg).Sobel5,
		"Sobel2": (*ximg.Ximg).Sobel2,
	}
	uniform := grayImage(8, 6, func(_, _ int) uint8 { return 200 })
	black := grayImage(8, 6, func(_, _ int) uint8 { return 0 })

	for name, filter := range filters {
		assert.Equal(t, black.Pix, filter(uniform).Pix, name)
	}
}

func TestSobelMagnitudeIsProportional(t *testing.T) {
	t.Parallel()

	// Both derivatives are strong at the corner of a bright square.
	corner := stepImage(9, 9, 0, 255, func(x, y int) bool { return x >= 4 && y >= 4 })
	res := corner.Sobel()
	assert.Equal(t, uint8(255), grayAt(res, 4, 4), "strongest edge")
	// 1020 for a straight edge, against 1020 × 3/4 × √2 at the corner.
	assert.InDelta(t, 240, grayAt(res, 4, 7), 1, "straight edge")

	// A step of 20 weighs a fifth of a step of 100.
	steps := grayImage(18, 5, func(x, _ int) uint8 {
		switch {
		case x < 6:
			return 0
		case x < 12:
			return 100
		default:
			return 120
		}
	})
	res = steps.Sobel()
	assert.Equal(t, uint8(255), grayAt(res, 6, 2), "strong edge")
	assert.Equal(t, uint8(51), grayAt(res, 12, 2), "weak edge")
}

func TestSobelProcessesChannelsSeparately(t *testing.T) {
	t.Parallel()

	img := ximg.NewRGBA(8, 8)
	for y := range 8 {
		for x := range 8 {
			img.Set(x, y, color.RGBA{uint8(x/4) * 200, 90, 90, 255})
		}
	}

	assert.Equal(t, color.RGBA{255, 0, 0, 255}, img.Sobel().At(4, 4))
}

func TestSobel2KeepsOnePixelPerStraightEdge(t *testing.T) {
	t.Parallel()

	const size = 16

	var tests = []struct {
		name       string
		isBright   func(x, y int) bool
		coordinate func(x, y int) int
	}{
		{"bright right", func(x, _ int) bool { return x >= 8 }, func(x, _ int) int { return x }},
		{"bright left", func(x, _ int) bool { return x < 8 }, func(x, _ int) int { return x }},
		{"bright bottom", func(_, y int) bool { return y >= 8 }, func(_, y int) int { return y }},
		{"bright top", func(_, y int) bool { return y < 8 }, func(_, y int) int { return y }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			res := stepImage(size, size, 100, 200, test.isBright).Sobel2()

			assert.True(t, res.IsGray())
			expected := grayImage(size, size, func(x, y int) uint8 {
				onBorder := x == 0 || y == 0 || x == size-1 || y == size-1
				if !onBorder && test.coordinate(x, y) == 8 {
					return 255
				}
				return 0
			})
			assert.Equal(t, expected.Pix, res.Pix)
		})
	}
}

func TestSobel2FollowsDiagonalEdges(t *testing.T) {
	t.Parallel()

	const size = 12

	var tests = []struct {
		name string
		// distance is 0 or 1 on the two pixel lines closest to the edge.
		distance func(x, y int) int
	}{
		{"from top-left to bottom-right", func(x, y int) int { return x - y }},
		{"from top-right to bottom-left", func(x, y int) int { return x + y - (size - 1) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			img := stepImage(size, size, 0, 200, func(x, y int) bool { return test.distance(x, y) > 0 })
			res := img.Sobel2()

			for y := 2; y < size-2; y++ {
				for x := 2; x < size-2; x++ {
					d := test.distance(x, y)
					assert.Equal(t, d == 0 || d == 1, grayAt(res, x, y) > 0, "pixel (%d,%d)", x, y)
				}
			}
		})
	}
}

func TestSobel2KeepsAlpha(t *testing.T) {
	t.Parallel()

	img := ximg.NewRGBA(8, 8)
	for y := range 8 {
		for x := range 8 {
			v := uint8(40 + x/4*80)
			img.Set(x, y, color.RGBA{v, v, v, 128})
		}
	}
	res := img.Sobel2()

	assert.Equal(t, color.RGBA{128, 128, 128, 128}, res.At(4, 4), "edge")
	assert.Equal(t, color.RGBA{0, 0, 0, 128}, res.At(2, 4), "flat area")
}
