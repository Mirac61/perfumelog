package web

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"perfumelog/internal/perfume"
	"perfumelog/internal/source"
	"perfumelog/ui/pages"
	"strconv"
	"strings"
)

// errInvalidForm steht für eine technisch ungültige Eingabe (z. B. keine Zahl
// im Zahlenfeld). Darauf antwortet der Handler mit 400 statt das Formular neu
// zu zeigen.
var errInvalidForm = errors.New("ungültige Eingabe")

func parsePerfumeForm(w http.ResponseWriter, r *http.Request) (pages.PerfumeFormData, error) {
	if err := parseForm(w, r); err != nil {
		return pages.PerfumeFormData{}, errInvalidForm
	}
	return readPerfumeFields(r)
}

func parsePerfumeCreateForm(w http.ResponseWriter, r *http.Request) (form pages.PerfumeFormData, photoData []byte, photoProblem string, err error) {
	isMultipart := strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data")
	if !isMultipart {
		form, err = parsePerfumeForm(w, r)
		return form, nil, "", err
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes)
	if err := r.ParseMultipartForm(maxPhotoBytes); err != nil { //nolint:gosec // MaxBytesReader begrenzt den Body auf 5 MB
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return pages.PerfumeFormData{}, nil, uploadTooBig, nil
		}
		return pages.PerfumeFormData{}, nil, uploadUnreadable, nil
	}
	if formTextBytes(r.PostForm) > maxFormBytes {
		return pages.PerfumeFormData{}, nil, "", errInvalidForm
	}

	form, err = readPerfumeFields(r)
	if err != nil {
		return pages.PerfumeFormData{}, nil, "", err
	}
	photoData, photoProblem = readOptionalUpload(r)
	return form, photoData, photoProblem, nil
}

func readOptionalUpload(r *http.Request) (data []byte, problem string) {
	file, header, err := r.FormFile("photo")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, ""
	}
	if err != nil {
		return nil, uploadUnreadable
	}
	defer func() { _ = file.Close() }()

	if header.Size == 0 {
		return nil, ""
	}
	data, err = io.ReadAll(file)
	if err != nil {
		return nil, uploadUnreadable
	}
	return data, ""
}

func formTextBytes(values url.Values) int {
	total := 0
	for key, entries := range values {
		for _, value := range entries {
			total += len(key) + len(value)
		}
	}
	return total
}

func readPerfumeFields(r *http.Request) (pages.PerfumeFormData, error) {
	form := pages.PerfumeFormData{
		Name:            strings.TrimSpace(r.PostFormValue("name")),
		Brand:           strings.TrimSpace(r.PostFormValue("brand")),
		ReleaseYear:     strings.TrimSpace(r.PostFormValue("release_year")),
		SizeML:          strings.TrimSpace(r.PostFormValue("size_ml")),
		NotesTop:        r.PostFormValue("notes_top"),
		NotesHeart:      r.PostFormValue("notes_heart"),
		NotesBase:       r.PostFormValue("notes_base"),
		NotesList:       r.PostFormValue("notes_list"),
		PersonalNote:    r.PostFormValue("personal_note"),
		ReferenceURL:    strings.TrimSpace(r.PostFormValue("reference_url")),
		ListedSillage:   r.PostFormValue("listed_sillage"),
		OwnSillage:      r.PostFormValue("own_sillage"),
		ListedLongevity: r.PostFormValue("listed_longevity"),
		OwnLongevity:    r.PostFormValue("own_longevity"),
		Liking:          r.PostFormValue("liking"),
		SourceReference: source.Text(r.PostFormValue("source_reference")),
		DupeOfName:      source.Text(r.PostFormValue("dupe_of_name")),
		DupeOfBrand:     source.Text(r.PostFormValue("dupe_of_brand")),
		ImageURL:        strings.TrimSpace(r.PostFormValue("image_url")),
	}

	var err error
	if form.Source, err = parseOptionalDefault(r, "source", perfume.Sources(), perfume.SourceManual); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.Concentration, err = parseOptional(r, "concentration", perfume.Concentrations()); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.BottleKind, err = parseOptionalDefault(r, "bottle_kind", perfume.BottleKinds(), perfume.BottleKindBottle); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.FillLevel, err = parseOptionalDefault(r, "fill_level", perfume.FillLevels(), perfume.FillLevelFull); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.Directions, err = parseMulti(r, "directions", perfume.Directions()); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.MainDirection, err = parseOptional(r, "main_direction", perfume.Directions()); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.Seasons, err = parseMulti(r, "seasons", perfume.Seasons()); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.Daytimes, err = parseMulti(r, "daytimes", perfume.Daytimes()); err != nil {
		return pages.PerfumeFormData{}, err
	}
	if form.Occasions, err = parseMulti(r, "occasions", perfume.Occasions()); err != nil {
		return pages.PerfumeFormData{}, err
	}
	return form, nil
}

