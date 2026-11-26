package perfume

import "strings"

// IsDupeOf compares by name and brand. A dupe without a brand matches every brand.
func (p Perfume) IsDupeOf(original Perfume) bool {
	if strings.TrimSpace(p.DupeOfName) == "" {
		return false
	}
	if p.ID == original.ID {
		return false
	}
	if !sameText(p.DupeOfName, original.Name) {
		return false
	}
	return strings.TrimSpace(p.DupeOfBrand) == "" || sameText(p.DupeOfBrand, original.Brand)
}

// OriginalOf finds the original in the collection, but only when exactly one perfume fits.
// owned must come from the same account, then nothing foreign can ever be linked.
func OriginalOf(item Perfume, owned []Perfume) (Perfume, bool) {
	var matches []Perfume
	for _, candidate := range owned {
		if item.IsDupeOf(candidate) {
			matches = append(matches, candidate)
		}
	}
	if len(matches) != 1 {
		return Perfume{}, false
	}
	return matches[0], true
}

func DupesOf(original Perfume, owned []Perfume) []Perfume {
	var dupes []Perfume
	for _, candidate := range owned {
		found, ok := OriginalOf(candidate, owned)
		if ok && found.ID == original.ID {
			dupes = append(dupes, candidate)
		}
	}
	return dupes
}

func sameText(first, second string) bool {
	return strings.EqualFold(strings.TrimSpace(first), strings.TrimSpace(second))
}
