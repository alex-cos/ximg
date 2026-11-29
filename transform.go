package ximg

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
)

// Resize resizes the image. Set width or height to 0 to preserve aspect ratio.
// It returns an empty image if a dimension is negative, or if the aspect ratio
// is needed while the image is empty.
func (img *Ximg) Resize(width, height int) *Ximg {
	keepRatio := width == 0 || height == 0
	if width < 0 || height < 0 || (keepRatio && img.Bounds().Empty()) {
		return NewRGBA(0, 0)
	}
	w, h := img.Size()
	if width == 0 {
		width = w * height / h
	} else if height == 0 {
		height = h * width / w
	}
	ximg := NewRGBA(width, height)

	draw.CatmullRom.Scale(
		ximg,
		ximg.Bounds(),
		&img.RGBA,
		img.Bounds(),
		draw.Src,
		nil,
	)

	return ximg
}

// Split extracts square sub-images of the given width with the given stride.
// It returns no image if width or shift is not positive.
func (img *Ximg) Split(width, shift int) []*Ximg {
	images := []*Ximg{}
	if width <= 0 || shift <= 0 {
		return images
	}
	w, h := img.Size()
	if ((w == width) && (h == shift)) || ((w == shift) && (h == width)) {
		images = append(images, img)
		return images
	}
	for x := 0; x <= (w - width); x += shift {
		for y := 0; y <= (h - width); y += shift {
			r := image.Rectangle{
				Min: image.Point{X: x, Y: y},
				Max: image.Point{X: x + width, Y: y + width},
			}
			images = append(images, &Ximg{
				RGBA:   *copyToRGBA(img.SubImage(r)),
				isGray: img.isGray,
			})
		}
	}

	return images
}

// Red extracts the red channel as a grayscale image.
func (img *Ximg) Red() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, _, _ := src.RGBAt(x, y)
		dst.Set(x, y, color.RGBA{r, r, r, 255})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = true

	return ximg
}

// Green extracts the green channel as a grayscale image.
func (img *Ximg) Green() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		_, g, _ := src.RGBAt(x, y)
		dst.Set(x, y, color.RGBA{g, g, g, 255})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = true

	return ximg
}

// Blue extracts the blue channel as a grayscale image.
func (img *Ximg) Blue() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		_, _, b := src.RGBAt(x, y)
		dst.Set(x, y, color.RGBA{b, b, b, 255})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = true

	return ximg
}

// Grey converts to grayscale using equal weights (R+G+B)/3.
func (img *Ximg) Grey() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		grey := uint8((float64(r) + float64(g) + float64(b)) / 3.0)
		dst.Set(x, y, color.RGBA{grey, grey, grey, a})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = true

	return ximg
}

// Gray converts to grayscale using ITU-R BT.601 luminance weights.
func (img *Ximg) Gray() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		// Weights in thousandths, which sum to 1000, rounded to the nearest level.
		grey := clampU8((299*int(r) + 587*int(g) + 114*int(b) + 500) / 1000)
		dst.Set(x, y, color.RGBA{grey, grey, grey, a})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = true

	return ximg
}

