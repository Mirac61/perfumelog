package pages

import (
	"perfumelog/internal/layering"
	"perfumelog/internal/perfume"
)

func verdictBadgeClass(verdict layering.Verdict) string {
	switch verdict {
	case layering.VerdictRecommended:
		return "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/30"
	case layering.VerdictGood:
		return "bg-sky-500/15 text-sky-700 dark:text-sky-400 border-sky-500/30"
	case layering.VerdictDaring:
		return "bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30"
	case layering.VerdictNotRecommended:
		return "bg-destructive/15 text-destructive border-destructive/30"
	default:
		return "bg-muted text-muted-foreground border-border"
	}
}

func verdictTextClass(verdict layering.Verdict) string {
	switch verdict {
	case layering.VerdictRecommended:
		return "text-emerald-700 dark:text-emerald-400"
	case layering.VerdictGood:
		return "text-sky-700 dark:text-sky-400"
	case layering.VerdictDaring:
		return "text-amber-700 dark:text-amber-400"
	case layering.VerdictNotRecommended:
		return "text-destructive"
	default:
		return "text-foreground"
	}
}

func harmonySegmentClass(index, score int, verdict layering.Verdict) string {
	if index > score {
		return "bg-muted-foreground/20"
	}
	switch verdict {
	case layering.VerdictRecommended:
		return "bg-emerald-600 dark:bg-emerald-500"
	case layering.VerdictGood:
		return "bg-sky-600 dark:bg-sky-500"
	case layering.VerdictDaring:
		return "bg-amber-500 dark:bg-amber-400"
	case layering.VerdictNotRecommended:
		return "bg-destructive"
	default:
		return "bg-foreground"
	}
}

func statWord(level int, isLongevity bool) string {
	if level <= 0 {
		return "noch offen"
	}
	if isLongevity {
		return perfume.LongevityLabel(level)
	}
	return perfume.SillageLabel(level)
}

func longevityDurationText(level int) string {
	if level <= 0 {
		return ""
	}
	return perfume.LongevityDuration(level)
}

func statDotClass(index, level int) string {
	if index <= level {
		return "bg-foreground"
	}
	return "bg-muted-foreground/25"
}
