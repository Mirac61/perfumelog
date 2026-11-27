package store

import (
	"context"
	"database/sql"
	"fmt"
	"perfumelog/internal/perfume"
	"time"
)

type seedPerfumeData struct {
	Brand           string
	Name            string
	Concentration   perfume.Concentration
	ReleaseYear     int
	BottleKind      perfume.BottleKind
	SizeML          int
	RemainingML     *int
	FillLevel       perfume.FillLevel
	ListedSillage   *int
	OwnSillage      *int
	ListedLongevity *int
	OwnLongevity    *int
	Liking          *int
	MainDirection   perfume.Direction
	DupeOfBrand     string
	DupeOfName      string
	PersonalNote    string
	TopNotes        []string
	HeartNotes      []string
	BaseNotes       []string
	Directions      []perfume.Direction
	Seasons         []perfume.Season
	Occasions       []perfume.Occasion
	Daytimes        []perfume.Daytime
}

type seedComboData struct {
	FirstPerfume  string
	SecondPerfume string
	Rating        *int
	Note          string
	Occasions     []perfume.Occasion
	Seasons       []perfume.Season
}

// Seed fügt Test-Parfüms und Layering-Kombis ein, sofern sie noch nicht existieren.
func Seed(ctx context.Context, database *sql.DB, userID int64) (int, int, error) {
	perfumeStore := NewPerfumeStore(database)
	comboStore := NewComboStore(database, perfumeStore)

	perfumeIDs, createdPerfumes, err := seedPerfumes(ctx, perfumeStore, database, userID)
	if err != nil {
		return 0, 0, fmt.Errorf("seed perfumes: %w", err)
	}

	createdCombos, err := seedCombos(ctx, comboStore, database, userID, perfumeIDs)
	if err != nil {
		return createdPerfumes, 0, fmt.Errorf("seed combos: %w", err)
	}

	return createdPerfumes, createdCombos, nil
}

func seedPerfumes(ctx context.Context, store *PerfumeStore, database *sql.DB, userID int64) (map[string]int64, int, error) {
	existingIDs, err := queryExistingPerfumes(ctx, database, userID)
	if err != nil {
		return nil, 0, err
	}

	createdCount := 0
	catalog := testPerfumeCatalog()

	for _, item := range catalog {
		key := item.Brand + "|" + item.Name
		if _, exists := existingIDs[key]; exists {
			continue
		}

		perfumeModel := buildPerfume(item, userID)
		id, err := store.Create(ctx, userID, perfumeModel)
		if err != nil {
			return nil, 0, fmt.Errorf("create %s: %w", item.Name, err)
		}

		existingIDs[key] = id
		createdCount++
	}

	return existingIDs, createdCount, nil
}

func queryExistingPerfumes(ctx context.Context, database *sql.DB, userID int64) (map[string]int64, error) {
	rows, err := database.QueryContext(ctx, "SELECT id, brand, name FROM perfumes WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("query perfumes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	existing := make(map[string]int64)
	for rows.Next() {
		var id int64
		var brand, name string
		if err := rows.Scan(&id, &brand, &name); err != nil {
			return nil, fmt.Errorf("scan perfume: %w", err)
		}
		existing[brand+"|"+name] = id
	}

	return existing, rows.Err()
}

func seedCombos(ctx context.Context, store *ComboStore, database *sql.DB, userID int64, perfumeIDs map[string]int64) (int, error) {
	existingPairs, err := queryExistingCombos(ctx, database, userID)
	if err != nil {
		return 0, err
	}

	createdCount := 0
	combos := testComboCatalog()

	for _, item := range combos {
		firstID, firstOK := perfumeIDs[item.FirstPerfume]
		secondID, secondOK := perfumeIDs[item.SecondPerfume]
		if !firstOK || !secondOK {
			continue
		}

		pairKey := comboPairKey(firstID, secondID)
		if existingPairs[pairKey] {
			continue
		}

		comboModel := buildCombo(firstID, secondID, userID, item)
		if _, err := store.Create(ctx, userID, comboModel); err != nil {
			return 0, fmt.Errorf("create combo %s + %s: %w", item.FirstPerfume, item.SecondPerfume, err)
		}

		existingPairs[pairKey] = true
		createdCount++
	}

	return createdCount, nil
}

func queryExistingCombos(ctx context.Context, database *sql.DB, userID int64) (map[string]bool, error) {
	rows, err := database.QueryContext(ctx, "SELECT first_perfume_id, second_perfume_id FROM combos WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("query combos: %w", err)
	}
	defer func() { _ = rows.Close() }()

	pairs := make(map[string]bool)
	for rows.Next() {
		var firstID, secondID int64
		if err := rows.Scan(&firstID, &secondID); err != nil {
			return nil, fmt.Errorf("scan combo: %w", err)
		}
		pairs[comboPairKey(firstID, secondID)] = true
	}

	return pairs, rows.Err()
}

func comboPairKey(firstID, secondID int64) string {
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}
	return fmt.Sprintf("%d|%d", firstID, secondID)
}

