// Package site writes a static website that lists every dogma attribute of
// the patched SDE: what it is called, what it means and in which unit it is.
package site

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/EVEShipFit/sde-patched/internal/sde"
)

//go:embed static
var static embed.FS

// Document is what attributes.json holds.
type Document struct {
	Build      int32       `json:"build"`
	Attributes []Attribute `json:"attributes"`
}

// Attribute is one dogma attribute, with English text only.
type Attribute struct {
	ID          int32  `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Unit        string `json:"unit"`
	UnitName    string `json:"unitName"`
	Category    string `json:"category"`
	HighIsGood  bool   `json:"highIsGood"`
	Stackable   bool   `json:"stackable"`
	Published   bool   `json:"published"`
}

// Build lists the attributes of data, ordered by ID.
func Build(data *sde.Data) *Document {
	doc := &Document{Build: data.BuildNumber, Attributes: make([]Attribute, 0, len(data.DogmaAttributes))}
	for _, entry := range data.DogmaAttributes {
		attribute := Attribute{
			ID:          entry.Key,
			Name:        entry.Name,
			DisplayName: entry.DisplayName.En,
			Title:       entry.TooltipTitle.En,
			Description: entry.TooltipDescription.En,
			HighIsGood:  entry.HighIsGood,
			Stackable:   entry.Stackable,
			Published:   entry.Published,
		}
		if unit := data.DogmaUnits[entry.UnitID]; unit != nil {
			attribute.Unit = unit.DisplayName.En
			attribute.UnitName = unit.Name
		}
		if category := data.DogmaCategories[entry.CategoryID]; category != nil {
			attribute.Category = category.Name
		}
		doc.Attributes = append(doc.Attributes, attribute)
	}
	sort.Slice(doc.Attributes, func(i, j int) bool { return doc.Attributes[i].ID < doc.Attributes[j].ID })
	return doc
}

// Write puts the website in dir: the page, its images and attributes.json.
func Write(dir string, doc *Document) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	entries, err := static.ReadDir("static")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		content, err := static.ReadFile("static/" + entry.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), content, 0o644); err != nil {
			return err
		}
	}

	encoded, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "attributes.json"), encoded, 0o644)
}
