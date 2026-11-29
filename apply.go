package ximg

import (
	"runtime"
	"sync"
)

// Apply applies a function to every pixel (or every stride-th pixel) in parallel.
// applyFunc is called once for each position (x, y) of the image where x and y
// are multiples of stride. A stride lower than 1 is treated as 1.
// The returned image measures (width/stride) × (height/stride).
func (img *Ximg) Apply(stride int, applyFunc ApplyFunc, opts *Options) *Ximg {
	w, h := img.Size()
	s := max(stride, 1)
	ximg := NewRGBA(w/s, h/s)

	nbWorkers := runtime.GOMAXPROCS(0)
	if opts != nil && opts.Workers > 0 {
		nbWorkers = opts.Workers
	}

	// The workers share out the visited rows rather than the pixel rows, so that
	// each of them starts on a multiple of the stride.
	rows := h / s
	if h%s != 0 {
		rows++
	}
	nbWorkers = min(nbWorkers, rows)

	wg := sync.WaitGroup{}
	for i := range nbWorkers {
		first := i * rows / nbWorkers
		last := (i + 1) * rows / nbWorkers
		wg.Go(func() {
			for row := first; row < last; row++ {
				for x := 0; x < w; x += s {
					applyFunc(img, ximg, x, row*s)
				}
			}
		})
	}
	wg.Wait()

	return ximg
}
