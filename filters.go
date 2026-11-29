package ximg

import (
	"image"
	"image/color"
	"math"
)

var (
	// BlurFilter is a 3×3 averaging kernel.
	BlurFilter = [][]float64{
		{1.0 / 9.0, 1.0 / 9.0, 1.0 / 9.0},
		{1.0 / 9.0, 1.0 / 9.0, 1.0 / 9.0},
		{1.0 / 9.0, 1.0 / 9.0, 1.0 / 9.0},
	}
	// SharpenFilter is a 3×3 sharpening kernel.
	SharpenFilter = [][]float64{
		{0.0, -0.5, 0.0},
		{-0.5, 3.0, -0.5},
		{0.0, -0.5, 0.0},
	}
	// Sharpen2Filter is a stronger 3×3 sharpening kernel.
	Sharpen2Filter = [][]float64{
		{0.0, -1.0, 0.0},
		{-1.0, 5.0, -1.0},
		{0.0, -1.0, 0.0},
	}
	// LaplacianFilter is a 3×3 Laplacian edge detection kernel.
	LaplacianFilter = [][]float64{
		{-1.0, -1.0, -1.0},
		{-1.0, 8.0, -1.0},
		{-1.0, -1.0, -1.0},
	}
	// Gaussian5Filter is a 5×5 Gaussian blur kernel.
	Gaussian5Filter = [][]float64{
		{2.0 / 159, 4.0 / 159, 5.0 / 159, 4.0 / 159, 2.0 / 159},
		{4.0 / 159, 9.0 / 159, 12.0 / 159, 9.0 / 159, 4.0 / 159},
		{5.0 / 159, 12.0 / 159, 15.0 / 159, 12.0 / 159, 5.0 / 159},
		{4.0 / 159, 9.0 / 159, 12.0 / 159, 9.0 / 159, 4.0 / 159},
		{2.0 / 159, 4.0 / 159, 5.0 / 159, 4.0 / 159, 2.0 / 159},
	}
	// Gaussian7Filter is a 7×7 Gaussian blur kernel.
	Gaussian7Filter = [][]float64{
		{0.00000067, 0.00002292, 0.00019117, 0.00038771, 0.00019117, 0.00002292, 0.00000067},
		{0.00002292, 0.00078633, 0.00655965, 0.01330373, 0.00655965, 0.00078633, 0.00002292},
		{0.00019117, 0.00655965, 0.05472157, 0.11098164, 0.05472157, 0.00655965, 0.00019117},
		{0.00038771, 0.01330373, 0.11098164, 0.22508352, 0.11098164, 0.01330373, 0.00038771},
		{0.00019117, 0.00655965, 0.05472157, 0.11098164, 0.05472157, 0.00655965, 0.00019117},
		{0.00002292, 0.00078633, 0.00655965, 0.01330373, 0.00655965, 0.00078633, 0.00002292},
		{0.00000067, 0.00002292, 0.00019117, 0.00038771, 0.00019117, 0.00002292, 0.00000067},
	}
	// EdgeDetectFilter is a 3×3 Laplacian-like edge detection kernel.
	EdgeDetectFilter = [][]float64{
		{-1.5, -1.5, -1.5},
		{-1.5, 12, -1.5},
		{-1.5, -1.5, -1.5},
	}
	// EdgeDetectHFilter is a 3×3 horizontal edge detection kernel.
	EdgeDetectHFilter = [][]float64{
		{-1, -1, -1},
		{2, 2, 2},
		{-1, -1, -1},
	}
	// EdgeDetectVFilter is a 3×3 vertical edge detection kernel.
	EdgeDetectVFilter = [][]float64{
		{-1, 2, -1},
		{-1, 2, -1},
		{-1, 2, -1},
	}
	// EdgeDetectD1Filter is a 3×3 diagonal (top-left to bottom-right) edge detection kernel.
	EdgeDetectD1Filter = [][]float64{
		{2, -1, -1},
		{-1, 2, -1},
		{-1, -1, 2},
	}
	// EdgeDetectD2Filter is a 3×3 diagonal (top-right to bottom-left) edge detection kernel.
	EdgeDetectD2Filter = [][]float64{
		{-1, -1, 2},
		{-1, 2, -1},
		{2, -1, -1},
	}
	// SobelHFilter is a 3×3 Sobel kernel responding to horizontal edges.
	SobelHFilter = [][]float64{
		{-1, -2, -1},
		{0, 0, 0},
		{1, 2, 1},
	}
	// SobelVFilter is a 3×3 Sobel kernel responding to vertical edges.
	SobelVFilter = [][]float64{
		{-1, 0, 1},
		{-2, 0, 2},
		{-1, 0, 1},
	}
	// Sobel5HFilter is a 5×5 Sobel kernel responding to horizontal edges.
	Sobel5HFilter = [][]float64{
		{1, 4, 6, 4, 1},
		{2, 8, 12, 8, 2},
		{0, 0, 0, 0, 0},
		{-2, -8, -12, -8, -2},
		{-1, -4, -6, -4, -1},
	}
	// Sobel5VFilter is a 5×5 Sobel kernel responding to vertical edges.
	Sobel5VFilter = [][]float64{
		{1, 2, 0, -2, -1},
		{4, 8, 0, -8, -4},
		{6, 12, 0, -12, -6},
		{4, 8, 0, -8, -4},
		{1, 2, 0, -2, -1},
	}
)