func parseOptional[T ~string](r *http.Request, field string, allowed []T) (T, error) {
	var zero T
	if r.PostFormValue(field) == "" {
		return zero, nil
	}
	return parseValue(r.PostFormValue(field), allowed)
}

func parseOptionalDefault[T ~string](r *http.Request, field string, allowed []T, fallback T) (T, error) {
	if r.PostFormValue(field) == "" {
		return fallback, nil
	}
	return parseValue(r.PostFormValue(field), allowed)
}

func parseMulti[T ~string](r *http.Request, field string, allowed []T) ([]T, error) {
	var result []T
	for _, value := range r.PostForm[field] {
		parsed, ok := perfume.ParseValue(value, allowed)
		if !ok {
			return nil, errInvalidForm
		}
		result = append(result, parsed)
	}
	return result, nil
}

func parseValue[T ~string](value string, allowed []T) (T, error) {
	parsed, ok := perfume.ParseValue(value, allowed)
	if !ok {
		return parsed, errInvalidForm
	}
	return parsed, nil
}

func formFromPerfume(value perfume.Perfume) pages.PerfumeFormData {
	form := pages.PerfumeFormData{
		ID:              value.ID,
		Name:            value.Name,
		Brand:           value.Brand,
		Concentration:   value.Concentration,
		BottleKind:      value.BottleKind,
		FillLevel:       value.FillLevel,
		HasRemainingML:  value.RemainingML != nil,
		NotesTop:        joinNotes(value.Notes, perfume.LayerTop),
		NotesHeart:      joinNotes(value.Notes, perfume.LayerHeart),
		NotesBase:       joinNotes(value.Notes, perfume.LayerBase),
		NotesList:       joinNotes(value.Notes, perfume.LayerUnsorted),
		ListedSillage:   levelString(value.ListedSillage),
		OwnSillage:      levelString(value.OwnSillage),
		ListedLongevity: levelString(value.ListedLongevity),
		OwnLongevity:    levelString(value.OwnLongevity),
		Liking:          levelString(value.Liking),
		PersonalNote:    value.PersonalNote,
		ReferenceURL:    value.ReferenceURL,
		MainDirection:   value.MainDirection,
		DupeOfName:      value.DupeOfName,
		DupeOfBrand:     value.DupeOfBrand,
	}
	if value.ReleaseYear != 0 {
		form.ReleaseYear = strconv.Itoa(value.ReleaseYear)
	}
	if value.SizeML != 0 {
		form.SizeML = strconv.Itoa(value.SizeML)
	}
	for _, tag := range value.Tags {
		switch tag.Kind {
		case perfume.TagKindDirection:
			form.Directions = append(form.Directions, perfume.Direction(tag.Value))
		case perfume.TagKindSeason:
			form.Seasons = append(form.Seasons, perfume.Season(tag.Value))
		case perfume.TagKindDaytime:
			form.Daytimes = append(form.Daytimes, perfume.Daytime(tag.Value))
		case perfume.TagKindOccasion:
			form.Occasions = append(form.Occasions, perfume.Occasion(tag.Value))
		}
	}
	return form
}

func toPerfume(form pages.PerfumeFormData) (perfume.Perfume, error) {
	result, err := buildPerfume(form)
	if err != nil {
		return perfume.Perfume{}, err
	}
	if err := result.Validate(); err != nil {
		return perfume.Perfume{}, err
	}
	return result, nil
}

func toUpdatedPerfume(form pages.PerfumeFormData, existing perfume.Perfume) (perfume.Perfume, error) {
	result, err := buildPerfume(form)
	if err != nil {
		return perfume.Perfume{}, err
	}
	if result.FillLevel == existing.FillLevel && existing.RemainingML != nil {
		result.SetRemaining(existing.RemainingML)
	} else {
		result.SetRemaining(nil)
	}
	if err := result.Validate(); err != nil {
		return perfume.Perfume{}, err
	}
	return result, nil
}