// Invert inverts all color channels while preserving alpha.
func (img *Ximg) Invert() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		// Colors are premultiplied by alpha, so white is (a, a, a).
		color := color.RGBA{
			a - min(r, a),
			a - min(g, a),
			a - min(b, a),
			a,
		}
		dst.Set(x, y, color)
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// FlipH flips the image horizontally.
func (img *Ximg) FlipH() *Ximg {
	w, _ := img.Size()
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt((w-1)-x, y)
		color := color.RGBA{r, g, b, a}
		dst.Set(x, y, color)
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// FlipV flips the image vertically.
func (img *Ximg) FlipV() *Ximg {
	_, h := img.Size()
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, (h-1)-y)
		color := color.RGBA{r, g, b, a}
		dst.Set(x, y, color)
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// MaxPool applies max pooling with the given increment.
// An increment lower than 1 is treated as 1.
func (img *Ximg) MaxPool(incr int) *Ximg {
	incr = max(incr, 1)
	w, h := img.Size()
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		fr := float64(0.0)
		fg := float64(0.0)
		fb := float64(0.0)
		for i := range incr {
			for j := range incr {
				k := x + i
				l := y + j
				if k >= 0 && k < w && l >= 0 && l < h {
					r, g, b := src.RGBAt(k, l)
					fr = math.Max(fr, float64(r))
					fg = math.Max(fg, float64(g))
					fb = math.Max(fb, float64(b))
				}
			}
		}
		dst.Set(x/incr, y/incr, color.RGBA{uint8(fr), uint8(fg), uint8(fb), 255})
	}
	ximg := img.Apply(incr, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// Normalize stretches the histogram to [minimum, maximum].
// A minimum greater than the maximum also inverts the levels.
func (img *Ximg) Normalize(minimum, maximum uint8) *Ximg {
	w, h := img.Size()
	ximg := NewRGBA(w, h)

	rMin, rMax := minMaxChannel(w, h, func(x, y int) uint8 { r, _, _ := img.RGBAt(x, y); return r })
	gMin, gMax := minMaxChannel(w, h, func(x, y int) uint8 { _, g, _ := img.RGBAt(x, y); return g })
	bMin, bMax := minMaxChannel(w, h, func(x, y int) uint8 { _, _, b := img.RGBAt(x, y); return b })

	for x := range w {
		for y := range h {
			r, g, b, a := img.RGBAAt(x, y)
			ximg.Set(x, y, color.RGBA{
				rescaleU8(r, rMin, rMax, minimum, maximum),
				rescaleU8(g, gMin, gMax, minimum, maximum),
				rescaleU8(b, bMin, bMax, minimum, maximum),
				a,
			})
		}
	}
	ximg.isGray = img.isGray

	return ximg
}

// Merge blends two images with a factor in [0, 1] applied to `with`.
func (img *Ximg) Merge(with *Ximg, factor float64) *Ximg {
	if factor < 0 {
		factor = 0
	} else if factor > 1 {
		factor = 1
	}
	w, h := img.Size()
	ximg := NewRGBA(w, h)

	for x := range w {
		for y := range h {
			r1, g1, b1, a1 := img.RGBAAt(x, y)
			r2, g2, b2, a2 := with.RGBAAt(x, y)
			color := color.RGBA{
				uint8(float64(r1)*(1-factor) + float64(r2)*factor),
				uint8(float64(g1)*(1-factor) + float64(g2)*factor),
				uint8(float64(b1)*(1-factor) + float64(b2)*factor),
				uint8(float64(a1)*(1-factor) + float64(a2)*factor),
			}
			ximg.Set(x, y, color)
		}
	}
	ximg.isGray = img.isGray && with.isGray

	return ximg
}

func (img *Ximg) Fuzion(x, y int, with *Ximg) *Ximg {
	ximg := img.Clone()
	width, height := with.Size()
	r := image.Rect(x, y, x+width, y+height)
	draw.Draw(ximg, r, with, image.Point{X: 0, Y: 0}, draw.Over)
	ximg.isGray = img.IsGray() && with.isGray

	return ximg
}

// Contrast adjusts the image contrast using a sigmoid activation function.
func (img *Ximg) Contrast(a float64) *Ximg {
	activation := func(x float64) float64 {
		return float64(256.0) / (1.0 + math.Exp(-a*(x-128.0)))
	}
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		fr := activation(float64(r))
		fg := activation(float64(g))
		fb := activation(float64(b))
		fr = math.Min(255.0, math.Max(0.0, fr))
		fg = math.Min(255.0, math.Max(0.0, fg))
		fb = math.Min(255.0, math.Max(0.0, fb))
		dst.Set(x, y, color.RGBA{uint8(fr), uint8(fg), uint8(fb), a})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// Brightness adds a delta to each color channel.
// On a semi-transparent pixel, the delta is scaled by its alpha.
func (img *Ximg) Brightness(delta int) *Ximg {
	delta = min(max(delta, -255), 255)
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		// Colors are premultiplied by alpha, which also bounds them.
		shift := int(math.Round(float64(delta) * float64(a) / 255))
		dst.Set(x, y, color.RGBA{
			min(clampU8(int(r)+shift), a),
			min(clampU8(int(g)+shift), a),
			min(clampU8(int(b)+shift), a),
			a,
		})
	}
	ximg := img.Apply(1, f, nil)
	ximg.isGray = img.isGray

	return ximg
}

// Hue shifts the hue of each pixel by the given angle in degrees.
func (img *Ximg) Hue(shift float64) *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		h, s, l := rgb2hsl(r, g, b)
		h = math.Mod(h+shift/360, 1)
		if h < 0 {
			h += 1
		}
		nr, ng, nb := hsl2rgb(h, s, l)
		dst.Set(x, y, color.RGBA{nr, ng, nb, a})
	}
	ximg := img.Apply(1, f, nil)

	return ximg
}

// Rotate rotates the image by angle in degrees (counterclockwise) with transparent background.
// Multiples of 90 degrees are exact. A non finite angle gives an empty image.
func (img *Ximg) Rotate(angle float64) *Ximg {
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return NewRGBA(0, 0)
	}
	w, h := img.Size()
	cx := float64(w-1) / 2
	cy := float64(h-1) / 2

	sin, cos := math.Sincos(math.Mod(angle, 360) * math.Pi / 180)
	// Without rounding, cos(90°) is not quite 0 and the result gains transparent pixels.
	sin, cos = snapToInteger(sin), snapToInteger(cos)

	nw := int(math.Ceil(math.Abs(cos)*float64(w) + math.Abs(sin)*float64(h)))
	nh := int(math.Ceil(math.Abs(sin)*float64(w) + math.Abs(cos)*float64(h)))
	ncx := float64(nw-1) / 2
	ncy := float64(nh-1) / 2

	dst := NewRGBA(nw, nh)

	for y := range nh {
		for x := range nw {
			dx := float64(x) - ncx
			dy := float64(y) - ncy
			// Inverse rotation, the y axis pointing down.
			sx := cos*dx - sin*dy + cx
			sy := sin*dx + cos*dy + cy

			if sx >= 0 && sx < float64(w) && sy >= 0 && sy < float64(h) {
				r, g, b, a := bilinearSample(img, sx, sy)
				dst.Set(x, y, color.RGBA{r, g, b, a})
			}
		}
	}
	dst.isGray = img.isGray

	return dst
}

