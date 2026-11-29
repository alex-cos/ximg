package ximg_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplitTiles(t *testing.T) {
	t.Parallel()

	img := positionImage(4, 4)
	tiles := img.Split(2, 2)
	require.Len(t, tiles, 4)

	origins := []image.Point{{X: 0, Y: 0}, {X: 0, Y: 2}, {X: 2, Y: 0}, {X: 2, Y: 2}}
	for i, tile := range tiles {
		assert.Equal(t, image.Rect(0, 0, 2, 2), tile.Bounds(), "tile %d", i)
		assertSameRegion(t, img, origins[i], tile)
		assertSameRegion(t, img, origins[i], tile.Clone())
		assertSameRegion(t, img, origins[i], tile.Invert().Invert())
	}
}

func TestSplitTilesDoNotShareSource(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name          string
		width, height int
	}{
		{"narrower than source", 4, 4},
		{"as wide as source", 2, 4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			img := positionImage(test.width, test.height)
			for _, tile := range img.Split(2, 2) {
				tile.Set(0, 0, color.RGBA{9, 9, 9, 255})
			}

			assert.Equal(t, positionImage(test.width, test.height).Pix, img.Pix)
		})
	}
}

func TestSplitKeepsGrayFlag(t *testing.T) {
	t.Parallel()

	for _, tile := range positionImage(4, 4).Gray().Split(2, 2) {
		assert.True(t, tile.IsGray())
	}
}

func TestSplitInvalidParameters(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name         string
		width, shift int
	}{
		{"zero shift", 2, 0},
		{"negative shift", 2, -1},
		{"zero width", 0, 2},
		{"negative width", -2, 2},
		{"wider than image", 8, 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Empty(t, positionImage(4, 4).Split(test.width, test.shift))
		})
	}
}

func TestNewFromSubImage(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name string
		rect image.Rectangle
	}{
		{"offset origin", image.Rect(1, 2, 3, 4)},
		{"zero origin, narrower than source", image.Rect(0, 0, 2, 3)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			src := positionImage(4, 4)
			img, err := ximg.New(src.SubImage(test.rect))
			require.NoError(t, err)

			assert.Equal(t, image.Rect(0, 0, test.rect.Dx(), test.rect.Dy()), img.Bounds())
			assertSameRegion(t, src, test.rect.Min, img)
			assertSameRegion(t, src, test.rect.Min, img.Clone())
		})
	}
}