func buildPerfume(data seedPerfumeData, userID int64) perfume.Perfume {
	now := time.Now().UTC()
	notes := makeNotes(data.TopNotes, data.HeartNotes, data.BaseNotes)
	tags := makeTags(data.Directions, data.Seasons, data.Occasions, data.Daytimes)

	return perfume.Perfume{
		UserID:          userID,
		Name:            data.Name,
		Brand:           data.Brand,
		Concentration:   data.Concentration,
		ReleaseYear:     data.ReleaseYear,
		BottleKind:      data.BottleKind,
		SizeML:          data.SizeML,
		RemainingML:     data.RemainingML,
		FillLevel:       data.FillLevel,
		ListedSillage:   data.ListedSillage,
		OwnSillage:      data.OwnSillage,
		ListedLongevity: data.ListedLongevity,
		OwnLongevity:    data.OwnLongevity,
		Liking:          data.Liking,
		PersonalNote:    data.PersonalNote,
		MainDirection:   data.MainDirection,
		DupeOfBrand:     data.DupeOfBrand,
		DupeOfName:      data.DupeOfName,
		Source:          perfume.SourceManual,
		CreatedAt:       now,
		UpdatedAt:       now,
		Notes:           notes,
		Tags:            tags,
	}
}

func makeNotes(top, heart, base []string) []perfume.Note {
	var notes []perfume.Note
	appendNotes := func(names []string, layer perfume.Layer) {
		for position, name := range names {
			notes = append(notes, perfume.Note{Layer: layer, Position: position, Name: name})
		}
	}
	appendNotes(top, perfume.LayerTop)
	appendNotes(heart, perfume.LayerHeart)
	appendNotes(base, perfume.LayerBase)
	return notes
}

func makeTags(directions []perfume.Direction, seasons []perfume.Season, occasions []perfume.Occasion, daytimes []perfume.Daytime) []perfume.Tag {
	var tags []perfume.Tag
	for _, direction := range directions {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindDirection, Value: string(direction)})
	}
	for _, season := range seasons {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindSeason, Value: string(season)})
	}
	for _, occasion := range occasions {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: string(occasion)})
	}
	for _, daytime := range daytimes {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindDaytime, Value: string(daytime)})
	}
	return tags
}

func buildCombo(firstID, secondID, userID int64, data seedComboData) perfume.Combo {
	now := time.Now().UTC()
	var tags []perfume.Tag
	for _, occasion := range data.Occasions {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: string(occasion)})
	}
	for _, season := range data.Seasons {
		tags = append(tags, perfume.Tag{Kind: perfume.TagKindSeason, Value: string(season)})
	}

	return perfume.Combo{
		UserID:          userID,
		FirstPerfumeID:  firstID,
		SecondPerfumeID: secondID,
		Rating:          data.Rating,
		Note:            data.Note,
		CreatedAt:       now,
		UpdatedAt:       now,
		Tags:            tags,
	}
}

