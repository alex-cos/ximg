package ximg_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
)

func onePixel(c color.RGBA) *ximg.Ximg {
	img := ximg.NewRGBA(1, 1)
	img.Set(0, 0, c)
	return img
}

func pixel(img *ximg.Ximg) color.RGBA {
	r, g, b, a := img.RGBAAt(0, 0)
	return color.RGBA{r, g, b, a}
}

func TestInvertWithAlpha(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		input, expected color.RGBA
	}{
		{color.RGBA{10, 20, 30, 255}, color.RGBA{245, 235, 225, 255}},
		{color.RGBA{100, 0, 0, 128}, color.RGBA{28, 128, 128, 128}},
		{color.RGBA{0, 0, 0, 0}, color.RGBA{0, 0, 0, 0}},
	}

	for _, test := range tests {
		inverted := onePixel(test.input).Invert()
		assert.Equal(t, test.expected, pixel(inverted), "input %v", test.input)
		assert.Equal(t, test.input, pixel(inverted.Invert()), "input %v, inverted twice", test.input)
	}
}

func TestBrightnessWithAlpha(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		input    color.RGBA
		delta    int
		expected color.RGBA
	}{
		{color.RGBA{10, 200, 100, 255}, 100, color.RGBA{110, 255, 200, 255}},
		{color.RGBA{10, 200, 100, 255}, -50, color.RGBA{0, 150, 50, 255}},
		{color.RGBA{10, 200, 100, 255}, math.MaxInt, color.RGBA{255, 255, 255, 255}},
		{color.RGBA{10, 200, 100, 255}, math.MinInt, color.RGBA{0, 0, 0, 255}},
		{color.RGBA{100, 0, 0, 128}, 200, color.RGBA{128, 100, 100, 128}},
		{color.RGBA{100, 50, 0, 128}, -50, color.RGBA{75, 25, 0, 128}},
		{color.RGBA{0, 0, 0, 0}, 200, color.RGBA{0, 0, 0, 0}},
	}

	for _, test := range tests {
		res := onePixel(test.input).Brightness(test.delta)
		assert.Equal(t, test.expected, pixel(res), "input %v, delta %d", test.input, test.delta)
	}
}

func TestColorToAlphaClearsMatchingPixels(t *testing.T) {
	t.Parallel()

	white := color.RGBA{255, 255, 255, 255}
	red := color.RGBA{255, 0, 0, 255}
	blue := color.RGBA{0, 0, 100, 255}

	assert.Equal(t, color.RGBA{}, pixel(onePixel(white).ColorToAlpha(white, 0)))
	assert.Equal(t, red, pixel(onePixel(red).ColorToAlpha(white, 0)))

	overlay := onePixel(white).ColorToAlpha(white, 0)
	assert.Equal(t, blue, pixel(onePixel(blue).Fuzion(0, 0, overlay)))
}

func TestAlphaToColorComposites(t *testing.T) {
	t.Parallel()

	black := color.RGBA{0, 0, 0, 255}
	white := color.RGBA{255, 255, 255, 255}

	var tests = []struct {
		input, background, expected color.RGBA
	}{
		{color.RGBA{100, 0, 0, 128}, black, color.RGBA{100, 0, 0, 255}},
		{color.RGBA{100, 0, 0, 128}, white, color.RGBA{227, 127, 127, 255}},
		{color.RGBA{0, 0, 0, 0}, color.RGBA{10, 20, 30, 255}, color.RGBA{10, 20, 30, 255}},
		{color.RGBA{1, 2, 3, 255}, white, color.RGBA{1, 2, 3, 255}},
	}

	for _, test := range tests {
		res := onePixel(test.input).AlphaToColor(test.background)
		assert.Equal(t, test.expected, pixel(res), "input %v over %v", test.input, test.background)
	}
}

// A premultiplied color component cannot exceed alpha.
func TestAlphaOperationsKeepValidColors(t *testing.T) {
	t.Parallel()

	img := ximg.NewRGBA(256, 8)
	for x := range 256 {
		for y := range 8 {
			a := y * 36
			v := uint8(min(x, a))
			img.Set(x, y, color.RGBA{v, uint8(a), uint8(a / 2), uint8(a)})
		}
	}

	results := map[string]*ximg.Ximg{
		"Invert":          img.Invert(),
		"Brightness up":   img.Brightness(100),
		"Brightness down": img.Brightness(-100),
		"ColorToAlpha":    img.ColorToAlpha(color.RGBA{0, 0, 0, 255}, 0.5),
	}

	for name, res := range results {
		for x := range 256 {
			for y := range 8 {
				r, g, b, a := res.RGBAAt(x, y)
				assert.LessOrEqual(t, max(r, g, b), a, "%s, pixel (%d,%d)", name, x, y)
			}
		}
	}
}
