package perfume

func (c Concentration) Label() string {
	switch c {
	case ConcentrationEDT:
		return "Eau de Toilette"
	case ConcentrationEDP:
		return "Eau de Parfum"
	case ConcentrationParfum:
		return "Parfum"
	case ConcentrationEDC:
		return "Eau de Cologne"
	case ConcentrationExtrait:
		return "Extrait"
	case ConcentrationOther:
		return "Anderes"
	}
	return ""
}

func (b BottleKind) Label() string {
	switch b {
	case BottleKindBottle:
		return "Flakon"
	case BottleKindSample:
		return "Probe"
	case BottleKindDecant:
		return "Abfüllung"
	}
	return ""
}

func (f FillLevel) Label() string {
	switch f {
	case FillLevelFull:
		return "voll"
	case FillLevelHalf:
		return "halb"
	case FillLevelLow:
		return "fast leer"
	case FillLevelEmpty:
		return "leer"
	}
	return ""
}

func (d Direction) Label() string {
	switch d {
	case DirectionCitrusFresh:
		return "zitrisch, frisch"
	case DirectionAquatic:
		return "aquatisch"
	case DirectionGreenAromatic:
		return "grün, aromatisch"
	case DirectionFloral:
		return "blumig"
	case DirectionFruity:
		return "fruchtig"
	case DirectionWoody:
		return "holzig"
	case DirectionSpicy:
		return "würzig"
	case DirectionSweetGourmand:
		return "süß, Gourmand"
	case DirectionAmber:
		return "Amber, orientalisch"
	case DirectionLeather:
		return "ledrig"
	case DirectionSmoky:
		return "rauchig"
	case DirectionOud:
		return "Oud"
	case DirectionPowderyMusk:
		return "pudrig, Moschus"
	}
	return ""
}

func (s Season) Label() string {
	switch s {
	case SeasonSpring:
		return "Frühling"
	case SeasonSummer:
		return "Sommer"
	case SeasonAutumn:
		return "Herbst"
	case SeasonWinter:
		return "Winter"
	}
	return ""
}

func (d Daytime) Label() string {
	switch d {
	case DaytimeDay:
		return "Tag"
	case DaytimeEvening:
		return "Abend"
	}
	return ""
}

func (o Occasion) Label() string {
	switch o {
	case OccasionWork:
		return "Uni/Arbeit"
	case OccasionDaily:
		return "Alltag"
	case OccasionDate:
		return "Date"
	case OccasionGoingOut:
		return "Ausgehen"
	case OccasionSport:
		return "Sport"
	case OccasionFestive:
		return "festlich"
	}
	return ""
}

func (l Layer) Label() string {
	switch l {
	case LayerTop:
		return "Kopf"
	case LayerHeart:
		return "Herz"
	case LayerBase:
		return "Basis"
	}
	return ""
}

func (s Source) Label() string {
	switch s {
	case SourceFragella:
		return "Fragella"
	case SourceScento:
		return "Scento"
	case SourceManual:
		return "Handeingabe"
	}
	return ""
}

func SillageLabel(level int) string {
	switch level {
	case 1:
		return "hautnah"
	case 2:
		return "leicht"
	case 3:
		return "mittel"
	case 4:
		return "stark"
	case 5:
		return "raumfüllend"
	}
	return ""
}

func LongevityLabel(level int) string {
	switch level {
	case 1:
		return "sehr kurz"
	case 2:
		return "kurz"
	case 3:
		return "mittel"
	case 4:
		return "lang"
	case 5:
		return "sehr lang"
	}
	return ""
}

func Concentrations() []Concentration {
	return []Concentration{ConcentrationEDT, ConcentrationEDP, ConcentrationParfum, ConcentrationEDC, ConcentrationExtrait, ConcentrationOther}
}

func BottleKinds() []BottleKind {
	return []BottleKind{BottleKindBottle, BottleKindSample, BottleKindDecant}
}

func FillLevels() []FillLevel {
	return []FillLevel{FillLevelFull, FillLevelHalf, FillLevelLow, FillLevelEmpty}
}

func Directions() []Direction {
	return []Direction{
		DirectionCitrusFresh, DirectionAquatic, DirectionGreenAromatic,
		DirectionFloral, DirectionFruity, DirectionWoody, DirectionSpicy,
		DirectionSweetGourmand, DirectionAmber,
		DirectionLeather, DirectionSmoky, DirectionOud, DirectionPowderyMusk,
	}
}

func Seasons() []Season {
	return []Season{SeasonSpring, SeasonSummer, SeasonAutumn, SeasonWinter}
}

func Daytimes() []Daytime {
	return []Daytime{DaytimeDay, DaytimeEvening}
}

func Occasions() []Occasion {
	return []Occasion{OccasionWork, OccasionDaily, OccasionDate, OccasionGoingOut, OccasionSport, OccasionFestive}
}

func Sources() []Source {
	return []Source{SourceManual, SourceFragella, SourceScento}
}

func Layers() []Layer {
	return []Layer{LayerTop, LayerHeart, LayerBase, LayerUnsorted}
}
