package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/EVEShipFit/sde-patched/internal/sde"
)

func testData() *sde.Data {
	return &sde.Data{
		BuildNumber: 42,
		DogmaAttributes: map[int32]*sde.DogmaAttribute{
			70:   {Key: 70, Name: "agility", DisplayName: sde.Localized{En: "Inertia Modifier"}, UnitID: 104, CategoryID: 4, Published: true},
			4:    {Key: 4, Name: "mass", DisplayName: sde.Localized{En: "Mass"}, TooltipDescription: sde.Localized{En: "How heavy"}, UnitID: 2, CategoryID: 4, HighIsGood: true, Published: true},
			9000: {Key: 9000, Name: "alignTime", DisplayName: sde.Localized{En: "Align Time"}, UnitID: 3},
			9001: {Key: 9001, Name: "orphan", UnitID: 999, CategoryID: 999},
		},
		DogmaUnits: map[int32]*sde.DogmaUnit{
			2:   {Key: 2, Name: "Mass", DisplayName: sde.Localized{En: "kg"}},
			3:   {Key: 3, Name: "Time", DisplayName: sde.Localized{En: "s"}},
			104: {Key: 104, Name: "Multiplier", DisplayName: sde.Localized{En: "x"}},
		},
		DogmaCategories: map[int32]*sde.DogmaAttributeCategory{
			4: {Key: 4, Name: "Structure"},
		},
	}
}

func TestBuild(t *testing.T) {
	doc := Build(testData())

	if doc.Build != 42 {
		t.Errorf("build = %d", doc.Build)
	}
	var ids []int32
	for _, attribute := range doc.Attributes {
		ids = append(ids, attribute.ID)
	}
	if len(ids) != 4 || ids[0] != 4 || ids[1] != 70 || ids[2] != 9000 || ids[3] != 9001 {
		t.Fatalf("ids = %v, want them sorted", ids)
	}

	mass := doc.Attributes[0]
	if mass.Unit != "kg" || mass.UnitName != "Mass" || mass.Category != "Structure" || mass.Description != "How heavy" || !mass.HighIsGood || !mass.Published {
		t.Errorf("mass = %+v", mass)
	}
	align := doc.Attributes[2]
	if align.Published {
		t.Errorf("alignTime = %+v", align)
	}
	// An unknown unit or category is left empty, not a crash.
	if orphan := doc.Attributes[3]; orphan.Unit != "" || orphan.Category != "" {
		t.Errorf("orphan = %+v", orphan)
	}
}

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "site")
	// Twice: writing over an earlier website works.
	for range 2 {
		if err := Write(dir, Build(testData())); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range []string{"index.html", "logo.png", "favicon.ico"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "attributes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Build != 42 || len(doc.Attributes) != 4 || doc.Attributes[2].Name != "alignTime" {
		t.Errorf("attributes.json = %+v", doc)
	}
}
