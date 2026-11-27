package layering

import (
	"cmp"
	"fmt"
	"perfumelog/internal/perfume"
	"slices"
	"strings"
)

const (
	directionPoints     = 3
	sharedBasePoints    = 2
	sharedNotePoints    = 1
	uncomplicatedPoints = 1
	favoritePoints      = 1

	favoriteThreshold = 4
	highSillage       = 4
)

// Related fragrance directions. Must remain symmetrical and cover all Directions().
var relatedDirections = map[perfume.Direction][]perfume.Direction{
	perfume.DirectionCitrusFresh: {
		perfume.DirectionAquatic,
		perfume.DirectionGreenAromatic,
		perfume.DirectionFloral,
		perfume.DirectionFruity,
		perfume.DirectionWoody,
		perfume.DirectionPowderyMusk,
	},
	perfume.DirectionAquatic: {
		perfume.DirectionCitrusFresh,
		perfume.DirectionGreenAromatic,
	},
	perfume.DirectionGreenAromatic: {
		perfume.DirectionCitrusFresh,
		perfume.DirectionAquatic,
		perfume.DirectionWoody,
	},
	perfume.DirectionFloral: {
		perfume.DirectionCitrusFresh,
		perfume.DirectionFruity,
		perfume.DirectionWoody,
		perfume.DirectionAmber,
		perfume.DirectionOud,
		perfume.DirectionPowderyMusk,
	},
	perfume.DirectionFruity: {
		perfume.DirectionCitrusFresh,
		perfume.DirectionFloral,
		perfume.DirectionSweetGourmand,
	},
	perfume.DirectionWoody: {
		perfume.DirectionCitrusFresh,
		perfume.DirectionGreenAromatic,
		perfume.DirectionFloral,
		perfume.DirectionSpicy,
		perfume.DirectionAmber,
		perfume.DirectionLeather,
		perfume.DirectionSmoky,
		perfume.DirectionOud,
		perfume.DirectionPowderyMusk,
	},
	perfume.DirectionSpicy: {
		perfume.DirectionWoody,
		perfume.DirectionSweetGourmand,
		perfume.DirectionAmber,
		perfume.DirectionLeather,
		perfume.DirectionSmoky,
		perfume.DirectionOud,
	},
	perfume.DirectionSweetGourmand: {
		perfume.DirectionFruity,
		perfume.DirectionSpicy,
		perfume.DirectionAmber,
		perfume.DirectionPowderyMusk,
	},
	perfume.DirectionAmber: {
		perfume.DirectionFloral,
		perfume.DirectionWoody,
		perfume.DirectionSpicy,
		perfume.DirectionSweetGourmand,
		perfume.DirectionLeather,
		perfume.DirectionSmoky,
		perfume.DirectionOud,
		perfume.DirectionPowderyMusk,
	},
	perfume.DirectionLeather: {
		perfume.DirectionWoody,
		perfume.DirectionSpicy,
		perfume.DirectionAmber,
		perfume.DirectionSmoky,
	},
	perfume.DirectionSmoky: {
		perfume.DirectionWoody,
		perfume.DirectionSpicy,
		perfume.DirectionAmber,
		perfume.DirectionLeather,
		perfume.DirectionOud,
	},
	perfume.DirectionOud: {
		perfume.DirectionFloral,
		perfume.DirectionWoody,
		perfume.DirectionSpicy,
		perfume.DirectionAmber,
		perfume.DirectionSmoky,
	},
	perfume.DirectionPowderyMusk: {
		perfume.DirectionCitrusFresh,
		perfume.DirectionFloral,
		perfume.DirectionWoody,
		perfume.DirectionSweetGourmand,
		perfume.DirectionAmber,
	},
}

type Verdict string

const (
	VerdictRecommended    Verdict = "recommended"     // "Sehr empfohlen – Mach es!"
	VerdictGood           Verdict = "good"            // "Harmoniert gut"
	VerdictDaring         Verdict = "daring"          // "Gewagt – Ausprobieren"
	VerdictNotRecommended Verdict = "not_recommended" // "Eher meiden – Mach es eher nicht"
)

