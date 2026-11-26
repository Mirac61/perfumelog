package perfume

// longevityBounds are the hour marks between the levels. The axis ends at 14, shown as "ab 12".
var longevityBounds = [...]int{0, 2, 4, 8, 12, 14}

// LongevityDuration gives the documented wording for a level, see docs/datenquellen.md.
func LongevityDuration(level int) string {
	switch level {
	case 1:
		return "unter 2 Stunden"
	case 2:
		return "2 bis 3 Stunden"
	case 3:
		return "4 bis 7 Stunden"
	case 4:
		return "8 bis 12 Stunden"
	case 5:
		return "über 12 Stunden"
	}
	return ""
}

// LongevitySpan is the stretch of the timeline a level covers, in hours.
func LongevitySpan(level int) (start, end int, ok bool) {
	if level < 1 || level >= len(longevityBounds) {
		return 0, 0, false
	}
	return longevityBounds[level-1], longevityBounds[level], true
}