func buildPerfume(form pages.PerfumeFormData) (perfume.Perfume, error) {
	releaseYear, yearOK := parseNumber(form.ReleaseYear)
	sizeML, sizeOK := parseNumber(form.SizeML)
	listedSillage, listedOK := parseLevel(form.ListedSillage)
	ownSillage, ownOK := parseLevel(form.OwnSillage)
	listedLongevity, listedLongOK := parseLevel(form.ListedLongevity)
	ownLongevity, ownLongOK := parseLevel(form.OwnLongevity)
	liking, likingOK := parseLevel(form.Liking)
	if !yearOK || !sizeOK || !listedOK || !ownOK || !listedLongOK || !ownLongOK || !likingOK {
		return perfume.Perfume{}, errInvalidForm
	}

	result := perfume.Perfume{
		Name:            form.Name,
		Brand:           form.Brand,
		Concentration:   form.Concentration,
		ReleaseYear:     releaseYear,
		BottleKind:      form.BottleKind,
		SizeML:          sizeML,
		FillLevel:       form.FillLevel,
		ListedSillage:   listedSillage,
		OwnSillage:      ownSillage,
		ListedLongevity: listedLongevity,
		OwnLongevity:    ownLongevity,
		Liking:          liking,
		PersonalNote:    strings.TrimSpace(form.PersonalNote),
		ReferenceURL:    form.ReferenceURL,
		MainDirection:   form.MainDirection,
		DupeOfName:      form.DupeOfName,
		DupeOfBrand:     form.DupeOfBrand,
		Source:          form.Source,
		SourceReference: form.SourceReference,
	}

	result.Notes = append(result.Notes, splitNotes(form.NotesTop, perfume.LayerTop)...)
	result.Notes = append(result.Notes, splitNotes(form.NotesHeart, perfume.LayerHeart)...)
	result.Notes = append(result.Notes, splitNotes(form.NotesBase, perfume.LayerBase)...)
	result.Notes = append(result.Notes, splitNotes(form.NotesList, perfume.LayerUnsorted)...)

	for _, direction := range form.Directions {
		result.Tags = append(result.Tags, perfume.Tag{Kind: perfume.TagKindDirection, Value: string(direction)})
	}
	for _, season := range form.Seasons {
		result.Tags = append(result.Tags, perfume.Tag{Kind: perfume.TagKindSeason, Value: string(season)})
	}
	for _, daytime := range form.Daytimes {
		result.Tags = append(result.Tags, perfume.Tag{Kind: perfume.TagKindDaytime, Value: string(daytime)})
	}
	for _, occasion := range form.Occasions {
		result.Tags = append(result.Tags, perfume.Tag{Kind: perfume.TagKindOccasion, Value: string(occasion)})
	}
	return result, nil
}

func parseNumber(value string) (int, bool) {
	if value == "" {
		return 0, true
	}
	number, err := strconv.Atoi(value)
	return number, err == nil
}

// parseLevel reads a slider or an empty field. Zero is the first notch and means open.
func parseLevel(value string) (*int, bool) {
	isOpen := value == "" || value == "0"
	if isOpen {
		return nil, true
	}
	level, err := strconv.Atoi(value)
	if err != nil || level < 1 || level > 5 {
		return nil, false
	}
	return &level, true
}

func parseScalesForm(w http.ResponseWriter, r *http.Request) (perfume.Scales, bool) {
	if err := parseForm(w, r); err != nil {
		return perfume.Scales{}, false
	}

	listedSillage, listedSillageOK := parseSubmittedLevel(r, "listed_sillage")
	ownSillage, ownSillageOK := parseSubmittedLevel(r, "own_sillage")
	listedLongevity, listedLongevityOK := parseSubmittedLevel(r, "listed_longevity")
	ownLongevity, ownLongevityOK := parseSubmittedLevel(r, "own_longevity")

	scales := perfume.Scales{
		ListedSillage:   listedSillage,
		OwnSillage:      ownSillage,
		ListedLongevity: listedLongevity,
		OwnLongevity:    ownLongevity,
	}
	return scales, listedSillageOK && ownSillageOK && listedLongevityOK && ownLongevityOK
}

// A field that was not sent must not erase the stored level.
func parseSubmittedLevel(r *http.Request, field string) (*int, bool) {
	if !r.PostForm.Has(field) {
		return nil, false
	}
	return parseLevel(r.PostFormValue(field))
}

func splitNotes(value string, layer perfume.Layer) []perfume.Note {
	var notes []perfume.Note
	for _, part := range strings.Split(value, ",") {
		if name := strings.TrimSpace(part); name != "" {
			notes = append(notes, perfume.Note{Layer: layer, Name: name})
		}
	}
	return notes
}

func joinNotes(notes []perfume.Note, layer perfume.Layer) string {
	var names []string
	for _, note := range notes {
		if note.Layer == layer {
			names = append(names, note.Name)
		}
	}
	return strings.Join(names, ", ")
}

func levelString(level *int) string {
	if level == nil {
		return ""
	}
	return strconv.Itoa(*level)
}