// ColorToAlpha sets pixels matching a target color to transparent within a tolerance in [0, 1].
// Tolerance 0 matches the exact color; 1 matches everything.
func (img *Ximg) ColorToAlpha(col color.RGBA, tolerance float32) *Ximg {
	if tolerance < 0 {
		tolerance = 0
	} else if tolerance > 1 {
		tolerance = 1
	}
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		// Chebyshev distance
		dr := max(r, col.R) - min(r, col.R)
		dg := max(g, col.G) - min(g, col.G)
		db := max(b, col.B) - min(b, col.B)
		maxDist := float32(max(dr, max(dg, db))) / 255
		if maxDist <= tolerance {
			// Colors are premultiplied by alpha: a transparent pixel is all zeros.
			r, g, b, a = 0, 0, 0, 0
		}
		dst.Set(x, y, color.RGBA{r, g, b, a})
	}
	ximg := img.Apply(1, f, nil)

	return ximg
}

// AlphaToColor replaces transparency with a solid background color using alpha blending.
func (img *Ximg) AlphaToColor(bg color.RGBA) *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b, a := src.RGBAAt(x, y)
		// The colors of the image are already premultiplied by alpha:
		// only the background has to be weighted.
		transparency := 255 - a
		nr := clampU8(int(r) + int(scaleByAlpha(bg.R, transparency)))
		ng := clampU8(int(g) + int(scaleByAlpha(bg.G, transparency)))
		nb := clampU8(int(b) + int(scaleByAlpha(bg.B, transparency)))
		dst.Set(x, y, color.RGBA{nr, ng, nb, 255})
	}
	ximg := img.Apply(1, f, nil)

	return ximg
}

// RemoveAlpha removes the alpha channel.
func (img *Ximg) RemoveAlpha() *Ximg {
	f := func(src *Ximg, dst *Ximg, x int, y int) {
		r, g, b := src.RGBAt(x, y)
		dst.Set(x, y, color.RGBA{r, g, b, 255})
	}
	ximg := img.Apply(1, f, nil)

	return ximg
}

// ConcatV concatenates images vertically, resizing them to the given width.
// Nil and empty images are skipped. It returns an empty image if no image is left
// or if width is negative.
func ConcatV(width int, images ...*Ximg) *Ximg {
	images = nonEmpty(images)
	if len(images) == 0 || width < 0 {
		return NewRGBA(0, 0)
	}
	if len(images) == 1 {
		return images[0]
	}
	if width == 0 {
		width, _ = images[0].Size()
	}
	height := 0
	for _, img := range images {
		w, h := img.Size()
		height += h * width / w
	}
	ximg := NewRGBA(width, height)

	yOff := 0
	for _, img := range images {
		iw, ih := img.Size()
		if iw != width {
			img = img.Resize(width, 0)
			_, ih = img.Size()
		}
		for x := range width {
			for y := range ih {
				r, g, b, a := img.RGBAAt(x, y)
				ximg.Set(x, y+yOff, color.RGBA{r, g, b, a})
			}
		}
		yOff += ih
	}

	return ximg
}

// ConcatH concatenates images horizontally, resizing them to the given height.
// A height of 0 uses the height of the first image. Nil and empty images are
// skipped. It returns an empty image if no image is left or if height is negative.
func ConcatH(height int, images ...*Ximg) *Ximg {
	images = nonEmpty(images)
	if len(images) == 0 || height < 0 {
		return NewRGBA(0, 0)
	}
	if len(images) == 1 {
		return images[0]
	}
	if height == 0 {
		_, height = images[0].Size()
	}
	width := 0
	for _, img := range images {
		w, h := img.Size()
		width += w * height / h
	}
	ximg := NewRGBA(width, height)

	xOff := 0
	for _, img := range images {
		iw, ih := img.Size()
		if ih != height {
			img = img.Resize(0, height)
			iw, _ = img.Size()
		}
		for x := range iw {
			for y := range height {
				r, g, b, a := img.RGBAAt(x, y)
				ximg.Set(x+xOff, y, color.RGBA{r, g, b, a})
			}
		}
		xOff += iw
	}

	return ximg
}
