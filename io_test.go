package ximg_test

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/alex-cos/ximg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveRoundTrip(t *testing.T) {
	t.Parallel()

	img := positionImage(4, 3)
	filename := filepath.Join(t.TempDir(), "image.PNG")
	require.NoError(t, img.Save(filename, 90))

	loaded, err := ximg.Load(filename)
	require.NoError(t, err)
	assert.Equal(t, img.Bounds(), loaded.Bounds())
	assertSameRegion(t, img, image.Point{}, loaded)
}

func TestSaveFailureKeepsExistingFile(t *testing.T) {
	t.Parallel()

	var tests = []struct {
		name     string
		filename string
		img      *ximg.Ximg
	}{
		{"unsupported format", "keep.bmp", positionImage(2, 2)},
		{"no extension", "keep", positionImage(2, 2)},
		{"empty image to png", "keep.png", ximg.NewRGBA(0, 0)},
		{"empty image to jpeg", "keep.jpg", ximg.NewRGBA(0, 0)},
		{"empty image to gif", "keep.gif", ximg.NewRGBA(3, 0)},
		{"image too large for jpeg", "keep.jpg", ximg.NewRGBA(1<<16, 1)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			filename := filepath.Join(t.TempDir(), test.filename)
			require.NoError(t, os.WriteFile(filename, []byte("precious data"), 0o600))

			require.Error(t, test.img.Save(filename, 90))

			content, err := os.ReadFile(filename)
			require.NoError(t, err)
			assert.Equal(t, "precious data", string(content))
		})
	}
}

func TestSaveFailureCreatesNoFile(t *testing.T) {
	t.Parallel()

	filename := filepath.Join(t.TempDir(), "image.bmp")
	require.Error(t, positionImage(2, 2).Save(filename, 90))
	assert.NoFileExists(t, filename)
}

func TestSaveInMissingDirectory(t *testing.T) {
	t.Parallel()

	filename := filepath.Join(t.TempDir(), "missing", "image.png")
	require.Error(t, positionImage(2, 2).Save(filename, 90))
}
