package ximg_test

import (
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
)

type filterFunc = func(*ximg.Ximg) *ximg.Ximg

// lineImage draws a bright line on a black 7×7 image.
func lineImage(onLine func(x, y int) bool) *ximg.Ximg {
	return grayImage(7, 7, func(x, y int) uint8 {
		if onLine(x, y) {
			return 60
		}
		return 0
	})
}

func TestApplyFilterKernelIsReadByRows(t *testing.T) {
	t.Parallel()

	rightNeighbour := [][]float64{
		{0, 0, 0},
		{0, 0, 1},
		{0, 0, 0},
	}
	img := positionImage(5, 4)
	res := img.ApplyFilter(rightNeighbour)

	for y := range 4 {
		for x := range 4 {
			assert.Equal(t, img.At(x+1, y), res.At(x, y), "pixel (%d,%d)", x, y)
		}
	}
}

func TestEdgeDetectDirections(t *testing.T) {
	t.Parallel()

	horizontal := lineImage(func(_, y int) bool { return y == 3 })
	vertical := lineImage(func(x, _ int) bool { return x == 3 })
	// From top-left to bottom-right, then from top-right to bottom-left.
	diagonal1 := lineImage(func(x, y int) bool { return x == y })
	diagonal2 := lineImage(func(x, y int) bool { return x+y == 6 })

	var tests = []struct {
		name             string
		filter           filterFunc
		detected, others *ximg.Ximg
	}{
		{"EdgeDetectH", (*ximg.Ximg).EdgeDetectH, horizontal, vertical},
		{"EdgeDetectV", (*ximg.Ximg).EdgeDetectV, vertical, horizontal},
		{"EdgeDetectD1", (*ximg.Ximg).EdgeDetectD1, diagonal1, diagonal2},
		{"EdgeDetectD2", (*ximg.Ximg).EdgeDetectD2, diagonal2, diagonal1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, uint8(255), grayAt(test.filter(test.detected), 3, 3))
			assert.Equal(t, uint8(0), grayAt(test.filter(test.others), 3, 3))
		})
	}
}

// SobelH responds to horizontal edges and SobelV to vertical ones. The expected
// polarity differs between the 3×3 and the 5×5 kernels.
func TestSobelDerivativeDirections(t *testing.T) {
	t.Parallel()

	step := func(coordinate int, before, after uint8) uint8 {
		if coordinate < 4 {
			return before
		}
		return after
	}
	darkTop := grayImage(8, 8, func(_, y int) uint8 { return step(y, 0, 40) })
	darkLeft := grayImage(8, 8, func(x, _ int) uint8 { return step(x, 0, 40) })
	brightTop := grayImage(8, 8, func(_, y int) uint8 { return step(y, 40, 0) })
	brightLeft := grayImage(8, 8, func(x, _ int) uint8 { return step(x, 40, 0) })

	var tests = []struct {
		name             string
		filter           filterFunc
		detected, others *ximg.Ximg
	}{
		{"SobelH", (*ximg.Ximg).SobelH, darkTop, darkLeft},
		{"SobelV", (*ximg.Ximg).SobelV, darkLeft, darkTop},
		{"Sobel5H", (*ximg.Ximg).Sobel5H, brightTop, brightLeft},
		{"Sobel5V", (*ximg.Ximg).Sobel5V, brightLeft, brightTop},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Positive(t, grayAt(test.filter(test.detected), 4, 4))
			assert.Zero(t, grayAt(test.filter(test.others), 4, 4))
		})
	}
}
