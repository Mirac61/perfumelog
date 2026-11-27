package perfume

import (
	"errors"
	"time"
)

var (
	ErrComboSamePerfume     = errors.New("Eine Kombi braucht zwei verschiedene Parfüms") //nolint:staticcheck
	ErrComboPerfumeRequired = errors.New("Wähle zwei Parfüms für die Kombi")             //nolint:staticcheck
)

type Combo struct {
	ID              int64
	UserID          int64
	FirstPerfumeID  int64
	SecondPerfumeID int64
	Rating          *int
	Note            string
	CreatedAt       time.Time
	UpdatedAt       time.Time

	FirstPerfume  Perfume
	SecondPerfume Perfume
	Tags          []Tag
}

func (c *Combo) Validate() error {
	if c.FirstPerfumeID == 0 || c.SecondPerfumeID == 0 {
		return ErrComboPerfumeRequired
	}
	if c.FirstPerfumeID == c.SecondPerfumeID {
		return ErrComboSamePerfume
	}
	if !validScale(c.Rating) {
		return ErrLevelInvalid
	}
	return nil
}

func (c Combo) HasTag(kind TagKind, value string) bool {
	for _, tag := range c.Tags {
		if tag.Kind == kind && tag.Value == value {
			return true
		}
	}
	return false
}

func (c Combo) Occasions() []Occasion {
	var occasions []Occasion
	for _, tag := range c.Tags {
		if tag.Kind == TagKindOccasion {
			occasions = append(occasions, Occasion(tag.Value))
		}
	}
	return occasions
}

func (c Combo) Seasons() []Season {
	var seasons []Season
	for _, tag := range c.Tags {
		if tag.Kind == TagKindSeason {
			seasons = append(seasons, Season(tag.Value))
		}
	}
	return seasons
}
