package ximg_test

import (
	"bytes"
	"image"
	"math"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// quarterTurns rotates img counterclockwise by turns × 90 degrees, pixel by pixel.
func quarterTurns(img *ximg.Ximg, turns int) *ximg.Ximg {
	w, h := img.Size()
	nw, nh := w, h
	if turns%2 == 1 {
		nw, nh = h, w
	}

	res := ximg.NewRGBA(nw, nh)
	for y := range nh {
		for x := range nw {
			source := []image.Point{
				{X: x, Y: y},
				{X: w - 1 - y, Y: x},
				{X: w - 1 - x, Y: h - 1 - y},
				{X: y, Y: h - 1 - x},
			}[turns]
			res.Set(x, y, img.At(source.X, source.Y))
		}
	}
	return res
}

func TestRotateQuarterTurnsAreExact(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		angle float64
		turns int
	}{
		{0, 0},
		{90, 1},
		{180, 2},
		{270, 3},
		{360, 0},
		{-90, 3},
		{-180, 2},
		{-270, 1},
		{450, 1},
		{360*100000 + 90, 1},
	}

	for _, size := range []image.Point{{X: 3, Y: 2}, {X: 5, Y: 5}, {X: 100, Y: 60}, {X: 641, Y: 360}} {
		img := positionImage(size.X, size.Y)
		for _, test := range tests {
			expected := quarterTurns(img, test.turns)
			res := img.Rotate(test.angle)

			require.Equal(t, expected.Bounds(), res.Bounds(), "size %v, angle %v", size, test.angle)
			assert.True(t, bytes.Equal(expected.Pix, res.Pix), "size %v, angle %v", size, test.angle)
		}
	}
}

func TestRotateIsCounterclockwise(t *testing.T) {
	t.Parallel()

	// A bright square on the right of the center.
	img := grayImage(41, 41, func(x, y int) uint8 {
		if x >= 32 && x <= 36 && y >= 18 && y <= 22 {
			return 255
		}
		return 0
	})

	res := img.Rotate(45)
	w, h := res.Size()
	var bright []image.Point
	for y := range h {
		for x := range w {
			if grayAt(res, x, y) > 200 {
				bright = append(bright, image.Pt(x, y))
			}
		}
	}

	require.NotEmpty(t, bright)
	for _, p := range bright {
		assert.Greater(t, p.X, w/2, "right of the center")
		assert.Less(t, p.Y, h/2, "above the center")
	}
}

func TestRotateNonFiniteAngle(t *testing.T) {
	t.Parallel()

	for _, angle := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		assert.True(t, positionImage(4, 4).Rotate(angle).Bounds().Empty(), "angle %v", angle)
	}
}
