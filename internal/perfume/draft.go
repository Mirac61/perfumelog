package perfume

// Draft is what a data source knows about a perfume. The user checks it before it is saved.
type Draft struct {
	Name            string
	Brand           string
	Concentration   Concentration
	ReleaseYear     int
	Notes           []Note
	Directions      []Direction
	Seasons         []Season
	Daytimes        []Daytime
	Occasions       []Occasion
	ListedSillage   *int
	ListedLongevity *int
	ImageURL        string
}