func (v Verdict) Label() string {
	switch v {
	case VerdictRecommended:
		return "Sehr empfohlen – Mach es!"
	case VerdictGood:
		return "Harmoniert gut"
	case VerdictDaring:
		return "Gewagt – Ausprobieren"
	case VerdictNotRecommended:
		return "Eher meiden – Mach es eher nicht"
	default:
		return "Ausprobieren"
	}
}

func (v Verdict) ShortLabel() string {
	switch v {
	case VerdictRecommended:
		return "Mach es!"
	case VerdictGood:
		return "Harmonisch" //nolint:misspell // Deutsches Wort "Harmonisch"
	case VerdictDaring:
		return "Gewagt"
	case VerdictNotRecommended:
		return "Eher meiden"
	default:
		return "Offen"
	}
}

type Candidate struct {
	Partner      perfume.Perfume
	Points       int
	Score        int
	Verdict      Verdict
	VerdictLabel string
	Reasons      []string
}

type PairAnalysis struct {
	Points           int
	Score            int
	Verdict          Verdict
	VerdictLabel     string
	Summary          string
	Pros             []string
	Cons             []string
	Reasons          []string
	Warning          string
	Order            OrderAdvice
	DosageAdvice     string
	SharedBaseNotes  []string
	SharedOtherNotes []string
	SharedNotesMap   map[string]bool
	AlreadySaved     bool
	SavedCombo       *perfume.Combo
}

func (a PairAnalysis) IsSharedNote(noteName string) bool {
	if a.SharedNotesMap == nil {
		return false
	}
	key := noteKey(noteName)
	return a.SharedNotesMap[key] || a.SharedNotesMap[strings.ToLower(noteName)]
}

type OrderAdvice struct {
	FirstID  int64
	SecondID int64
	Reason   string
}

func PairKey(firstID, secondID int64) [2]int64 {
	if firstID < secondID {
		return [2]int64{firstID, secondID}
	}
	return [2]int64{secondID, firstID}
}

// SuggestPartners returns suitable layering partners for target from collection,
// sorted by points (highest first), then liking, then name.
func SuggestPartners(target perfume.Perfume, collection []perfume.Perfume, savedPairs map[[2]int64]bool) []Candidate {
	var candidates []Candidate

	for _, partner := range collection {
		if !canSuggestPair(target, partner, savedPairs) {
			continue
		}

		points, reasons, hasConnection := scorePair(target, partner)
		if !hasConnection {
			continue
		}

		analysis := AnalyzePair(target, partner, nil)

		candidates = append(candidates, Candidate{
			Partner:      partner,
			Points:       points,
			Score:        analysis.Score,
			Verdict:      analysis.Verdict,
			VerdictLabel: analysis.VerdictLabel,
			Reasons:      reasons,
		})
	}

	slices.SortStableFunc(candidates, func(firstCandidate, secondCandidate Candidate) int {
		if cmpPoints := cmp.Compare(secondCandidate.Points, firstCandidate.Points); cmpPoints != 0 {
			return cmpPoints
		}
		likingFirst := likingOf(firstCandidate.Partner)
		likingSecond := likingOf(secondCandidate.Partner)
		if cmpLiking := cmp.Compare(likingSecond, likingFirst); cmpLiking != 0 {
			return cmpLiking
		}
		return strings.Compare(firstCandidate.Partner.Name, secondCandidate.Partner.Name)
	})

	return candidates
}

func AnalyzePair(first, second perfume.Perfume, savedCombo *perfume.Combo) PairAnalysis {
	points, pros, cons, score, verdict, summary := evaluateHarmony(first, second)

	var warning string
	if first.Sillage() >= highSillage && second.Sillage() >= highSillage {
		warning = "Beide Düfte haben eine starke Sillage – vorsichtig dosieren."
	}

	order := RecommendOrder(first, second)
	dosage := dosageAdvice(first, second)

	sharedBase, otherShared := sharedNotes(first, second)
	sharedMap := make(map[string]bool, len(sharedBase)+len(otherShared))
	for _, name := range sharedBase {
		sharedMap[noteKey(name)] = true
		sharedMap[strings.ToLower(name)] = true
	}
	for _, name := range otherShared {
		sharedMap[noteKey(name)] = true
		sharedMap[strings.ToLower(name)] = true
	}

	return PairAnalysis{
		Points:           points,
		Score:            score,
		Verdict:          verdict,
		VerdictLabel:     verdict.Label(),
		Summary:          summary,
		Pros:             pros,
		Cons:             cons,
		Reasons:          pros,
		Warning:          warning,
		Order:            order,
		DosageAdvice:     dosage,
		SharedBaseNotes:  sharedBase,
		SharedOtherNotes: otherShared,
		SharedNotesMap:   sharedMap,
		AlreadySaved:     savedCombo != nil,
		SavedCombo:       savedCombo,
	}
}

