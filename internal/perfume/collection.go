package perfume

import (
	"cmp"
	"slices"
	"strings"
)

type SortOrder string

const (
	SortByName   SortOrder = "name"
	SortByBrand  SortOrder = "brand"
	SortByNewest SortOrder = "newest"
	SortByLiking SortOrder = "liking"
	SortByStock  SortOrder = "stock"
)

func SortOrders() []SortOrder {
	return []SortOrder{SortByName, SortByBrand, SortByNewest, SortByLiking, SortByStock}
}

func (s SortOrder) Label() string {
	switch s {
	case SortByBrand:
		return "Marke"
	case SortByNewest:
		return "Neu"
	case SortByLiking:
		return "Gefallen"
	case SortByStock:
		return "Bestand"
	default:
		return "Name"
	}
}

// Filter narrows the inventory. A zero field filters nothing.
type Filter struct {
	Query     string
	Direction Direction
	Fill      FillLevel
	Sort      SortOrder
}

func (f Filter) Active() bool {
	return f.Query != "" || f.Direction != "" || f.Fill != ""
}

func (f Filter) EffectiveSort() SortOrder {
	if f.Sort == "" {
		return SortByName
	}
	return f.Sort
}

func SortPerfumes(perfumes []Perfume, order SortOrder) {
	slices.SortStableFunc(perfumes, func(first, second Perfume) int {
		return comparePerfumes(first, second, order)
	})
}

func comparePerfumes(first, second Perfume, order SortOrder) int {
	switch order {
	case SortByBrand:
		return cmp.Or(compareText(first.Brand, second.Brand), compareText(first.Name, second.Name))
	case SortByNewest:
		return cmp.Or(second.CreatedAt.Compare(first.CreatedAt), cmp.Compare(second.ID, first.ID))
	case SortByLiking:
		return cmp.Or(cmp.Compare(likingRank(second.Liking), likingRank(first.Liking)), compareText(first.Name, second.Name))
	case SortByStock:
		return cmp.Or(
			cmp.Compare(stockRank(first.FillLevel), stockRank(second.FillLevel)),
			compareRemaining(first.RemainingML, second.RemainingML),
			compareText(first.Name, second.Name),
		)
	default:
		return cmp.Or(compareText(first.Name, second.Name), compareText(first.Brand, second.Brand))
	}
}

func compareText(first, second string) int {
	return strings.Compare(strings.ToLower(first), strings.ToLower(second))
}

func likingRank(liking *int) int {
	if liking == nil {
		return 0
	}
	return *liking
}

// Low bottles come first so they are easy to spot; empty ones sit at the end.
func stockRank(level FillLevel) int {
	switch level {
	case FillLevelLow:
		return 1
	case FillLevelHalf:
		return 2
	case FillLevelFull:
		return 3
	case FillLevelEmpty:
		return 4
	default:
		return 3
	}
}

func compareRemaining(first, second *int) int {
	if first == nil && second == nil {
		return 0
	}
	if first == nil {
		return 1
	}
	if second == nil {
		return -1
	}
	return cmp.Compare(*first, *second)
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
