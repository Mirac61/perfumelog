package perfume

import (
	"errors"
	"net/url"
	"strings"
)

// Fehler mit deutscher Meldung fürs Formular (groß am Anfang, weil die Meldung
// direkt angezeigt wird – siehe internal/auth/errors.go).
var (
	ErrNameRequired  = errors.New("Der Name fehlt")                             //nolint:staticcheck
	ErrBrandRequired = errors.New("Die Marke fehlt")                            //nolint:staticcheck
	ErrYearInvalid   = errors.New("Das Jahr ist ungültig")                      //nolint:staticcheck
	ErrSizeInvalid   = errors.New("Die Menge ist ungültig")                     //nolint:staticcheck
	ErrURLInvalid    = errors.New("Der Link muss mit http oder https beginnen") //nolint:staticcheck
	ErrLevelInvalid  = errors.New("Die Bewertung ist ungültig")                 //nolint:staticcheck

	ErrDupeNameRequired = errors.New("Beim Dupe fehlt der Name des Originals")         //nolint:staticcheck
	ErrDupeOfItself     = errors.New("Ein Parfüm kann kein Dupe von sich selbst sein") //nolint:staticcheck

	ErrRemainingNeedsSize = errors.New("Für den Rest in ml fehlt die Flakongröße")            //nolint:staticcheck
	ErrRemainingInvalid   = errors.New("Der Rest muss zwischen 0 und der Flakongröße liegen") //nolint:staticcheck
)

// Validate prüft die Pflichtfelder und Werte eines Parfüms. Wertelisten
// (Konzentration, Füllstand …) prüft der Handler schon beim Einlesen.
func (p *Perfume) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return ErrNameRequired
	}
	if strings.TrimSpace(p.Brand) == "" {
		return ErrBrandRequired
	}

	if p.ReleaseYear != 0 && (p.ReleaseYear < 1800 || p.ReleaseYear > 2100) {
		return ErrYearInvalid
	}
	if p.SizeML < 0 {
		return ErrSizeInvalid
	}
	if err := p.validateRemaining(); err != nil {
		return err
	}
	if p.ReferenceURL != "" {
		parsed, err := url.Parse(p.ReferenceURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return ErrURLInvalid
		}
	}
	if !validScale(p.ListedSillage) || !validScale(p.OwnSillage) ||
		!validScale(p.ListedLongevity) || !validScale(p.OwnLongevity) ||
		!validScale(p.Liking) {
		return ErrLevelInvalid
	}
	return p.validateDupe()
}

func (p *Perfume) validateDupe() error {
	hasName := strings.TrimSpace(p.DupeOfName) != ""
	hasBrand := strings.TrimSpace(p.DupeOfBrand) != ""
	if hasBrand && !hasName {
		return ErrDupeNameRequired
	}

	namesItself := sameText(p.DupeOfName, p.Name) && sameText(p.DupeOfBrand, p.Brand)
	if namesItself {
		return ErrDupeOfItself
	}
	return nil
}

func (p *Perfume) validateRemaining() error {
	if p.RemainingML == nil {
		return nil
	}
	if p.SizeML <= 0 {
		return ErrRemainingNeedsSize
	}
	if *p.RemainingML < 0 || *p.RemainingML > p.SizeML {
		return ErrRemainingInvalid
	}
	return nil
}

func validScale(level *int) bool {
	return level == nil || (*level >= 1 && *level <= 5)
}

// ParseValue prüft, ob value einer der erlaubten Werte ist, und gibt ihn
// getippt zurück. Für das Einlesen der Wertelisten aus dem Formular.
func ParseValue[T ~string](value string, allowed []T) (T, bool) {
	for _, candidate := range allowed {
		if T(value) == candidate {
			return candidate, true
		}
	}
	var zero T
	return zero, false
}
