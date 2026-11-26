package perfume

import "slices"

// ColorDirections lists the tagged directions with the chosen main direction first.
func (p Perfume) ColorDirections() []Direction {
	var directions []Direction
	for _, direction := range Directions() {
		if p.HasTag(TagKindDirection, string(direction)) {
			directions = append(directions, direction)
		}
	}

	chosen := slices.Index(directions, p.MainDirection)
	if chosen > 0 {
		directions = slices.Insert(slices.Delete(directions, chosen, chosen+1), 0, p.MainDirection)
	}
	return directions
}
