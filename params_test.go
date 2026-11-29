package ximg_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResizeInvalidParameters(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name          string
		img           *ximg.Ximg
		width, height int
	}{
		{"negative width", positionImage(4, 4), -1, 5},
		{"negative height", positionImage(4, 4), 5, -1},
		{"empty image, auto width", ximg.NewRGBA(0, 0), 0, 5},
		{"empty image, auto height", ximg.NewRGBA(0, 0), 5, 0},
		{"flat image, auto width", ximg.NewRGBA(3, 0), 0, 5},
		{"thin image, auto height", ximg.NewRGBA(0, 3), 5, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.True(t, test.img.Resize(test.width, test.height).Bounds().Empty())
		})
	}
}

func TestResizeEmptyImageToExplicitSize(t *testing.T) {
	t.Parallel()

	res := ximg.NewRGBA(0, 0).Resize(3, 2)

	assert.Equal(t, ximg.NewRGBA(3, 2).Pix, res.Pix)
}

func TestConcatInvalidParameters(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name   string
		concat func(int, ...*ximg.Ximg) *ximg.Ximg
	}{
		{"vertical", ximg.ConcatV},
		{"horizontal", ximg.ConcatH},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			img := positionImage(4, 4)
			empty := ximg.NewRGBA(0, 0)

			assert.True(t, test.concat(0).Bounds().Empty(), "no image")
			assert.True(t, test.concat(4).Bounds().Empty(), "no image, explicit size")
			assert.True(t, test.concat(-1, img, img).Bounds().Empty(), "negative size")
			assert.True(t, test.concat(-1, img).Bounds().Empty(), "negative size, one image")
			assert.True(t, test.concat(0, nil).Bounds().Empty(), "nil image")
			assert.True(t, test.concat(4, empty, nil, empty).Bounds().Empty(), "nothing to draw")

			expected := test.concat(0, img, img)
			got := test.concat(0, nil, empty, img, ximg.NewRGBA(3, 0), img, nil)
			assert.Equal(t, expected.Bounds(), got.Bounds())
			assert.Equal(t, expected.Pix, got.Pix)
		})
	}
}

func TestNewFromRGBNilImage(t *testing.T) {
	t.Parallel()

	img := positionImage(2, 2)
	for _, channels := range [][3]*ximg.Ximg{{nil, img, img}, {img, nil, img}, {img, img, nil}} {
		res, err := ximg.NewFromRGB(channels[0], channels[1], channels[2])
		require.ErrorIs(t, err, ximg.ErrInputImageIsNil)
		assert.Nil(t, res)
	}
}

func TestApplyFilterInvalidKernel(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name   string
		kernel [][]float64
	}{
		{"nil", nil},
		{"empty", [][]float64{}},
		{"empty row", [][]float64{{}}},
		{"ragged", [][]float64{{1, 1, 1}, {1}, {1}}},
		{"single column", [][]float64{{1}, {1}, {1}}},
		{"single row", [][]float64{{1, 1, 1}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.True(t, positionImage(4, 4).ApplyFilter(test.kernel).Bounds().Empty())
		})
	}
}

func TestFromDataInvalidSize(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name  string
		build func() *ximg.Ximg
	}{
		{"float, too short", func() *ximg.Ximg { return ximg.FromFloat([]float64{1}, 2, 2) }},
		{"float, negative width", func() *ximg.Ximg { return ximg.FromFloat([]float64{1}, -1, 1) }},
		{"float, negative height", func() *ximg.Ximg { return ximg.FromFloat([]float64{1}, 1, -1) }},
		{"float, overflowing size", func() *ximg.Ximg {
			return ximg.FromFloat([]float64{1}, math.MaxInt/2+1, 2)
		}},
		{"float 2D, short column", func() *ximg.Ximg {
			return ximg.FromFloat2D([][]float32{{1, 1}, {1}})
		}},
		{"complex64, too short", func() *ximg.Ximg { return ximg.FromComplex([]complex64{1}, 2, 2) }},
		{"complex64 2D, short column", func() *ximg.Ximg {
			return ximg.FromComplex2D([][]complex64{{1, 1}, {1}})
		}},
		{"complex128, too short", func() *ximg.Ximg {
			return ximg.FromComplex128([]complex128{1}, 2, 2)
		}},
		{"complex128 2D, short column", func() *ximg.Ximg {
			return ximg.FromComplex128_2D([][]complex128{{1, 1}, {1}})
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.True(t, test.build().Bounds().Empty())
		})
	}
}

// Invalid parameters yield empty images, which must remain safe to chain.
func TestEmptyImageOperations(t *testing.T) {
	t.Parallel()

	for _, size := range [][2]int{{0, 0}, {0, 3}, {3, 0}} {
		img := ximg.NewRGBA(size[0], size[1])
		other := positionImage(2, 2)

		assert.NotPanics(t, func() {
			img.Clone().Red().Green().Blue().Grey().Gray().Invert().FlipH().FlipV()
			img.Normalize(0, 255).Contrast(0.5).Brightness(10).Hue(90).Rotate(30)
			img.ColorToAlpha(color.RGBA{}, 0).AlphaToColor(color.RGBA{}).RemoveAlpha()
			img.Blur().Gaussian7().Sobel().Sobel5().Sobel2().MaxPool(2)
			img.Merge(other, 0.5).Fuzion(0, 0, other)
			other.Merge(img, 0.5).Fuzion(0, 0, img)
			img.Split(2, 2)
			ximg.FFT2D(img.ToFloat64_2D())
			ximg.FFT(img.ToFloat32())
			ximg.Convolution1(img)
			ximg.Convolution2(img)
			ximg.Convolution3(img)
		}, "size %v", size)
	}
}

func TestFromDataExtraValuesIgnored(t *testing.T) {
	t.Parallel()

	white := color.RGBA{255, 255, 255, 255}

	flat := ximg.FromFloat([]float64{1, 1, 1}, 2, 1)
	assert.Equal(t, white, flat.At(1, 0))

	columns := ximg.FromFloat2D([][]float64{{1}, {1, 1}})
	assert.Equal(t, white, columns.At(1, 0))
}
