package ximg_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
)

func grayLevels(img *ximg.Ximg) []uint8 {
	w, _ := img.Size()
	levels := make([]uint8, w)
	for x := range w {
		levels[x] = grayAt(img, x, 0)
	}
	return levels
}

func TestGrayKeepsNeutralLevels(t *testing.T) {
	t.Parallel()

	img := grayImage(256, 1, func(x, _ int) uint8 { return uint8(x) })

	assert.Equal(t, img.Pix, img.Gray().Pix)
}

func TestGrayWeights(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		input    color.RGBA
		expected uint8
	}{
		{color.RGBA{255, 0, 0, 255}, 76},
		{color.RGBA{0, 255, 0, 255}, 150},
		{color.RGBA{0, 0, 255, 255}, 29},
		{color.RGBA{255, 255, 255, 255}, 255},
		{color.RGBA{128, 128, 128, 128}, 128},
	}

	for _, test := range tests {
		res := onePixel(test.input).Gray()
		assert.Equal(t, color.RGBA{test.expected, test.expected, test.expected, test.input.A},
			pixel(res), "input %v", test.input)
	}
}

func TestFloatRoundTripIsExact(t *testing.T) {
	t.Parallel()

	img := grayImage(256, 1, func(x, _ int) uint8 { return uint8(x) })

	assert.Equal(t, img.Pix, ximg.FromFloat(img.ToFloat32(), 256, 1).Pix)
	assert.Equal(t, img.Pix, ximg.FromFloat(img.ToFloat64(), 256, 1).Pix)
}

func TestFromFloatClampsValues(t *testing.T) {
	t.Parallel()

	data := []float64{-0.5, 1.5, 2, math.NaN(), math.Inf(1), math.Inf(-1), 0, 0.5, 1, -1e300, 1e300}
	expected := []uint8{0, 255, 255, 0, 255, 0, 0, 128, 255, 0, 255}

	assert.Equal(t, expected, grayLevels(ximg.FromFloat(data, len(data), 1)))

	data32 := make([]float32, len(data))
	columns := make([][]float64, len(data))
	for i, v := range data {
		data32[i] = float32(v)
		columns[i] = []float64{v}
	}
	assert.Equal(t, expected, grayLevels(ximg.FromFloat(data32, len(data), 1)))
	assert.Equal(t, expected, grayLevels(ximg.FromFloat2D(columns)))
}

func TestNormalizeRanges(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name             string
		input            []uint8
		minimum, maximum uint8
		expected         []uint8
	}{
		{"full range", []uint8{50, 100, 150}, 0, 255, []uint8{0, 127, 255}},
		{"inverted full range", []uint8{0, 128, 255}, 255, 0, []uint8{255, 127, 0}},
		{"inverted range", []uint8{50, 100}, 200, 10, []uint8{200, 10}},
		{"single value range", []uint8{50, 100}, 100, 100, []uint8{100, 100}},
		{"constant image", []uint8{70, 70}, 200, 10, []uint8{200, 200}},
	}

	for _, test := range tests {
		img := grayImage(len(test.input), 1, func(x, _ int) uint8 { return test.input[x] })

		res := img.Normalize(test.minimum, test.maximum)

		assert.Equal(t, test.expected, grayLevels(res), test.name)
	}
}