func dosageAdvice(first, second perfume.Perfume) string {
	silFirst := first.Sillage()
	silSecond := second.Sillage()

	if silFirst >= highSillage && silSecond >= highSillage {
		return "Je 1 Sprüher genügt."
	}
	if silFirst >= highSillage && silSecond <= 2 && silSecond > 0 {
		return fmt.Sprintf("1 Sprüher von %s (Basis), 2–3 Sprüher von %s (darüber).", first.Name, second.Name)
	}
	if silSecond >= highSillage && silFirst <= 2 && silFirst > 0 {
		return fmt.Sprintf("1 Sprüher von %s (Basis), 2–3 Sprüher von %s (darüber).", second.Name, first.Name)
	}
	return "Je 2 Sprüher."
}

var clashingDirections = map[perfume.Direction][]perfume.Direction{
	perfume.DirectionAquatic: {
		perfume.DirectionSweetGourmand,
		perfume.DirectionSmoky,
		perfume.DirectionOud,
	},
	perfume.DirectionSweetGourmand: {
		perfume.DirectionAquatic,
	},
	perfume.DirectionSmoky: {
		perfume.DirectionAquatic,
	},
	perfume.DirectionOud: {
		perfume.DirectionAquatic,
	},
}

func areDirectionsClashing(first, second perfume.Direction) bool {
	clashing := clashingDirections[first]
	return slices.Contains(clashing, second)
}

func evaluateHarmony(first, second perfume.Perfume) (int, []string, []string, int, Verdict, string) {
	points, pros, _ := scorePair(first, second)

	dirFirst := mainDirectionOf(first)
	dirSecond := mainDirectionOf(second)

	harmonyPoints := points
	if isFreshLiftingHeavy(dirFirst, dirSecond) {
		harmonyPoints += 2
		pros = append(pros, "Klassische Balance: Frische Kopfnoten heben die schwere Basis an")
	}

	sharedBase, otherShared := sharedNotes(first, second)
	negPoints, cons, hasExtremeClash, hasSillageClash := evaluateCons(first, second, len(sharedBase), len(otherShared))

	var dominantName string
	if hasExtremeClash && isDominanceDiscrepancy(first, second) {
		dominant, _ := dominantAndWeaker(first, second)
		dominantName = dominant.Name
	}

	score, verdict, summary := determineScoreAndVerdict(harmonyPoints, negPoints, hasExtremeClash, hasSillageClash, len(cons), dominantName)
	return points, pros, cons, score, verdict, summary
}

func evaluateCons(first, second perfume.Perfume, sharedBaseCount, otherSharedCount int) (int, []string, bool, bool) {
	var negPoints int
	var cons []string
	var hasExtremeClash, hasSillageClash bool

	silFirst := first.Sillage()
	silSecond := second.Sillage()

	if silFirst >= highSillage && silSecond >= highSillage {
		negPoints += 2
		hasSillageClash = true
		cons = append(cons, "Beide Düfte haben eine starke Sillage – hohe Reizüberflutung, können sich gegenseitig übertünchen")
	}

	if isDominanceDiscrepancy(first, second) {
		negPoints += 2
		hasExtremeClash = true
		dominant, weaker := dominantAndWeaker(first, second)
		cons = append(cons, fmt.Sprintf("%s ist viel zu dominant (Sillage/Haltbarkeit) und wird %s überdecken", dominant.Name, weaker.Name))
	}

	dirFirst := mainDirectionOf(first)
	dirSecond := mainDirectionOf(second)
	if dirFirst != "" && dirSecond != "" && areDirectionsClashing(dirFirst, dirSecond) {
		negPoints += 2
		hasExtremeClash = true
		cons = append(cons, fmt.Sprintf("Kollidierende Duftrichtungen: %s und %s beißen sich erfahrungsgemäß", dirFirst.Label(), dirSecond.Label()))
	}

	if sharedBaseCount == 0 && otherSharedCount == 0 && !areDirectionsRelated(dirFirst, dirSecond) && dirFirst != dirSecond {
		negPoints++
		cons = append(cons, "Keine gemeinsamen Noten als olfaktorischer Anker")
	}

	return negPoints, cons, hasExtremeClash, hasSillageClash
}

