package ximg_test

import (
	"image"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
)

// A size of 0 keeps the width of the first image for ConcatV, its height for ConcatH.
func TestConcatDefaultSize(t *testing.T) {
	t.Parallel()

	wide := positionImage(40, 10)
	tall := positionImage(10, 20)

	var tests = []struct {
		name     string
		res      *ximg.Ximg
		expected image.Rectangle
	}{
		{"horizontal", ximg.ConcatH(0, wide, wide), image.Rect(0, 0, 80, 10)},
		{"horizontal, resized", ximg.ConcatH(0, wide, tall), image.Rect(0, 0, 45, 10)},
		{"vertical", ximg.ConcatV(0, tall, tall), image.Rect(0, 0, 10, 40)},
		{"vertical, resized", ximg.ConcatV(0, tall, wide), image.Rect(0, 0, 10, 22)},
	}

	for _, test := range tests {
		assert.Equal(t, test.expected, test.res.Bounds(), test.name)
	}

	res := ximg.ConcatH(0, wide, wide)
	assertSameRegion(t, res, image.Pt(0, 0), wide)
	assertSameRegion(t, res, image.Pt(40, 0), wide)
}
