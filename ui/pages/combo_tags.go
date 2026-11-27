package pages

import (
	"perfumelog/internal/perfume"
	"strings"
)

func comboTagText(tags []perfume.Tag) string {
	labels := make([]string, 0, len(tags))
	for _, tag := range tags {
		labels = append(labels, comboTagLabel(tag))
	}
	return strings.Join(labels, " · ")
}

func comboTagLabel(tag perfume.Tag) string {
	switch tag.Kind {
	case perfume.TagKindOccasion:
		if occasion, known := perfume.ParseValue(tag.Value, perfume.Occasions()); known {
			return occasion.Label()
		}
	case perfume.TagKindSeason:
		if season, known := perfume.ParseValue(tag.Value, perfume.Seasons()); known {
			return season.Label()
		}
	}
	return tag.Value
}
