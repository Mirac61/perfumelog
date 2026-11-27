package perfume

import "time"

type Concentration string

const (
	ConcentrationEDT     Concentration = "edt"
	ConcentrationEDP     Concentration = "edp"
	ConcentrationParfum  Concentration = "parfum"
	ConcentrationEDC     Concentration = "edc"
	ConcentrationExtrait Concentration = "extrait"
	ConcentrationOther   Concentration = "other"
)

type BottleKind string

const (
	BottleKindBottle BottleKind = "bottle"
	BottleKindSample BottleKind = "sample"
	BottleKindDecant BottleKind = "decant"
)

type FillLevel string

const (
	FillLevelFull  FillLevel = "full"
	FillLevelHalf  FillLevel = "half"
	FillLevelLow   FillLevel = "low"
	FillLevelEmpty FillLevel = "empty"
)

type Direction string

const (
	DirectionCitrusFresh   Direction = "citrus_fresh"
	DirectionAquatic       Direction = "aquatic"
	DirectionGreenAromatic Direction = "green_aromatic"
	DirectionFloral        Direction = "floral"
	DirectionFruity        Direction = "fruity"
	DirectionWoody         Direction = "woody"
	DirectionSpicy         Direction = "spicy"
	DirectionSweetGourmand Direction = "sweet_gourmand"
	DirectionAmber         Direction = "amber"
	DirectionLeather       Direction = "leather"
	DirectionSmoky         Direction = "smoky"
	DirectionOud           Direction = "oud"
	DirectionPowderyMusk   Direction = "powdery_musk"
)

type Season string

const (
	SeasonSpring Season = "spring"
	SeasonSummer Season = "summer"
	SeasonAutumn Season = "autumn"
	SeasonWinter Season = "winter"
)

type Daytime string

const (
	DaytimeDay     Daytime = "day"
	DaytimeEvening Daytime = "evening"
)

type Occasion string

const (
	OccasionWork     Occasion = "work"
	OccasionDaily    Occasion = "daily"
	OccasionDate     Occasion = "date"
	OccasionGoingOut Occasion = "going_out"
	OccasionSport    Occasion = "sport"
	OccasionFestive  Occasion = "festive"
)

type Layer string

const (
	LayerTop      Layer = "top"
	LayerHeart    Layer = "heart"
	LayerBase     Layer = "base"
	LayerUnsorted Layer = "unsorted"
)

type TagKind string

const (
	TagKindDirection TagKind = "direction"
	TagKindSeason    TagKind = "season"
	TagKindDaytime   TagKind = "daytime"
	TagKindOccasion  TagKind = "occasion"
)

type Source string

const (
	SourceManual   Source = "manual"
	SourceFragella Source = "fragella"
	SourceScento   Source = "scento"
)

type PhotoOrigin string

const (
	PhotoOriginOwn    PhotoOrigin = "own"
	PhotoOriginSource PhotoOrigin = "source"
)

type Perfume struct {
	ID              int64
	UserID          int64
	Name            string
	Brand           string
	Concentration   Concentration
	ReleaseYear     int
	BottleKind      BottleKind
	SizeML          int
	RemainingML     *int
	FillLevel       FillLevel
	ListedSillage   *int
	OwnSillage      *int
	ListedLongevity *int
	OwnLongevity    *int
	Liking          *int
	PersonalNote    string
	ReferenceURL    string
	MainDirection   Direction
	DupeOfName      string
	DupeOfBrand     string
	Source          Source
	SourceReference string
	SourceFetchedAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time

	Notes  []Note
	Tags   []Tag
	Photos []Photo
}

func (p Perfume) Sillage() int {
	if p.OwnSillage != nil && *p.OwnSillage > 0 {
		return *p.OwnSillage
	}
	if p.ListedSillage != nil && *p.ListedSillage > 0 {
		return *p.ListedSillage
	}
	return 0
}

func (p Perfume) Longevity() int {
	if p.OwnLongevity != nil && *p.OwnLongevity > 0 {
		return *p.OwnLongevity
	}
	if p.ListedLongevity != nil && *p.ListedLongevity > 0 {
		return *p.ListedLongevity
	}
	return 0
}

// Scales are the levels 1 to 5 that change with experience. Nil means open.
type Scales struct {
	ListedSillage   *int
	OwnSillage      *int
	ListedLongevity *int
	OwnLongevity    *int
}

type Note struct {
	Layer    Layer
	Position int
	Name     string
}

type Tag struct {
	Kind  TagKind
	Value string
}

type Photo struct {
	ID        int64
	PerfumeID int64
	FileName  string
	Origin    PhotoOrigin
	Position  int
	CreatedAt time.Time
}