// ApplyFilter applies a convolution filter to the image.
// The kernel is indexed as filter[row][column], so it applies as it is written.
// It must be square and not empty, otherwise the result is an empty image.
func (img *Ximg) ApplyFilter(filter [][]float64) *Ximg {
	if !isSquare(filter) {
		return NewRGBA(0, 0)
	}
	w, h := img.Size()
	filterSize := len(filter)

	f := func(src *Ximg, dst *Ximg, x int, y int) {
		fr := float64(0.0)
		fg := float64(0.0)
		fb := float64(0.0)
		a := src.AlphaAt(x, y)
		for i := range filterSize {
			for j := range filterSize {
				k := x - (filterSize / 2) + j
				l := y - (filterSize / 2) + i
				if k >= 0 && k < w && l >= 0 && l < h {
					r, g, b := src.RGBAt(k, l)
					fr += filter[i][j] * float64(r)
					if !img.IsGray() {
						fg += filter[i][j] * float64(g)
						fb += filter[i][j] * float64(b)
					}
				}
			}
		}
		fr = math.Min(255.0, math.Max(0.0, fr))
		if img.IsGray() {
			fg = fr
			fb = fr
		} else {
			fg = math.Min(255.0, math.Max(0.0, fg))
			fb = math.Min(255.0, math.Max(0.0, fb))
		}
		dst.Set(x, y, color.RGBA{uint8(fr), uint8(fg), uint8(fb), a})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// Blur applies a 3×3 box blur.
func (img *Ximg) Blur() *Ximg {
	return img.ApplyFilter(BlurFilter)
}

// Sharpen applies a 3×3 sharpen filter.
func (img *Ximg) Sharpen() *Ximg {
	return img.ApplyFilter(SharpenFilter)
}

// Sharpen2 applies a stronger 3×3 sharpen filter.
func (img *Ximg) Sharpen2() *Ximg {
	return img.ApplyFilter(Sharpen2Filter)
}

// Gaussian5 applies a 5×5 Gaussian blur.
func (img *Ximg) Gaussian5() *Ximg {
	return img.ApplyFilter(Gaussian5Filter)
}

// Gaussian7 applies a 7×7 Gaussian blur.
func (img *Ximg) Gaussian7() *Ximg {
	return img.ApplyFilter(Gaussian7Filter)
}

// EdgeDetect applies a 3×3 Laplacian edge detection filter.
func (img *Ximg) EdgeDetect() *Ximg {
	return img.ApplyFilter(EdgeDetectFilter)
}

// EdgeDetectH detects horizontal edges with a 3×3 filter.
func (img *Ximg) EdgeDetectH() *Ximg {
	return img.ApplyFilter(EdgeDetectHFilter)
}

// EdgeDetectV detects vertical edges with a 3×3 filter.
func (img *Ximg) EdgeDetectV() *Ximg {
	return img.ApplyFilter(EdgeDetectVFilter)
}

// EdgeDetectD1 detects diagonal edges (top-left to bottom-right).
func (img *Ximg) EdgeDetectD1() *Ximg {
	return img.ApplyFilter(EdgeDetectD1Filter)
}

// EdgeDetectD2 detects diagonal edges (top-right to bottom-left).
func (img *Ximg) EdgeDetectD2() *Ximg {
	return img.ApplyFilter(EdgeDetectD2Filter)
}

// SobelH applies a 3×3 horizontal Sobel filter.
func (img *Ximg) SobelH() *Ximg {
	return img.ApplyFilter(SobelHFilter)
}

// SobelV applies a 3×3 vertical Sobel filter.
func (img *Ximg) SobelV() *Ximg {
	return img.ApplyFilter(SobelVFilter)
}

// Sobel5H applies a 5×5 horizontal Sobel filter.
func (img *Ximg) Sobel5H() *Ximg {
	return img.ApplyFilter(Sobel5HFilter)
}

// Sobel5V applies a 5×5 vertical Sobel filter.
func (img *Ximg) Sobel5V() *Ximg {
	return img.ApplyFilter(Sobel5VFilter)
}

// Sobel applies 3×3 horizontal and vertical Sobel filters and combines them by magnitude.
// Each channel of the opaque result is scaled so that its strongest edge reaches 255.
func (img *Ximg) Sobel() *Ximg {
	return img.applySobel(SobelHFilter, SobelVFilter)
}

// Sobel5 applies 5×5 horizontal and vertical Sobel filters and combines them by magnitude.
// Each channel of the opaque result is scaled so that its strongest edge reaches 255.
func (img *Ximg) Sobel5() *Ximg {
	return img.applySobel(Sobel5HFilter, Sobel5VFilter)
}

// Sobel2 applies 3×3 Sobel with non-maximum suppression (Canny-like thinning):
// it keeps the gradient magnitudes that are a local maximum along the gradient.
// The result is grayscale, keeps the alpha channel and has a black one pixel border.
func (img *Ximg) Sobel2() *Ximg {
	w, h := img.Size()
	magnitudes := make([]float64, w*h)
	steps := make([]image.Point, w*h)

	gray := img.Gray()
	ximg := gray.Apply(1, func(src, _ *Ximg, x, y int) {
		gy := src.kernelResponse(SobelHFilter, x, y)[0]
		gx := src.kernelResponse(SobelVFilter, x, y)[0]
		magnitudes[x+w*y] = math.Hypot(gx, gy)
		steps[x+w*y] = gradientStep(gx, gy)
	}, nil)

	thinned, peak := suppressNonMaxima(magnitudes, steps, w, h)
	for y := range h {
		for x := range w {
			alpha := gray.AlphaAt(x, y)
			v := scaleByAlpha(scaleToPeak(thinned[x+w*y], peak), alpha)
			ximg.Set(x, y, color.RGBA{v, v, v, alpha})
		}
	}
	ximg.isGray = true

	return ximg
}

// ----------------------------------------------------------------------------
// Unexported functions
// ----------------------------------------------------------------------------

// applySobel combines two derivative kernels by magnitude, channel by channel.
func (img *Ximg) applySobel(hKernel, vKernel [][]float64) *Ximg {
	w, h := img.Size()
	magnitudes := make([][3]float64, w*h)

	ximg := img.Apply(1, func(src, _ *Ximg, x, y int) {
		gy := src.kernelResponse(hKernel, x, y)
		gx := src.kernelResponse(vKernel, x, y)
		for c := range gx {
			magnitudes[x+w*y][c] = math.Hypot(gx[c], gy[c])
		}
	}, nil)

	var peaks [3]float64
	for _, magnitude := range magnitudes {
		for c := range peaks {
			peaks[c] = max(peaks[c], magnitude[c])
		}
	}
	for y := range h {
		for x := range w {
			magnitude := magnitudes[x+w*y]
			ximg.Set(x, y, color.RGBA{
				scaleToPeak(magnitude[0], peaks[0]),
				scaleToPeak(magnitude[1], peaks[1]),
				scaleToPeak(magnitude[2], peaks[2]),
				255,
			})
		}
	}
	ximg.isGray = img.isGray

	return ximg
}

// kernelResponse returns the response of the kernel at (x, y) for the red, green
// and blue channels. Unlike ApplyFilter it keeps negative values, and it repeats
// the border pixels outwards so that the border of the image is not seen as an edge.
func (img *Ximg) kernelResponse(kernel [][]float64, x, y int) [3]float64 {
	w, h := img.Size()
	half := len(kernel) / 2

	var sum [3]float64
	for i, row := range kernel {
		for j, weight := range row {
			offset := img.PixOffset(min(max(x-half+j, 0), w-1), min(max(y-half+i, 0), h-1))
			for c := range sum {
				sum[c] += weight * float64(img.Pix[offset+c])
			}
		}
	}

	return sum
}

// gradientStep returns the offset to the neighbour lying along the gradient (gx, gy),
// the opposite neighbour being at the opposite offset.
func gradientStep(gx, gy float64) image.Point {
	angle := math.Atan2(gy, gx) * 180.0 / math.Pi
	if angle < 0 {
		angle += 180.0
	}

	switch {
	case angle < 22.5 || angle >= 157.5:
		return image.Pt(1, 0)
	case angle < 67.5:
		return image.Pt(1, 1)
	case angle < 112.5:
		return image.Pt(0, 1)
	default:
		return image.Pt(-1, 1)
	}
}

// suppressNonMaxima zeroes the magnitudes that are not a local maximum along their
// gradient, as well as the one pixel border. It also returns the highest value kept.
func suppressNonMaxima(magnitudes []float64, steps []image.Point, w, h int) ([]float64, float64) {
	thinned := make([]float64, len(magnitudes))
	peak := 0.0
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			i := x + w*y
			next := steps[i].X + w*steps[i].Y
			// Being strict on one side keeps a single pixel of a two pixel wide maximum.
			if magnitudes[i] >= magnitudes[i-next] && magnitudes[i] > magnitudes[i+next] {
				thinned[i] = magnitudes[i]
				peak = max(peak, magnitudes[i])
			}
		}
	}

	return thinned, peak
}