func pointer(val int) *int {
	return &val
}

func testPerfumeCatalog() []seedPerfumeData {
	return []seedPerfumeData{
		{
			Brand:           "Montale",
			Name:            "Arabians Tonka",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2019,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          100,
			RemainingML:     pointer(85),
			FillLevel:       perfume.FillLevelFull,
			ListedSillage:   pointer(5),
			OwnSillage:      pointer(5),
			ListedLongevity: pointer(5),
			OwnLongevity:    pointer(5),
			Liking:          pointer(5),
			MainDirection:   perfume.DirectionSweetGourmand,
			PersonalNote:    "Extrem starker Duft. 2 Sprüher reichen für den ganzen Abend. Wunderschöne süße Tonkabohne mit Oud.",
			TopNotes:        []string{"Safran", "Bergamotte"},
			HeartNotes:      []string{"Agarholz (Oud)", "Bulgarische Rose"},
			BaseNotes:       []string{"Tonkabohne", "Zuckerrohr", "Amber", "Weißer Moschus", "Eichenmoos"},
			Directions:      []perfume.Direction{perfume.DirectionSweetGourmand, perfume.DirectionAmber, perfume.DirectionOud, perfume.DirectionSpicy},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionGoingOut, perfume.OccasionDate, perfume.OccasionFestive},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
		{
			Brand:           "Montale",
			Name:            "Black Aoud",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2006,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          100,
			RemainingML:     pointer(50),
			FillLevel:       perfume.FillLevelHalf,
			ListedSillage:   pointer(5),
			OwnSillage:      pointer(4),
			ListedLongevity: pointer(5),
			OwnLongevity:    pointer(5),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionOud,
			PersonalNote:    "Dunkle, samtige Rose mit kräftigem medizinischem Oud. Sehr präsenter Nischenduft.",
			TopNotes:        []string{"Mandarine", "Rosenblatt"},
			HeartNotes:      []string{"Agarholz (Oud)", "Patschuli"},
			BaseNotes:       []string{"Moschus", "Labdanum"},
			Directions:      []perfume.Direction{perfume.DirectionOud, perfume.DirectionFloral, perfume.DirectionWoody},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionGoingOut, perfume.OccasionFestive},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
		{
			Brand:           "Mancera",
			Name:            "Cedrat Boise",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2011,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          120,
			RemainingML:     pointer(95),
			FillLevel:       perfume.FillLevelFull,
			ListedSillage:   pointer(4),
			OwnSillage:      pointer(4),
			ListedLongevity: pointer(4),
			OwnLongevity:    pointer(4),
			Liking:          pointer(5),
			MainDirection:   perfume.DirectionCitrusFresh,
			PersonalNote:    "Der perfekte Nischen-Allrounder. Fruchtig-zitrischer Auftakt, der in cremiges Leder und Holz übergeht.",
			TopNotes:        []string{"Sizilianische Zitrone", "Schwarze Johannisbeere", "Bergamotte"},
			HeartNotes:      []string{"Patschuliblatt", "Jasmin"},
			BaseNotes:       []string{"Zeder", "Leder", "Sandelholz", "Vanille", "Weißer Moschus", "Moos"},
			Directions:      []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionWoody, perfume.DirectionFruity, perfume.DirectionLeather},
			Seasons:         []perfume.Season{perfume.SeasonSpring, perfume.SeasonSummer, perfume.SeasonAutumn},
			Occasions:       []perfume.Occasion{perfume.OccasionDaily, perfume.OccasionWork, perfume.OccasionDate},
			Daytimes:        []perfume.Daytime{perfume.DaytimeDay, perfume.DaytimeEvening},
		},
		{
			Brand:           "Mancera",
			Name:            "Red Tobacco",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2017,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          120,
			RemainingML:     pointer(40),
			FillLevel:       perfume.FillLevelHalf,
			ListedSillage:   pointer(5),
			OwnSillage:      pointer(5),
			ListedLongevity: pointer(5),
			OwnLongevity:    pointer(5),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionSmoky,
			PersonalNote:    "Nukleare Haltbarkeit. Warmer, rauchiger Zimt-Tabak. Die ersten 20 Minuten intensiv, danach ein Traum.",
			TopNotes:        []string{"Zimt", "Agarholz (Oud)", "Weihrauch", "Safran", "Muskat", "Grüner Apfel", "Birne"},
			HeartNotes:      []string{"Patschuli", "Jasmin"},
			BaseNotes:       []string{"Tabak", "Vanille", "Bernstein", "Guajakholz", "Sandelholz", "Weißer Moschus", "Vetiver"},
			Directions:      []perfume.Direction{perfume.DirectionSmoky, perfume.DirectionSpicy, perfume.DirectionWoody, perfume.DirectionSweetGourmand},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionGoingOut, perfume.OccasionDate},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
		{
			Brand:           "Lattafa",
			Name:            "Khamrah",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2022,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          100,
			RemainingML:     pointer(90),
			FillLevel:       perfume.FillLevelFull,
			ListedSillage:   pointer(4),
			OwnSillage:      pointer(4),
			ListedLongevity: pointer(5),
			OwnLongevity:    pointer(5),
			Liking:          pointer(5),
			MainDirection:   perfume.DirectionSweetGourmand,
			DupeOfBrand:     "By Kilian",
			DupeOfName:      "Angels' Share",
			PersonalNote:    "Wunderbarer Gourmand mit Datteln, Praline und Zimt. Unglaubliches Preis-Leistungs-Verhältnis.",
			TopNotes:        []string{"Zimt", "Muskatnuss", "Bergamotte"},
			HeartNotes:      []string{"Dattel", "Praline", "Tuberose"},
			BaseNotes:       []string{"Vanille", "Tonkabohne", "Benzoeharz", "Myrrhe", "Amberholz"},
			Directions:      []perfume.Direction{perfume.DirectionSweetGourmand, perfume.DirectionSpicy, perfume.DirectionAmber},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionDate, perfume.OccasionGoingOut, perfume.OccasionFestive},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
		{
			Brand:           "Lattafa",
			Name:            "Asad",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2021,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          100,
			RemainingML:     pointer(75),
			FillLevel:       perfume.FillLevelFull,
			ListedSillage:   pointer(4),
			OwnSillage:      pointer(4),
			ListedLongevity: pointer(4),
			OwnLongevity:    pointer(4),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionSpicy,
			DupeOfBrand:     "Dior",
			DupeOfName:      "Sauvage Elixir",
			PersonalNote:    "Würziger Pfeffer-Auftakt mit dunkler Vanille und Kaffee. Sehr nah an Sauvage Elixir.",
			TopNotes:        []string{"Schwarzer Pfeffer", "Ananas", "Tabak"},
			HeartNotes:      []string{"Kaffee", "Patschuli", "Iris"},
			BaseNotes:       []string{"Bernstein", "Vanille", "Trockene Hölzer", "Benzoeharz", "Labdanum"},
			Directions:      []perfume.Direction{perfume.DirectionSpicy, perfume.DirectionAmber, perfume.DirectionWoody},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter, perfume.SeasonSpring},
			Occasions:       []perfume.Occasion{perfume.OccasionDaily, perfume.OccasionWork, perfume.OccasionGoingOut},
			Daytimes:        []perfume.Daytime{perfume.DaytimeDay, perfume.DaytimeEvening},
		},
		{
			Brand:           "Lattafa",
			Name:            "Bade'e Al Oud (Oud for Glory)",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2020,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          100,
			RemainingML:     pointer(30),
			FillLevel:       perfume.FillLevelHalf,
			ListedSillage:   pointer(4),
			OwnSillage:      pointer(4),
			ListedLongevity: pointer(4),
			OwnLongevity:    pointer(4),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionOud,
			DupeOfBrand:     "Initio Parfums Privés",
			DupeOfName:      "Oud for Greatness",
			PersonalNote:    "Dunkles, rauchiges Oud mit feinem Lavendel und Safran. Hochwertig verarbeitet.",
			TopNotes:        []string{"Safran", "Muskatnuss", "Lavendel"},
			HeartNotes:      []string{"Agarholz (Oud)", "Patschuli"},
			BaseNotes:       []string{"Agarholz (Oud)", "Patschuli", "Moschus"},
			Directions:      []perfume.Direction{perfume.DirectionOud, perfume.DirectionSmoky, perfume.DirectionSpicy, perfume.DirectionWoody},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionGoingOut, perfume.OccasionFestive},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
		{
			Brand:           "Maison Alhambra",
			Name:            "Tobacco Touch",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2022,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          80,
			RemainingML:     pointer(65),
			FillLevel:       perfume.FillLevelFull,
			ListedSillage:   pointer(4),
			OwnSillage:      pointer(3),
			ListedLongevity: pointer(4),
			OwnLongevity:    pointer(4),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionSmoky,
			DupeOfBrand:     "Tom Ford",
			DupeOfName:      "Tobacco Vanille",
			PersonalNote:    "Sehr gelungener Klon von Tobacco Vanille. Warmer Pfeifentabak mit cremigem Kakao und Trockenfrüchten.",
			TopNotes:        []string{"Tabak", "Würzige Noten"},
			HeartNotes:      []string{"Vanille", "Kakao", "Tonkabohne"},
			BaseNotes:       []string{"Trockenfrüchte", "Holzige Noten"},
			Directions:      []perfume.Direction{perfume.DirectionSmoky, perfume.DirectionSweetGourmand, perfume.DirectionSpicy},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionDate, perfume.OccasionGoingOut, perfume.OccasionDaily},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
		{
			Brand:           "Maison Alhambra",
			Name:            "Woody Oud",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2022,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          80,
			RemainingML:     pointer(40),
			FillLevel:       perfume.FillLevelHalf,
			ListedSillage:   pointer(3),
			OwnSillage:      pointer(3),
			ListedLongevity: pointer(3),
			OwnLongevity:    pointer(3),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionOud,
			DupeOfBrand:     "Tom Ford",
			DupeOfName:      "Oud Wood",
			PersonalNote:    "Elegantes, unaufdringliches Oud mit Rosenholz und Kardamom. Bürotauglich.",
			TopNotes:        []string{"Agarholz (Oud)", "Rosenholz"},
			HeartNotes:      []string{"Kardamom", "Szechuanpfeffer", "Sandelholz"},
			BaseNotes:       []string{"Vetiver", "Tonkabohne", "Vanille", "Bernstein"},
			Directions:      []perfume.Direction{perfume.DirectionOud, perfume.DirectionWoody, perfume.DirectionSpicy},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter, perfume.SeasonSpring},
			Occasions:       []perfume.Occasion{perfume.OccasionWork, perfume.OccasionDaily, perfume.OccasionDate},
			Daytimes:        []perfume.Daytime{perfume.DaytimeDay, perfume.DaytimeEvening},
		},
		{
			Brand:           "Maison Alhambra",
			Name:            "Porto Neroli",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2022,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          80,
			RemainingML:     pointer(12),
			FillLevel:       perfume.FillLevelLow,
			ListedSillage:   pointer(3),
			OwnSillage:      pointer(3),
			ListedLongevity: pointer(3),
			OwnLongevity:    pointer(3),
			Liking:          pointer(4),
			MainDirection:   perfume.DirectionCitrusFresh,
			DupeOfBrand:     "Tom Ford",
			DupeOfName:      "Neroli Portofino",
			PersonalNote:    "Italienischer Sommer im Flakon. Frische Orangenblüten und Zitrone. Fast leer!",
			TopNotes:        []string{"Neroli", "Zitrone", "Mandarine", "Bitterorange"},
			HeartNotes:      []string{"Orangenblüte", "Jasmin"},
			BaseNotes:       []string{"Bernstein", "Angelika", "Moschus"},
			Directions:      []perfume.Direction{perfume.DirectionCitrusFresh, perfume.DirectionFloral},
			Seasons:         []perfume.Season{perfume.SeasonSpring, perfume.SeasonSummer},
			Occasions:       []perfume.Occasion{perfume.OccasionDaily, perfume.OccasionWork, perfume.OccasionSport},
			Daytimes:        []perfume.Daytime{perfume.DaytimeDay},
		},
		{
			Brand:           "Maison Alhambra",
			Name:            "Kismet Angel",
			Concentration:   perfume.ConcentrationEDP,
			ReleaseYear:     2020,
			BottleKind:      perfume.BottleKindBottle,
			SizeML:          100,
			RemainingML:     pointer(80),
			FillLevel:       perfume.FillLevelFull,
			ListedSillage:   pointer(4),
			OwnSillage:      pointer(4),
			ListedLongevity: pointer(4),
			OwnLongevity:    pointer(4),
			Liking:          pointer(5),
			MainDirection:   perfume.DirectionSweetGourmand,
			DupeOfBrand:     "By Kilian",
			DupeOfName:      "Angels' Share",
			PersonalNote:    "Feiner Cognac-Zimt-Apfelkuchen Duft mit Vanille und Praline.",
			TopNotes:        []string{"Cognac", "Zimt", "Kardamom"},
			HeartNotes:      []string{"Karamell", "Tonkabohne", "Praline"},
			BaseNotes:       []string{"Vanille", "Sandelholz", "Amber"},
			Directions:      []perfume.Direction{perfume.DirectionSweetGourmand, perfume.DirectionAmber, perfume.DirectionSpicy},
			Seasons:         []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
			Occasions:       []perfume.Occasion{perfume.OccasionDate, perfume.OccasionGoingOut, perfume.OccasionFestive},
			Daytimes:        []perfume.Daytime{perfume.DaytimeEvening},
		},
	}
}

