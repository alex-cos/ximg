package ximg_test

import (
	"fmt"
	"image"
	"image/color"
	"sync"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyVisitsEachPositionOnce(t *testing.T) {
	t.Parallel()

	for _, size := range []image.Point{{X: 5, Y: 0}, {X: 5, Y: 1}, {X: 1, Y: 2}, {X: 5, Y: 7}, {X: 5, Y: 64}} {
		for _, stride := range []int{-1, 0, 1, 2, 3, 100} {
			for _, workers := range []int{0, 1, 3, 5, 7, 100} {
				name := fmt.Sprintf("size %v, stride %d, workers %d", size, stride, workers)

				var mu sync.Mutex
				visits := map[image.Point]int{}
				record := func(_, _ *ximg.Ximg, x, y int) {
					mu.Lock()
					defer mu.Unlock()
					visits[image.Pt(x, y)]++
				}
				ximg.NewRGBA(size.X, size.Y).Apply(stride, record, &ximg.Options{Workers: workers})

				expected := map[image.Point]int{}
				step := max(stride, 1)
				for y := 0; y < size.Y; y += step {
					for x := 0; x < size.X; x += step {
						expected[image.Pt(x, y)] = 1
					}
				}
				assert.Equal(t, expected, visits, name)
			}
		}
	}
}

func TestMaxPoolValues(t *testing.T) {
	t.Parallel()

	const width, height = 40, 99
	value := func(x, y int) uint8 { return uint8((x*37 + y*91) % 251) }

	img := ximg.NewRGBA(width, height)
	for y := range height {
		for x := range width {
			v := value(x, y)
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}

	for _, size := range []int{1, 2, 3, 5, 7} {
		res := img.MaxPool(size)
		w, h := res.Size()
		require.Equal(t, width/size, w, "size %d", size)
		require.Equal(t, height/size, h, "size %d", size)

		for y := range h {
			for x := range w {
				expected := uint8(0)
				for j := range size {
					for i := range size {
						expected = max(expected, value(x*size+i, y*size+j))
					}
				}
				got, _, _ := res.RGBAt(x, y)
				assert.Equal(t, expected, got, "size %d, pixel (%d,%d)", size, x, y)
			}
		}
	}
}

func TestMaxPoolInvalidSize(t *testing.T) {
	t.Parallel()

	img := positionImage(4, 4)
	for _, size := range []int{0, -2} {
		assertSameRegion(t, img, image.Point{}, img.MaxPool(size))
	}
}
