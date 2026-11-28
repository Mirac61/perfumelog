package perfume

import (
	"cmp"
	"maps"
	"slices"
)

type DirectionSize struct {
	Direction Direction
	Size      int
}

var baseNoteDirections = map[string]Direction{
	// citrus_fresh
	"bergamot":      DirectionCitrusFresh,
	"lemon":         DirectionCitrusFresh,
	"lime":          DirectionCitrusFresh,
	"orange":        DirectionCitrusFresh,
	"bitter-orange": DirectionCitrusFresh,
	"mandarin":      DirectionCitrusFresh,
	"grapefruit":    DirectionCitrusFresh,
	"yuzu":          DirectionCitrusFresh,
	// aquatic
	"sea-salt": DirectionAquatic,
	// green_aromatic
	"lavender":    DirectionGreenAromatic,
	"geranium":    DirectionGreenAromatic,
	"sage":        DirectionGreenAromatic,
	"rosemary":    DirectionGreenAromatic,
	"mint":        DirectionGreenAromatic,
	"basil":       DirectionGreenAromatic,
	"thyme":       DirectionGreenAromatic,
	"green-tea":   DirectionGreenAromatic,
	"violet-leaf": DirectionGreenAromatic,
	"juniper":     DirectionGreenAromatic,
	// floral
	"rose":               DirectionFloral,
	"jasmine":            DirectionFloral,
	"violet":             DirectionFloral,
	"iris":               DirectionFloral,
	"orange-blossom":     DirectionFloral,
	"neroli":             DirectionFloral,
	"ylang-ylang":        DirectionFloral,
	"tuberose":           DirectionFloral,
	"lily-of-the-valley": DirectionFloral,
	"peony":              DirectionFloral,
	"magnolia":           DirectionFloral,
	// fruity
	"apple":        DirectionFruity,
	"pineapple":    DirectionFruity,
	"pear":         DirectionFruity,
	"peach":        DirectionFruity,
	"plum":         DirectionFruity,
	"raspberry":    DirectionFruity,
	"blackcurrant": DirectionFruity,
	"coconut":      DirectionFruity,
	"fig":          DirectionFruity,
	"cherry":       DirectionFruity,
	// woody
	"cedar":       DirectionWoody,
	"sandalwood":  DirectionWoody,
	"vetiver":     DirectionWoody,
	"patchouli":   DirectionWoody,
	"guaiac-wood": DirectionWoody,
	"palo-santo":  DirectionWoody,
	"oakmoss":     DirectionWoody,
	"birch":       DirectionWoody,
	"pine":        DirectionWoody,
	// leather
	"leather": DirectionLeather,
	// smoky
	"tobacco": DirectionSmoky,
	"incense": DirectionSmoky,
	// oud
	"oud": DirectionOud,
	// powdery_musk
	"musk": DirectionPowderyMusk,
	// spicy
	"black-pepper": DirectionSpicy,
	"pink-pepper":  DirectionSpicy,
	"cardamom":     DirectionSpicy,
	"cinnamon":     DirectionSpicy,
	"clove":        DirectionSpicy,
	"nutmeg":       DirectionSpicy,
	"ginger":       DirectionSpicy,
	"saffron":      DirectionSpicy,
	"anise":        DirectionSpicy,
	// sweet_gourmand
	"date":      DirectionSweetGourmand,
	"vanilla":   DirectionSweetGourmand,
	"tonka":     DirectionSweetGourmand,
	"caramel":   DirectionSweetGourmand,
	"chocolate": DirectionSweetGourmand,
	"cacao":     DirectionSweetGourmand,
	"coffee":    DirectionSweetGourmand,
	"honey":     DirectionSweetGourmand,
	"almond":    DirectionSweetGourmand,
	"praline":   DirectionSweetGourmand,
	"rum":       DirectionSweetGourmand,
	// amber
	"myrrh":     DirectionAmber,
	"benzoin":   DirectionAmber,
	"labdanum":  DirectionAmber,
	"amber":     DirectionAmber,
	"ambergris": DirectionAmber,
}

var noteDirections = func() map[string]Direction {
	directions := maps.Clone(baseNoteDirections)
	maps.Copy(directions, additionalNoteDirections)
	return directions
}()

func (p Perfume) HasDirectionNote() bool {
	for _, note := range p.Notes {
		slug, ok := NoteImageSlug(note.Name)
		if !ok {
			continue
		}
		if _, found := noteDirections[slug]; found {
			return true
		}
	}
	return false
}

func (p Perfume) DirectionSizes() []DirectionSize {
	directions := p.ColorDirections()
	if len(directions) == 0 {
		return nil
	}

	pointsByDirection := p.noteDirectionPoints()
	top := 0
	for _, direction := range directions {
		top = max(top, pointsByDirection[direction])
	}

	sizes := make([]DirectionSize, len(directions))
	sizes[0] = DirectionSize{Direction: directions[0], Size: 3}
	for i := 1; i < len(directions); i++ {
		direction := directions[i]
		sizes[i] = DirectionSize{
			Direction: direction,
			Size:      estimatedDirectionSize(pointsByDirection[direction], top),
		}
	}

	slices.SortStableFunc(sizes[1:], func(first, second DirectionSize) int {
		return cmp.Compare(second.Size, first.Size)
	})
	return sizes
}

func (p Perfume) noteDirectionPoints() map[Direction]int {
	points := map[Direction]int{}
	seenLayer := map[Layer]bool{}

	for _, note := range p.Notes {
		weight := 1
		if !seenLayer[note.Layer] {
			seenLayer[note.Layer] = true
			weight = 2
		}

		slug, ok := NoteImageSlug(note.Name)
		if !ok {
			continue
		}
		direction, found := noteDirections[slug]
		if !found {
			continue
		}
		points[direction] += weight
	}
	return points
}

func estimatedDirectionSize(points, top int) int {
	if top == 0 {
		return 2
	}
	if 3*points >= 2*top {
		return 3
	}
	if 3*points >= top {
		return 2
	}
	return 1
}
