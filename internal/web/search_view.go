package web

import (
	"cmp"
	"net/url"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/ui/pages"
	"slices"
)

// searchData shows one kept search the way its address asks for it. Unknown values count as not set.
func searchData(found search, parameters url.Values, owned []perfume.Perfume) pages.SearchData {
	fallback, _ := perfume.ParseValue(parameters.Get("fallback"), []pages.Fallback{pages.FallbackQuota, pages.FallbackDown})
	order, _ := perfume.ParseValue(parameters.Get("sort"), []pages.HitOrder{pages.HitOrderName, pages.HitOrderBrand})
	data := pages.SearchData{
		Lookup:      pages.LookupData{Query: parameters.Get("q"), Notice: fallbackNotice(fallback)},
		SearchID:    found.id,
		Fallback:    fallback,
		Searched:    found.origin,
		Order:       order,
		OnlyDetails: parameters.Get("details") == "1",
		Total:       len(found.hits),
		WithDetails: countWithDetails(found.hits),
		Rest:        found.rest,
	}

	for _, position := range shownHits(found.hits, data.Order, data.OnlyDetails) {
		candidate := found.hits[position]
		data.Hits = append(data.Hits, pages.LookupHit{
			ResultID:  found.resultID(position),
			Candidate: candidate,
			Owned:     isOwned(owned, candidate.Brand, candidate.Name),
		})
	}
	return data
}

// shownHits returns positions in the original list, because a result link names a hit by its position.
func shownHits(hits []source.Candidate, order pages.HitOrder, onlyDetails bool) []int {
	var positions []int
	for position, hit := range hits {
		hidden := onlyDetails && !hit.HasDetails()
		if hidden {
			continue
		}
		positions = append(positions, position)
	}

	slices.SortStableFunc(positions, func(first, second int) int {
		return compareHits(hits[first], hits[second], order)
	})
	return positions
}

func compareHits(first, second source.Candidate, order pages.HitOrder) int {
	switch order {
	case pages.HitOrderName:
		return perfume.CompareText(first.Name, second.Name)
	case pages.HitOrderBrand:
		return cmp.Or(perfume.CompareText(first.Brand, second.Brand), perfume.CompareText(first.Name, second.Name))
	default:
		return 0
	}
}

func countWithDetails(hits []source.Candidate) int {
	var count int
	for _, hit := range hits {
		if hit.HasDetails() {
			count++
		}
	}
	return count
}

func fallbackNotice(fallback pages.Fallback) string {
	switch fallback {
	case pages.FallbackQuota:
		return noticeQuota
	case pages.FallbackDown:
		return noticeFragellaDown
	default:
		return ""
	}
}
