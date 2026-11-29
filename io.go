package ximg

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// Load decodes an image from a file (JPEG, PNG, GIF).
func Load(filename string) (*Ximg, error) {
	reader, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	img, _, err := image.Decode(reader)
	if err != nil {
		return nil, err
	}
	return New(img)
}

// Save encodes the image to a file. Supported formats: .jpg/.jpeg, .png, .gif.
// The file is written once the image is encoded: an existing file is left
// untouched if the image is empty, the format unsupported or the encoding fails.
func (img *Ximg) Save(filename string, quality int) error {
	if img.Bounds().Empty() {
		return ErrImageIsEmpty
	}

	var (
		buf bytes.Buffer
		err error
	)
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg":
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
	case ".png":
		err = png.Encode(&buf, img)
	case ".gif":
		err = gif.Encode(&buf, img, nil)
	default:
		return fmt.Errorf("unsupported format: %s", filepath.Ext(filename))
	}
	if err != nil {
		return err
	}

	// os.WriteFile also reports the error returned when closing the file.
	return os.WriteFile(filename, buf.Bytes(), 0o666)
}