func testComboCatalog() []seedComboData {
	return []seedComboData{
		{
			FirstPerfume:  "Mancera|Cedrat Boise",
			SecondPerfume: "Maison Alhambra|Tobacco Touch",
			Rating:        pointer(5),
			Note:          "Zuerst Tobacco Touch aufsprühen (Basis), danach Cedrat Boise darüber. Die Zitrone und Johannisbeere nehmen dem Tabak die Schwere, genial für den Übergang Herbst/Winter!",
			Occasions:     []perfume.Occasion{perfume.OccasionDate, perfume.OccasionDaily, perfume.OccasionGoingOut},
			Seasons:       []perfume.Season{perfume.SeasonAutumn, perfume.SeasonWinter},
		},
		{
			FirstPerfume:  "Lattafa|Bade'e Al Oud (Oud for Glory)",
			SecondPerfume: "Lattafa|Khamrah",
			Rating:        pointer(4),
			Note:          "Zuerst Oud for Glory, dann Khamrah darüber. Das herbe Oud fängt die starke Gourmand-Süße von Khamrah perfekt ab.",
			Occasions:     []perfume.Occasion{perfume.OccasionGoingOut, perfume.OccasionFestive},
			Seasons:       []perfume.Season{perfume.SeasonWinter},
		},
		{
			FirstPerfume:  "Mancera|Cedrat Boise",
			SecondPerfume: "Maison Alhambra|Porto Neroli",
			Rating:        pointer(4),
			Note:          "Cedrat Boise zuerst, dann Porto Neroli für extra frische Orangenblüte. Hält den ganzen Sommertag.",
			Occasions:     []perfume.Occasion{perfume.OccasionDaily, perfume.OccasionWork, perfume.OccasionSport},
			Seasons:       []perfume.Season{perfume.SeasonSpring, perfume.SeasonSummer},
		},
	}
}
