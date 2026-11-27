package perfume

func FillLevelFor(remainingML, sizeML int) FillLevel {
	if remainingML <= 0 {
		return FillLevelEmpty
	}
	if remainingML*5 <= sizeML {
		return FillLevelLow
	}
	if remainingML*4 <= sizeML*3 {
		return FillLevelHalf
	}
	return FillLevelFull
}

// SetRemaining is the single place that derives FillLevel from RemainingML.
func (p *Perfume) SetRemaining(remainingML *int) {
	p.RemainingML = remainingML
	inBounds := remainingML != nil && p.SizeML > 0 && *remainingML >= 0 && *remainingML <= p.SizeML
	if inBounds {
		p.FillLevel = FillLevelFor(*remainingML, p.SizeML)
	}
}
