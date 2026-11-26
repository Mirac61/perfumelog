package photo_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"perfumelog/internal/photo"
	"testing"
)

func TestSaveAndRemove(t *testing.T) {
	store := photo.NewStore(t.TempDir())

	fileName, err := store.Save(jpegBytes(t, 600, 400))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(store.Path(fileName)); err != nil {
		t.Fatalf("Original fehlt: %v", err)
	}
	if _, err := os.Stat(store.ThumbPath(fileName)); err != nil {
		t.Fatalf("Vorschaubild fehlt: %v", err)
	}

	if err := store.Remove(fileName); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(store.Path(fileName)); !os.IsNotExist(err) {
		t.Fatal("Original noch da, want gelöscht")
	}
}

func TestSaveRejectsPNG(t *testing.T) {
	store := photo.NewStore(t.TempDir())

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatalf("png: %v", err)
	}
	if _, err := store.Save(buf.Bytes()); !errors.Is(err, photo.ErrNotJPEG) {
		t.Fatalf("Save = %v, want ErrNotJPEG", err)
	}
}

func TestSaveRejectsTooLarge(t *testing.T) {
	store := photo.NewStore(t.TempDir())

	if _, err := store.Save(jpegBytes(t, 3000, 100)); !errors.Is(err, photo.ErrTooLarge) {
		t.Fatalf("Save = %v, want ErrTooLarge", err)
	}
}

func jpegBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for row := 0; row < height; row++ {
		for column := 0; column < width; column++ {
			img.Set(column, row, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("jpeg: %v", err)
	}
	return buf.Bytes()
}

func TestSaveSourceAllowsLargerImages(t *testing.T) {
	store := photo.NewStore(t.TempDir())

	cases := []struct {
		name    string
		width   int
		wantErr error
	}{
		{name: "up to 4096 px", width: 4096},
		{name: "beyond 4096 px", width: 4097, wantErr: photo.ErrTooLarge},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := store.SaveSource(jpegBytes(t, testCase.width, 10)); !errors.Is(err, testCase.wantErr) {
				t.Errorf("got error %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
