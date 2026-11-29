package ximg_test

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTest(t *testing.T) {
	t.Helper()

	err := os.MkdirAll("output", 0750)
	require.NoError(t, err)
}

// positionImage returns an image whose pixel colors depend on their position,
// so that a read at the wrong place is detected.
func positionImage(width, height int) *ximg.Ximg {
	img := ximg.NewRGBA(width, height)
	for y := range height {
		for x := range width {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), uint8(x*7 + y*13), 255})
		}
	}
	return img
}

// assertSameRegion checks that got holds the pixels of src starting at origin.
func assertSameRegion(t *testing.T, src *ximg.Ximg, origin image.Point, got *ximg.Ximg) {
	t.Helper()

	w, h := got.Size()
	for y := range h {
		for x := range w {
			assert.Equal(t, src.At(origin.X+x, origin.Y+y), got.At(x, y), "pixel (%d,%d)", x, y)
		}
	}
}