func isFresh(dir perfume.Direction) bool {
	return dir == perfume.DirectionCitrusFresh || dir == perfume.DirectionGreenAromatic
}

func isDeep(dir perfume.Direction) bool {
	return dir == perfume.DirectionWoody || dir == perfume.DirectionAmber ||
		dir == perfume.DirectionSmoky || dir == perfume.DirectionLeather ||
		dir == perfume.DirectionSweetGourmand || dir == perfume.DirectionOud
}

func isFreshLiftingHeavy(dirFirst, dirSecond perfume.Direction) bool {
	return (isFresh(dirFirst) && isDeep(dirSecond)) || (isFresh(dirSecond) && isDeep(dirFirst))
}

func isDominanceDiscrepancy(first, second perfume.Perfume) bool {
	heavyFirst := first.Sillage() >= 5 && first.Longevity() >= 5
	weakSecond := second.Sillage() <= 2 || (second.Sillage() <= 3 && second.Longevity() <= 3 && (mainDirectionOf(second) == perfume.DirectionCitrusFresh || mainDirectionOf(second) == perfume.DirectionAquatic))
	if heavyFirst && weakSecond {
		return true
	}
	heavySecond := second.Sillage() >= 5 && second.Longevity() >= 5
	weakFirst := first.Sillage() <= 2 || (first.Sillage() <= 3 && first.Longevity() <= 3 && (mainDirectionOf(first) == perfume.DirectionCitrusFresh || mainDirectionOf(first) == perfume.DirectionAquatic))
	return heavySecond && weakFirst
}

func dominantAndWeaker(first, second perfume.Perfume) (perfume.Perfume, perfume.Perfume) {
	if first.Sillage() > second.Sillage() || (first.Sillage() == second.Sillage() && first.Longevity() >= second.Longevity()) {
		return first, second
	}
	return second, first
}

func determineScoreAndVerdict(posPoints, negPoints int, hasExtremeClash, hasSillageClash bool, consCount int, dominantName string) (int, Verdict, string) {
	if hasExtremeClash {
		score := 1
		if posPoints > 3 {
			score = 2
		}
		summary := "Die Duftwelten beißen sich. Besser einzeln tragen."
		if dominantName != "" {
			summary = fmt.Sprintf("%s überdeckt den Partner fast vollständig. Besser einzeln tragen.", dominantName)
		}
		return score, VerdictNotRecommended, summary
	}

	if hasSillageClash {
		return 3, VerdictDaring, "Zwei Kraftpakete: reizvoll, aber nur sparsam dosiert tragen."
	}

	net := posPoints - negPoints
	switch {
	case net >= 5 && consCount == 0:
		return 5, VerdictRecommended, "Hervorragende Kombination: Die Noten greifen nahtlos ineinander."
	case net >= 3 && consCount <= 1:
		return 4, VerdictGood, "Harmonische Ergänzung – die Noten bilden einen runden Duftverlauf."
	case net >= 1:
		return 3, VerdictDaring, "Spannender Kontrast mit Ecken und Kanten."
	default:
		return 2, VerdictNotRecommended, "Kaum verbindende Elemente; die Düfte wirken unausgewogen."
	}
}

