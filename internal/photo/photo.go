package photo

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/image/draw"
)

var (
	ErrNotJPEG  = errors.New("Das Bild muss ein JPEG sein")                      //nolint:staticcheck // deutsche Nutzer-Meldung
	ErrTooLarge = errors.New("Das Bild ist zu groß (maximal 2000 px pro Seite)") //nolint:staticcheck // deutsche Nutzer-Meldung
)

// maxSide begrenzt eigene Fotos (docs/architektur.md, Abschnitt 6).
const maxSide = 2000

// maxSourceSide begrenzt Titelbilder aus einer Datenquelle (docs/datenquellen.md).
const maxSourceSide = 4096

// thumbSide ist die Kantenlänge des Vorschaubilds.
const thumbSide = 600

type Store struct {
	dir string
	// Immer nur ein Bild gleichzeitig, sonst reicht der Speicher auf dem Pi nicht.
	mu sync.Mutex
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

// Save speichert ein eigenes Foto und gibt den Dateinamen (ohne Pfad) zurück.
func (s *Store) Save(data []byte) (string, error) {
	return s.save(data, maxSide)
}

// SaveSource speichert ein Titelbild aus einer Datenquelle.
func (s *Store) SaveSource(data []byte) (string, error) {
	return s.save(data, maxSourceSide)
}

// save prüft, dekodiert und kodiert ein JPEG neu (entfernt Metadaten) und
// schreibt Original und Vorschaubild.
func (s *Store) save(data []byte, limit int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: read image: %w", ErrNotJPEG, err)
	}
	if format != "jpeg" {
		return "", ErrNotJPEG
	}
	if config.Width > limit || config.Height > limit {
		return "", ErrTooLarge
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: decode image: %w", ErrNotJPEG, err)
	}

	fileName := randomName() + ".jpg"
	if err := s.writeJPEG(src, s.Path(fileName)); err != nil {
		return "", err
	}
	if err := s.writeJPEG(resize(src, thumbSide), s.ThumbPath(fileName)); err != nil {
		_ = s.Remove(fileName)
		return "", err
	}
	return fileName, nil
}

// Remove löscht Original und Vorschaubild.
func (s *Store) Remove(fileName string) error {
	var result error
	for _, path := range []string{s.Path(fileName), s.ThumbPath(fileName)} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			result = errors.Join(result, err)
		}
	}
	return result
}

// Path ist der Pfad zum Original.
func (s *Store) Path(fileName string) string {
	return filepath.Join(s.dir, fileName)
}

// ThumbPath ist der Pfad zum Vorschaubild.
func (s *Store) ThumbPath(fileName string) string {
	ext := filepath.Ext(fileName)
	return filepath.Join(s.dir, fileName[:len(fileName)-len(ext)]+"-thumb"+ext)
}

func (s *Store) writeJPEG(img image.Image, path string) error {
	file, err := os.Create(path) //nolint:gosec // path kommt vom Server (zufälliger Dateiname), nicht vom Nutzer
	if err != nil {
		return err
	}
	if err := jpeg.Encode(file, img, &jpeg.Options{Quality: 85}); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func resize(src image.Image, maxSide int) image.Image {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= maxSide && height <= maxSide {
		return src
	}

	newWidth, newHeight := maxSide, maxSide
	if width >= height {
		newHeight = height * maxSide / width
	} else {
		newWidth = width * maxSide / height
	}

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}

func randomName() string {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		panic(fmt.Sprintf("photo: %v", err))
	}
	return hex.EncodeToString(random)
}
