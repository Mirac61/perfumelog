package assets

import (
	"encoding/json"
	"fmt"
)

// NoteCredit names the origin of one note photo in notes/.
type NoteCredit struct {
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Author     string `json:"author"`
	License    string `json:"license"`
	LicenseURL string `json:"licenseURL"`
	SourceURL  string `json:"sourceURL"`
	Changes    string `json:"changes"`
}

func NoteCredits() ([]NoteCredit, error) {
	data, err := Files.ReadFile("notes/credits.json")
	if err != nil {
		return nil, fmt.Errorf("read note credits: %w", err)
	}
	var credits []NoteCredit
	if err := json.Unmarshal(data, &credits); err != nil {
		return nil, fmt.Errorf("parse note credits: %w", err)
	}
	return credits, nil
}