// RecommendOrder recommends which perfume to spray first (heavier one first).
// Longevity is compared first, then Sillage, then Concentration.
// Both values must be known for a comparison step to take effect.
func RecommendOrder(first, second perfume.Perfume) OrderAdvice {
	firstLong := first.Longevity()
	secondLong := second.Longevity()
	if firstLong > 0 && secondLong > 0 && firstLong != secondLong {
		if firstLong > secondLong {
			return OrderAdvice{FirstID: first.ID, SecondID: second.ID, Reason: fmt.Sprintf("%s hält länger", first.Name)}
		}
		return OrderAdvice{FirstID: second.ID, SecondID: first.ID, Reason: fmt.Sprintf("%s hält länger", second.Name)}
	}

	firstSil := first.Sillage()
	secondSil := second.Sillage()
	if firstSil > 0 && secondSil > 0 && firstSil != secondSil {
		if firstSil > secondSil {
			return OrderAdvice{FirstID: first.ID, SecondID: second.ID, Reason: fmt.Sprintf("%s hat stärkere Sillage", first.Name)}
		}
		return OrderAdvice{FirstID: second.ID, SecondID: first.ID, Reason: fmt.Sprintf("%s hat stärkere Sillage", second.Name)}
	}

	firstConc := concentrationWeight(first.Concentration)
	secondConc := concentrationWeight(second.Concentration)
	if firstConc > 0 && secondConc > 0 && firstConc != secondConc {
		if firstConc > secondConc {
			return OrderAdvice{FirstID: first.ID, SecondID: second.ID, Reason: fmt.Sprintf("%s hat höhere Konzentration (%s)", first.Name, first.Concentration.Label())}
		}
		return OrderAdvice{FirstID: second.ID, SecondID: first.ID, Reason: fmt.Sprintf("%s hat höhere Konzentration (%s)", second.Name, second.Concentration.Label())}
	}

	return OrderAdvice{}
}

func canSuggestPair(target, partner perfume.Perfume, savedPairs map[[2]int64]bool) bool {
	if target.ID == partner.ID {
		return false
	}
	if target.FillLevel == perfume.FillLevelEmpty || partner.FillLevel == perfume.FillLevelEmpty {
		return false
	}
	if savedPairs != nil && savedPairs[PairKey(target.ID, partner.ID)] {
		return false
	}
	if isDupePair(target, partner) {
		return false
	}
	if target.Sillage() >= highSillage && partner.Sillage() >= highSillage {
		return false
	}
	return true
}

func isDupePair(first, second perfume.Perfume) bool {
	if first.DupeOfName != "" && sameText(first.DupeOfName, second.Name) && (first.DupeOfBrand == "" || sameText(first.DupeOfBrand, second.Brand)) {
		return true
	}
	if second.DupeOfName != "" && sameText(second.DupeOfName, first.Name) && (second.DupeOfBrand == "" || sameText(second.DupeOfBrand, first.Brand)) {
		return true
	}
	return false
}

func scorePair(first, second perfume.Perfume) (points int, reasons []string, hasConnection bool) {
	// Rule 1: Hauptrichtung gleich oder verwandt (+3)
	dirFirst := mainDirectionOf(first)
	dirSecond := mainDirectionOf(second)
	if dirFirst != "" && dirSecond != "" {
		if dirFirst == dirSecond {
			points += directionPoints
			reasons = append(reasons, fmt.Sprintf("Gleiche Hauptrichtung: %s", dirFirst.Label()))
			hasConnection = true
		} else if areDirectionsRelated(dirFirst, dirSecond) {
			points += directionPoints
			reasons = append(reasons, fmt.Sprintf("Verwandte Richtungen: %s und %s", dirFirst.Label(), dirSecond.Label()))
			hasConnection = true
		}
	}

	// Rule 2 & 3: Gemeinsame Basisnote (+2) oder sonst gemeinsame Note (+1)
	sharedBase, otherShared := sharedNotes(first, second)
	if len(sharedBase) > 0 {
		points += sharedBasePoints
		reasons = append(reasons, fmt.Sprintf("Gemeinsame Basis: %s", strings.Join(sharedBase, ", ")))
		hasConnection = true
	} else if len(otherShared) > 0 {
		points += sharedNotePoints
		reasons = append(reasons, fmt.Sprintf("Gemeinsame Note: %s", strings.Join(otherShared, ", ")))
		hasConnection = true
	}

	// Rule 4: Partner ist unkompliziert (+1)
	if reason, ok := isUncomplicated(second); ok {
		points += uncomplicatedPoints
		reasons = append(reasons, reason)
	}

	// Rule 5: Partner hat Gefallen 4 oder 5 (+1)
	if likingOf(second) >= favoriteThreshold {
		points += favoritePoints
		reasons = append(reasons, fmt.Sprintf("%s ist ein Favorit", second.Name))
	}

	return points, reasons, hasConnection
}

