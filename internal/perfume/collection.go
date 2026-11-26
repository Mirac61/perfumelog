package perfume

import (
	"slices"
	"strings"
)

// Filter narrows the inventory. A zero field filters nothing.
type Filter struct {
	Query     string
	Direction Direction
	Fill      FillLevel
}

func (f Filter) Active() bool {
	return f != Filter{}
}

func (f Filter) Matches(item Perfume) bool {
	if f.Direction != "" && !item.HasTag(TagKindDirection, string(f.Direction)) {
		return false
	}
	if f.Fill != "" && item.FillLevel != f.Fill {
		return false
	}
	return item.mentions(strings.ToLower(strings.TrimSpace(f.Query)))
}

func (p Perfume) HasTag(kind TagKind, value string) bool {
	return slices.Contains(p.Tags, Tag{Kind: kind, Value: value})
}

func (p Perfume) mentions(query string) bool {
	texts := []string{p.Name, p.Brand, p.DupeOfName, p.DupeOfBrand}
	for _, note := range p.Notes {
		texts = append(texts, note.Name)
	}
	return slices.ContainsFunc(texts, func(text string) bool {
		return strings.Contains(strings.ToLower(text), query)
	})
}

type DirectionCount struct {
	Direction Direction
	Count     int
}

// Summary holds the numbers above the inventory. Empty bottles only count as not there.
type Summary struct {
	Total        int
	Low          int
	PerDirection []DirectionCount
}

func Summarize(perfumes []Perfume) Summary {
	var summary Summary
	counts := map[Direction]int{}
	for _, item := range perfumes {
		if item.FillLevel == FillLevelEmpty {
			continue
		}
		summary.Total++
		if item.FillLevel == FillLevelLow {
			summary.Low++
		}
		for _, direction := range Directions() {
			if item.HasTag(TagKindDirection, string(direction)) {
				counts[direction]++
			}
		}
	}

	for _, direction := range Directions() {
		if counts[direction] > 0 {
			summary.PerDirection = append(summary.PerDirection, DirectionCount{Direction: direction, Count: counts[direction]})
		}
	}
	return summary
}