func mainDirectionOf(p perfume.Perfume) perfume.Direction {
	colors := p.ColorDirections()
	if len(colors) > 0 {
		return colors[0]
	}
	return ""
}

func areDirectionsRelated(first, second perfume.Direction) bool {
	if first == second {
		return true
	}
	related := relatedDirections[first]
	return slices.Contains(related, second)
}

func sharedNotes(first, second perfume.Perfume) (sharedBase []string, otherShared []string) {
	baseFirst := baseNoteKeys(first)
	baseSecond := baseNoteKeys(second)
	allFirst := allNoteKeys(first)
	allSecond := allNoteKeys(second)

	seen := make(map[string]bool)

	// Check base notes shared between both
	for key, name := range baseFirst {
		if _, inBaseB := baseSecond[key]; inBaseB {
			if !seen[key] {
				seen[key] = true
				sharedBase = append(sharedBase, name)
			}
		}
	}

	// Check any other shared notes
	for key, name := range allFirst {
		if seen[key] {
			continue
		}
		if _, inB := allSecond[key]; inB {
			seen[key] = true
			otherShared = append(otherShared, name)
		}
	}

	slices.Sort(sharedBase)
	slices.Sort(otherShared)
	return sharedBase, otherShared
}

func noteKey(name string) string {
	if slug, ok := perfume.NoteImageSlug(name); ok {
		return "slug:" + slug
	}
	return "name:" + strings.Join(strings.Fields(strings.ToLower(name)), " ")
}

func baseNoteKeys(p perfume.Perfume) map[string]string {
	keys := make(map[string]string)
	for _, note := range p.Notes {
		if note.Layer == perfume.LayerBase {
			keyString := noteKey(note.Name)
			if _, exists := keys[keyString]; !exists {
				keys[keyString] = note.Name
			}
		}
	}
	return keys
}

func allNoteKeys(p perfume.Perfume) map[string]string {
	keys := make(map[string]string)
	for _, note := range p.Notes {
		keyString := noteKey(note.Name)
		if _, exists := keys[keyString]; !exists {
			keys[keyString] = note.Name
		}
	}
	return keys
}

func isUncomplicated(p perfume.Perfume) (string, bool) {
	if mainDirectionOf(p) == perfume.DirectionCitrusFresh {
		return fmt.Sprintf("%s ist unkompliziert (zitrisch)", p.Name), true
	}
	for _, note := range p.Notes {
		if slug, ok := perfume.NoteImageSlug(note.Name); ok {
			switch slug {
			case "musk":
				return fmt.Sprintf("%s ist unkompliziert (Moschus)", p.Name), true
			case "vanilla":
				return fmt.Sprintf("%s ist unkompliziert (Vanille)", p.Name), true
			case "sandalwood":
				return fmt.Sprintf("%s ist unkompliziert (Sandelholz)", p.Name), true
			}
		}
	}
	return "", false
}

func likingOf(p perfume.Perfume) int {
	if p.Liking == nil {
		return 0
	}
	return *p.Liking
}

func concentrationWeight(c perfume.Concentration) int {
	switch c {
	case perfume.ConcentrationEDC:
		return 1
	case perfume.ConcentrationEDT:
		return 2
	case perfume.ConcentrationEDP:
		return 3
	case perfume.ConcentrationParfum:
		return 4
	case perfume.ConcentrationExtrait:
		return 5
	default:
		return 0
	}
}

func sameText(first, second string) bool {
	return strings.EqualFold(strings.TrimSpace(first), strings.TrimSpace(second))
}
