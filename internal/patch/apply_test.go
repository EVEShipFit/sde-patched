package patch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EVEShipFit/sde-patched/internal/fbs/eve"
	"github.com/EVEShipFit/sde-patched/internal/sde"
)

func testData() *sde.Data {
	return &sde.Data{
		Categories: map[int32]*sde.Category{
			6:  {Key: 6, Name: sde.Localized{En: "Ship"}},
			18: {Key: 18, Name: sde.Localized{En: "Drone"}},
		},
		Groups: map[int32]*sde.Group{
			25:  {Key: 25, Name: sde.Localized{En: "Frigate"}, CategoryID: 6},
			100: {Key: 100, Name: sde.Localized{En: "Combat Drone"}, CategoryID: 18},
		},
		Types: map[int32]*sde.Type{
			587: {
				Key: 587, Name: sde.Localized{En: "Rifter"}, GroupID: 25, CategoryID: 6, Published: true,
				DogmaAttributes: []sde.TypeDogmaAttribute{{AttributeID: 70, Value: 3.2}},
			},
			2456: {
				Key: 2456, Name: sde.Localized{En: "Hobgoblin II"}, GroupID: 100, CategoryID: 18, Published: true,
				Volume: new(5.0),
			},
			999: {
				Key: 999, Name: sde.Localized{En: "Unpublished Frigate"}, GroupID: 25, CategoryID: 6,
			},
		},
		DogmaAttributes: map[int32]*sde.DogmaAttribute{
			70:  {Key: 70, Name: "agility"},
			161: {Key: 161, Name: "volume"},
		},
		DogmaEffects: map[int32]*sde.DogmaEffect{
			16: {Key: 16, Name: "online", EffectCategoryID: 1},
		},
		DogmaUnits:      map[int32]*sde.DogmaUnit{113: {Key: 113, Name: "Hitpoints"}},
		DogmaCategories: map[int32]*sde.DogmaAttributeCategory{3: {Key: 3, Name: "Armor"}},
	}
}

func TestUnitsAndCategories(t *testing.T) {
	spec := load(t, tree{
		"units":     "units: [{name: hitpointsPerSecond, displayName: HP/s}]\n",
		"repairing": "new: {displayName: Repairing, tooltipDescription: HP back per second, category: Armor, unit: hitpointsPerSecond, highIsGood: true}\n",
		"armorHP":   "new: {displayName: Armor HP, tooltipTitle: Armor Hit Points, category: Armor, unit: Hitpoints, highIsGood: true}\n",
	})
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	data := testData()
	ctx, err := Apply(spec, data)
	if err != nil {
		t.Fatal(err)
	}

	unit := data.DogmaUnits[spec.IDs.Units["hitpointsPerSecond"]]
	if unit == nil || unit.DisplayName.En != "HP/s" {
		t.Fatalf("the unit we added reads %+v", unit)
	}

	ours := data.DogmaAttributes[ctx.AttributeID("repairing")]
	if ours.UnitID != unit.Key || ours.CategoryID != 3 {
		t.Errorf("repairing has unit %d and category %d", ours.UnitID, ours.CategoryID)
	}
	if ours.TooltipTitle.En != "Repairing" || ours.TooltipDescription.En != "HP back per second" {
		t.Errorf("repairing has tooltip %q / %q", ours.TooltipTitle.En, ours.TooltipDescription.En)
	}
	if theirs := data.DogmaAttributes[ctx.AttributeID("armorHP")]; theirs.TooltipTitle.En != "Armor Hit Points" {
		t.Errorf("a tooltip title given is replaced by %q", theirs.TooltipTitle.En)
	}
	if theirs := data.DogmaAttributes[ctx.AttributeID("armorHP")]; theirs.UnitID != 113 {
		t.Errorf("an attribute naming one of CCP's units has unit %d", theirs.UnitID)
	}
}

// tree is a patches directory: one file per attribute, plus the selectors
// and effects files when a test needs them.
type tree map[string]string

// load writes the tree to disk and reads it back, handing out IDs the way the
// editor would so that a test never has to write one down.
func load(t *testing.T, files tree) *Spec {
	t.Helper()

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, AttributesDir), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		path := filepath.Join(dir, AttributesDir, name+".yaml")
		if name == "selectors" || name == "effects" || name == "units" || name == "fighterAbilities" {
			path = filepath.Join(dir, name+".yaml")
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	spec, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	spec.IDs.Record(spec)
	return spec
}

func TestCreateAndApply(t *testing.T) {
	spec := load(t, tree{"alignTime": `
new:
  default: 1.5

effects:
  - on: category("Ship") and published()
    category: passive
    rules:
      - {mul: agility}
`})

	data := testData()
	ctx, err := Apply(spec, data)
	if err != nil {
		t.Fatal(err)
	}

	if got := data.DogmaAttributes[-1].Name; got != "alignTime" {
		t.Errorf("attribute -1 = %q, want alignTime", got)
	}
	if got := data.DogmaEffects[-1].Modifiers[0].ModifyingAttributeID; got != 70 {
		t.Errorf("modifying attribute = %d, want 70 (agility)", got)
	}
	// A rule writes the attribute whose file it is in, and nothing else.
	if got := data.DogmaEffects[-1].Modifiers[0].ModifiedAttributeID; got != -1 {
		t.Errorf("modified attribute = %d, want -1 (alignTime)", got)
	}

	// Only the published ship; not the drone, not the unpublished one.
	if got := ctx.Applied["alignTime"]; len(got) != 1 || got[0] != 587 {
		t.Errorf("applied to = %v, want [587]", got)
	}
	if got := data.Types[587].DogmaEffects; len(got) != 1 || got[0].EffectID != -1 {
		t.Errorf("effects on Rifter = %v", got)
	}
	if len(data.Types[2456].DogmaEffects) != 0 {
		t.Error("drone should not be touched")
	}
}

// An attribute can name another as its cap, including one the patches add.
func TestClamp(t *testing.T) {
	spec := load(t, tree{
		"maxTargets": `
new:
  max: maxTargetsCharacter

effects:
  - on: category("Ship")
    category: passive
    rules:
      - {from: agility}
`,
		"maxTargetsCharacter": "new: {default: 1000000}\n",
		"volume":              "change: {min: agility}\n",
	})

	data := testData()
	if _, err := Apply(spec, data); err != nil {
		t.Fatal(err)
	}

	capID, _ := spec.IDs.Attribute("maxTargetsCharacter")
	if got := data.DogmaAttributes[-1].MaxAttributeID; got != capID {
		t.Errorf("cap of maxTargets = %d, want %d", got, capID)
	}
	// One of CCP's can be capped too, against one of CCP's.
	if got := data.DogmaAttributes[161].MinAttributeID; got != 70 {
		t.Errorf("floor of volume = %d, want 70 (agility)", got)
	}
}

// A cap that names nothing is a mistake worth reporting.
func TestClampAgainstUnknown(t *testing.T) {
	spec := load(t, tree{"maxTargets": "new: {max: nosuchattribute}\n"})

	_, err := Apply(spec, testData())
	if err == nil || !strings.Contains(err.Error(), "nosuchattribute") {
		t.Errorf("error = %v, want one naming nosuchattribute", err)
	}
}

// An ID written down once is the ID that name keeps, whatever is added later.
func TestIDsNeverMove(t *testing.T) {
	files := tree{
		"first":  "new: {}\n",
		"second": "new: {}\n",
	}
	spec := load(t, files)
	first, _ := spec.IDs.Attribute("first")
	second, _ := spec.IDs.Attribute("second")
	if first != -1 || second != -2 {
		t.Fatalf("IDs = %d and %d, want -1 and -2", first, second)
	}

	if err := spec.IDs.Save(); err != nil {
		t.Fatal(err)
	}

	// A third attribute sorting before both of them must not move either.
	again := load(t, tree{"aardvark": "new: {}\n", "first": "new: {}\n", "second": "new: {}\n"})
	again.IDs.Attributes["first"] = first
	again.IDs.Attributes["second"] = second
	if got, _ := again.IDs.Attribute("first"); got != -1 {
		t.Errorf("first = %d, want -1", got)
	}
}

// An attribute of CCP's is only filled in, and says so by having no "new".
func TestWritingIntoOneOfCCPs(t *testing.T) {
	spec := load(t, tree{"agility": `
effects:
  - on: category("Ship")
    category: passive
    rules:
      - {mul: agility}
`})

	data := testData()
	if _, err := Apply(spec, data); err != nil {
		t.Fatal(err)
	}
	if got := data.DogmaEffects[-1].Modifiers[0].ModifiedAttributeID; got != 70 {
		t.Errorf("modified attribute = %d, want 70 (CCP's agility)", got)
	}
}

func TestSelectors(t *testing.T) {
	spec := load(t, tree{
		"selectors": `
selectors:
  - {name: isFrigate, match: group("Frigate")}
  - {name: isHidden, match: isFrigate and not published()}
`,
		"a": "new: {}\neffects: [{on: isHidden, category: passive, rules: [{mul: agility}]}]\n",
		"b": `new: {}
effects: [{on: name("Rifter") or name("Hobgoblin II"), category: passive, rules: [{mul: agility}]}]
`,
		"c": `new: {}
effects: [{on: attribute("agility"), category: passive, rules: [{mul: agility}]}]
`,
		"d": `new: {}
effects: [{on: attribute("volume"), category: passive, rules: [{mul: agility}]}]
`,
	})

	ctx, err := Apply(spec, testData())
	if err != nil {
		t.Fatal(err)
	}

	want := map[string][]int32{"a": {999}, "b": {587, 2456}, "c": {587}, "d": {2456}}
	for name, expected := range want {
		got := ctx.Applied[name]
		if len(got) != len(expected) {
			t.Errorf("%s applied to %v, want %v", name, got, expected)
			continue
		}
		for j := range got {
			if got[j] != expected[j] {
				t.Errorf("%s applied to %v, want %v", name, got, expected)
				break
			}
		}
	}
}

// Changing what one of CCP's attributes is, and adding rules to one of its
// effects, both belong in the attribute's own file.
func TestChange(t *testing.T) {
	spec := load(t, tree{
		"effects": "changes:\n  - {effect: online, category: online, default: true}\n",
		"agility": `
change:
  default: 2
  highIsGood: true

addTo:
  - effect: online
    rules:
      - {mul: agility}
`,
	})

	data := testData()
	data.Types[2456].DogmaEffects = []sde.TypeDogmaEffect{{EffectID: 16}}
	if _, err := Apply(spec, data); err != nil {
		t.Fatal(err)
	}

	if got := data.DogmaEffects[16].EffectCategoryID; got != 4 {
		t.Errorf("online category = %d, want 4", got)
	}
	if !data.Types[2456].DogmaEffects[0].IsDefault {
		t.Errorf("online is not a default effect of Hobgoblin II")
	}
	if got := data.DogmaAttributes[70]; got.DefaultValue != 2 || !got.HighIsGood {
		t.Errorf("agility = %+v, want default 2 and highIsGood", got)
	}
	if got := data.DogmaEffects[16].Modifiers; len(got) != 1 || got[0].ModifiedAttributeID != 70 {
		t.Errorf("rules on online = %v, want one writing agility", got)
	}
}

func TestEffectBuffs(t *testing.T) {
	buffData := func() *sde.Data {
		data := testData()
		data.DogmaEffects[6719] = &sde.DogmaEffect{Key: 6719, Name: "moduleBonusIndustrialInvulnerability", EffectCategoryID: 1}
		data.DbuffCollections = map[int32]*sde.DbuffCollection{
			8:  {Key: 8},
			9:  {Key: 9},
			27: {Key: 27},
		}
		return data
	}

	spec := load(t, tree{
		"effects": `changes:
  - effect: moduleBonusIndustrialInvulnerability
    buffs:
      - {buff: 8, domain: burst, value: -99.99}
      - {buff: 9, domain: ship, from: agility}
      - {buff: 27, domain: target, value: 0}
`,
	})
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	data := buffData()
	if _, err := Apply(spec, data); err != nil {
		t.Fatal(err)
	}

	want := []sde.EffectBuff{
		{Domain: eve.BuffDomainBurst, BuffID: 8, Value: -99.99},
		{Domain: eve.BuffDomainShip, BuffID: 9, ModifyingAttributeID: 70},
		{Domain: eve.BuffDomainTarget, BuffID: 27, Value: 0},
	}
	got := data.DogmaEffects[6719].Buffs
	if len(got) != len(want) {
		t.Fatalf("buffs = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("buff %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	applyErrors := []struct {
		name string
		yaml string
		want string
	}{
		{"unknown dbuff", "changes:\n  - effect: online\n    buffs: [{buff: 999, domain: burst, value: 1}]\n", "no dbuff collection with ID 999"},
		{"unknown domain", "changes:\n  - effect: online\n    buffs: [{buff: 8, domain: fleet, value: 1}]\n", `unknown buff domain "fleet"`},
		{"unknown from attribute", "changes:\n  - effect: online\n    buffs: [{buff: 8, domain: ship, from: nope}]\n", `no dogma attribute named "nope"`},
	}
	for _, test := range applyErrors {
		t.Run(test.name, func(t *testing.T) {
			_, err := Apply(load(t, tree{"effects": test.yaml}), buffData())
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}

	validateErrors := []struct {
		name string
		yaml string
		want string
	}{
		{"missing buff ID", "changes:\n  - effect: online\n    buffs: [{domain: burst, value: 1}]\n", "needs a buff ID"},
		{"missing domain", "changes:\n  - effect: online\n    buffs: [{buff: 8, value: 1}]\n", "buff 8 needs a domain"},
		{"neither value nor from", "changes:\n  - effect: online\n    buffs: [{buff: 8, domain: burst}]\n", "either a value or an attribute"},
		{"both value and from", "changes:\n  - effect: online\n    buffs: [{buff: 8, domain: burst, from: agility, value: 1}]\n", "either a value or an attribute"},
	}
	for _, test := range validateErrors {
		t.Run(test.name, func(t *testing.T) {
			err := load(t, tree{"effects": test.yaml}).Validate()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}

func TestFighterAbilities(t *testing.T) {
	fighterData := func() *sde.Data {
		data := testData()
		data.DogmaEffects[6441] = &sde.DogmaEffect{Key: 6441, Name: "fighterAbilityMicroWarpDrive"}
		data.FighterAbilities = map[int32]*sde.FighterAbility{4: {Key: 4, DisplayName: sde.Localized{En: "Microwarpdrive"}}}
		data.Types[23055] = &sde.Type{
			Key: 23055, Name: sde.Localized{En: "Templar I"},
			DogmaEffects:     []sde.TypeDogmaEffect{{EffectID: 6441}},
			FighterAbilities: []sde.TypeFighterAbility{{Slot: 1, AbilityID: 4}},
		}
		return data
	}

	data := fighterData()
	spec := load(t, tree{"fighterAbilities": "abilities:\n  - {ability: 4, effect: fighterAbilityMicroWarpDrive}\n"})
	if _, err := Apply(spec, data); err != nil {
		t.Fatal(err)
	}
	if got := data.FighterAbilities[4].EffectID; got != 6441 {
		t.Errorf("ability 4 is effect %d, want 6441", got)
	}

	tests := []struct {
		name  string
		files tree
		want  string
	}{
		{"unknown ability", tree{"fighterAbilities": "abilities:\n  - {ability: 99, effect: online}\n"}, "no fighter ability with ID 99"},
		{"unknown effect", tree{"fighterAbilities": "abilities:\n  - {ability: 4, effect: nope}\n"}, `no dogma effect named "nope"`},
		{"no effect", tree{"effects": "changes:\n  - {effect: online, category: online}\n"}, `fighter ability 4 of "Templar I" is none of its effects`},
		{"wrong effect", tree{"fighterAbilities": "abilities:\n  - {ability: 4, effect: online}\n"}, `fighter ability 4 of "Templar I" is none of its effects`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Apply(load(t, test.files), fighterData())
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name  string
		files tree
		want  string
	}{
		{
			name:  "unknown attribute",
			files: tree{"x": "new: {}\neffects: [{on: published(), category: passive, rules: [{mul: nope}]}]\n"},
			want:  `no dogma attribute named "nope"`,
		},
		{
			name:  "unknown category",
			files: tree{"x": `new: {}` + "\n" + `effects: [{on: category("Nope"), category: passive, rules: [{mul: agility}]}]` + "\n"},
			want:  `no category named "Nope"`,
		},
		{
			name:  "unknown effect category",
			files: tree{"x": "new: {}\neffects: [{on: published(), category: sideways, rules: [{mul: agility}]}]\n"},
			want:  `unknown effect category "sideways"`,
		},
		{
			name:  "unknown selector",
			files: tree{"x": "new: {}\neffects: [{on: whatIsThis, category: passive, rules: [{mul: agility}]}]\n"},
			want:  `no selector named "whatIsThis"`,
		},
		{
			name: "selector loop",
			files: tree{
				"selectors": "selectors: [{name: a, match: b}, {name: b, match: a}]\n",
				"x":         "new: {}\neffects: [{on: a, category: passive, rules: [{mul: agility}]}]\n",
			},
			want: "refers back to itself",
		},
		{
			name:  "no matches",
			files: tree{"x": `new: {}` + "\n" + `effects: [{on: category("Ship") and category("Drone"), category: passive, rules: [{mul: agility}]}]` + "\n"},
			want:  "matches no types",
		},
		{
			name:  "a new attribute CCP already has",
			files: tree{"agility": "new: {}\n"},
			want:  `dogma attribute "agility" already exists`,
		},
		{
			name:  "an attribute nobody has",
			files: tree{"nothingLikeThis": "effects: [{on: published(), category: passive, rules: [{mul: agility}]}]\n"},
			want:  `no dogma attribute named "nothingLikeThis"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Apply(load(t, test.files), testData())
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("error = %q, want it to mention %q", err, test.want)
			}
			if !strings.Contains(err.Error(), "patches/") {
				t.Errorf("error = %q, want it to point at the declaring line", err)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name  string
		files tree
		want  string
	}{
		{
			name:  "two verbs",
			files: tree{"effects": `actions: [{removeEffect: a, setAttribute: b, on: published()}]` + "\n"},
			want:  "exactly one of removeEffect",
		},
		{
			name:  "no verb",
			files: tree{"effects": "actions: [{on: published()}]\n"},
			want:  "exactly one of removeEffect",
		},
		{
			name:  "both new and change",
			files: tree{"x": "new: {}\nchange: {default: 1}\n"},
			want:  "it is one or the other",
		},
		{
			name:  "two effects, one name",
			files: tree{"x": "effects:\n  - {on: published(), category: passive, rules: [{mul: agility}]}\n  - {on: published(), category: passive, rules: [{div: agility}]}\n"},
			want:  "needs a name of its own",
		},
		{
			name:  "no category",
			files: tree{"x": "effects: [{on: published(), rules: [{mul: agility}]}]\n"},
			want:  "needs a category",
		},
		{
			name:  "fighter ability without an effect",
			files: tree{"fighterAbilities": "abilities: [{ability: 4}]\n"},
			want:  "needs an ability and an effect",
		},
		{
			name:  "fighter ability twice",
			files: tree{"fighterAbilities": "abilities: [{ability: 4, effect: a}, {ability: 4, effect: b}]\n"},
			want:  "fighter ability 4 already has an effect",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := load(t, test.files).Validate()
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("error = %q, want it to mention %q", err, test.want)
			}
		})
	}
}

// An unknown key is almost always a typo, so loading has to fail.
func TestUnknownKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, AttributesDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, AttributesDir, "a.yaml"), []byte("new: {wobble: 3}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "wobble") {
		t.Errorf("error = %v, want it to mention the unknown key", err)
	}
}

func TestMutatedTypesInheritBaseAttributes(t *testing.T) {
	mass := 5000.0
	data := testData()
	data.DogmaAttributes[4] = &sde.DogmaAttribute{Key: 4, Name: "mass"}
	data.DogmaAttributes[6] = &sde.DogmaAttribute{Key: 6, Name: "capacitorNeed"}
	data.DogmaAttributes[73] = &sde.DogmaAttribute{Key: 73, Name: "duration"}
	data.Types[2456].Mass = &mass
	data.Types[2456].DogmaAttributes = []sde.TypeDogmaAttribute{{AttributeID: 73, Value: 4000}}
	data.Types[2456].DogmaEffects = []sde.TypeDogmaEffect{{EffectID: 16}}
	data.Types[60478] = &sde.Type{
		Key: 60478, Name: sde.Localized{En: "Light Mutated Drone"}, GroupID: 100, CategoryID: 18, Published: true,
	}
	data.Mutaplasmids = map[int32]*sde.Mutaplasmid{
		60461: {
			Key:        60461,
			Attributes: []sde.MutaplasmidAttribute{{AttributeID: 6, Min: 0.9, Max: 1.1}},
			Mappings:   []sde.MutaplasmidMapping{{ApplicableTypes: []int32{2456}, ResultingType: 60478}},
		},
	}

	spec := load(t, tree{
		"cycleTime": `
new:
  displayName: Cycle Time
  category: Armor
  highIsGood: false
effects:
  - on: attribute("duration")
    category: passive
    rules:
      - {add: duration}
`,
		"capCost": `
new:
  displayName: Cap Cost
  category: Armor
  highIsGood: false
effects:
  - on: attribute("capacitorNeed")
    category: passive
    rules:
      - {add: capacitorNeed}
`,
		"fromEffect": `
new:
  displayName: From Effect
  category: Armor
  highIsGood: false
effects:
  - on: effect("online")
    category: passive
    rules:
      - {add: agility}
`,
		"fromMass": `
new:
  displayName: From Mass
  category: Armor
  highIsGood: false
effects:
  - on: attribute("mass")
    category: passive
    rules:
      - {add: mass}
`,
	})

	ctx, err := Apply(spec, data)
	if err != nil {
		t.Fatal(err)
	}

	// Inherited base dogma attribute and rolled mutaplasmid attribute match.
	if got := ctx.Applied["cycleTime"]; len(got) != 2 || got[0] != 2456 || got[1] != 60478 {
		t.Errorf("cycleTime applied to %v, want [2456 60478]", got)
	}
	if got := ctx.Applied["capCost"]; len(got) != 1 || got[0] != 60478 {
		t.Errorf("capCost applied to %v, want [60478]", got)
	}

	// Base effects and type-level properties (mass) are NOT inherited.
	if got := ctx.Applied["fromEffect"]; len(got) != 1 || got[0] != 2456 {
		t.Errorf("fromEffect applied to %v, want [2456]", got)
	}
	if got := ctx.Applied["fromMass"]; len(got) != 1 || got[0] != 2456 {
		t.Errorf("fromMass applied to %v, want [2456]", got)
	}

	// Match() uses the same inherited-attribute lookup.
	matched, err := ctx.Match(`attribute("duration")`)
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) != 2 || matched[0] != 2456 || matched[1] != 60478 {
		t.Errorf("Match(duration) = %v, want [2456 60478]", matched)
	}
}

func TestEffectCategorySelectorAndSetAttribute(t *testing.T) {
	data := testData()
	data.Categories[7] = &sde.Category{Key: 7, Name: sde.Localized{En: "Module"}}
	data.Groups[53] = &sde.Group{Key: 53, Name: sde.Localized{En: "Energy Weapon"}, CategoryID: 7}
	data.DogmaAttributes[6] = &sde.DogmaAttribute{Key: 6, Name: "capacitorNeed"}
	data.DogmaAttributes[1349] = &sde.DogmaAttribute{Key: 1349, Name: "activationBlocked"}
	data.DogmaEffects[10] = &sde.DogmaEffect{Key: 10, Name: "targetAttack", EffectCategoryID: 2}
	data.Types[1001] = &sde.Type{
		Key: 1001, Name: sde.Localized{En: "Pulse Laser"}, GroupID: 53, CategoryID: 7, Published: true,
		DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 10}},
	}
	data.Types[1002] = &sde.Type{
		Key: 1002, Name: sde.Localized{En: "Passive Module"}, GroupID: 53, CategoryID: 7, Published: true,
		DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}},
	}
	data.Types[1003] = &sde.Type{
		Key: 1003, Name: sde.Localized{En: "Cap Module"}, GroupID: 53, CategoryID: 7, Published: true,
		DogmaAttributes: []sde.TypeDogmaAttribute{{AttributeID: 6, Value: 10}},
		DogmaEffects:    []sde.TypeDogmaEffect{{EffectID: 16}},
	}

	spec := load(t, tree{
		"effects": `changes:
  - {effect: online, category: online}

actions:
  - setAttribute: activationBlocked
    value: 0
    on: category("Module") and (effectCategory("active", "overload", "target", "area") or attribute("capacitorNeed"))
`,
	})
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	ctx, err := Apply(spec, data)
	if err != nil {
		t.Fatal(err)
	}

	// "online" was moved to category "online" before actions ran, so Passive
	// Module must not match, while Pulse Laser (target) and Cap Module
	// (capacitorNeed) both receive activationBlocked = 0.
	if got := ctx.Matched[0]; len(got) != 2 || got[0] != 1001 || got[1] != 1003 {
		t.Fatalf("matched = %v, want [1001 1003]", got)
	}
	hasAttr := func(id int32) bool {
		for _, attr := range data.Types[id].DogmaAttributes {
			if attr.AttributeID == 1349 && attr.Value == 0 {
				return true
			}
		}
		return false
	}
	if !hasAttr(1001) || hasAttr(1002) || !hasAttr(1003) {
		t.Errorf("activationBlocked on 1001=%t, 1002=%t, 1003=%t; want true, false, true",
			hasAttr(1001), hasAttr(1002), hasAttr(1003))
	}

	// Unknown effect category name is rejected during link.
	bad := load(t, tree{
		"effects": `actions:
  - setAttribute: activationBlocked
    value: 0
    on: effectCategory("sideways")
`,
	})
	if _, err := Apply(bad, data); err == nil || !strings.Contains(err.Error(), `unknown effect category "sideways"`) {
		t.Errorf("error = %v, want unknown effect category", err)
	}
}

func TestDefaultDischargeAttributeSelector(t *testing.T) {
	data := testData()
	data.DogmaAttributes[6] = &sde.DogmaAttribute{Key: 6, Name: "capacitorNeed"}
	data.DogmaAttributes[7] = &sde.DogmaAttribute{Key: 7, Name: "otherDischarge"}
	data.DogmaEffects[10] = &sde.DogmaEffect{Key: 10, Name: "dischargesCap", DischargeAttributeID: 6}
	data.DogmaEffects[11] = &sde.DogmaEffect{Key: 11, Name: "noDischarge"}
	data.DogmaEffects[12] = &sde.DogmaEffect{Key: 12, Name: "dischargesOther", DischargeAttributeID: 7}
	data.Types[1001] = &sde.Type{
		Key: 1001, Name: sde.Localized{En: "Default Cap"}, GroupID: 25, CategoryID: 6, Published: true,
		DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 10, IsDefault: true}},
	}
	data.Types[1002] = &sde.Type{
		Key: 1002, Name: sde.Localized{En: "Non-Default Cap"}, GroupID: 25, CategoryID: 6, Published: true,
		DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 10, IsDefault: false}},
	}
	data.Types[1003] = &sde.Type{
		Key: 1003, Name: sde.Localized{En: "Default Without Discharge"}, GroupID: 25, CategoryID: 6, Published: true,
		DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 11, IsDefault: true}},
	}
	data.Types[1004] = &sde.Type{
		Key: 1004, Name: sde.Localized{En: "Default Other Discharge"}, GroupID: 25, CategoryID: 6, Published: true,
		DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 12, IsDefault: true}},
	}

	spec := load(t, tree{
		"capLoad": `
new:
  displayName: Cap Load
  category: Armor
  highIsGood: false
effects:
  - on: defaultDischargeAttribute("capacitorNeed")
    category: passive
    rules:
      - {add: capacitorNeed}
`,
	})
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	ctx, err := Apply(spec, data)
	if err != nil {
		t.Fatal(err)
	}

	if got := ctx.Applied["capLoad"]; len(got) != 1 || got[0] != 1001 {
		t.Errorf("capLoad applied to %v, want [1001]", got)
	}

	matched, err := ctx.Match(`defaultDischargeAttribute("capacitorNeed", "otherDischarge")`)
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) != 2 || matched[0] != 1001 || matched[1] != 1004 {
		t.Errorf("Match multi-arg = %v, want [1001 1004]", matched)
	}

	if _, err := ctx.Match(`defaultDischargeAttribute("noSuchAttribute")`); err == nil || !strings.Contains(err.Error(), `no dogma attribute named "noSuchAttribute"`) {
		t.Errorf("unknown attribute error = %v, want unknown dogma attribute error", err)
	}
}

func TestLocationGroupModifierGroups(t *testing.T) {
	makeData := func() *sde.Data {
		data := testData()
		data.Groups[200] = &sde.Group{Key: 200, Name: sde.Localized{En: "Alpha"}, CategoryID: 6}
		data.Groups[201] = &sde.Group{Key: 201, Name: sde.Localized{En: "Beta"}, CategoryID: 6}
		data.Groups[202] = &sde.Group{Key: 202, Name: sde.Localized{En: "Gamma"}, CategoryID: 6}
		data.DogmaEffects[20] = &sde.DogmaEffect{Key: 20, Name: "tagged"}
		data.Types[2001] = &sde.Type{Key: 2001, Name: sde.Localized{En: "Alpha 1"}, GroupID: 200, CategoryID: 6, Published: true, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 20}}}
		data.Types[2002] = &sde.Type{Key: 2002, Name: sde.Localized{En: "Alpha 2"}, GroupID: 200, CategoryID: 6, Published: true, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 20}}}
		// Unpublished non-matching types in a matched group are allowed.
		data.Types[2003] = &sde.Type{Key: 2003, Name: sde.Localized{En: "Alpha Unpublished"}, GroupID: 200, CategoryID: 6, Published: false}
		data.Types[2011] = &sde.Type{Key: 2011, Name: sde.Localized{En: "Beta 1"}, GroupID: 201, CategoryID: 6, Published: true, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 20}}}
		data.Types[2021] = &sde.Type{Key: 2021, Name: sde.Localized{En: "Gamma 1"}, GroupID: 202, CategoryID: 6, Published: true}
		return data
	}

	spec := load(t, tree{
		"selectors": "selectors:\n  - {name: isTagged, match: effect(\"tagged\")}\n",
		"agility": `
effects:
  - on: name("Rifter")
    category: passive
    rules:
      - {mul: agility, domain: shipID, func: locationGroupModifier, groups: isTagged}
`,
	})
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	data := makeData()
	ctx, err := Apply(spec, data)
	if err != nil {
		t.Fatal(err)
	}

	mods := data.DogmaEffects[ctx.EffectID("agility")].Modifiers
	want := []sde.Modifier{
		{Domain: eve.ModifierDomainShipID, Func: eve.ModifierFuncLocationGroupModifier, Operation: eve.ModifierOperationPostMul, ModifiedAttributeID: 70, ModifyingAttributeID: 70, GroupID: 200},
		{Domain: eve.ModifierDomainShipID, Func: eve.ModifierFuncLocationGroupModifier, Operation: eve.ModifierOperationPostMul, ModifiedAttributeID: 70, ModifyingAttributeID: 70, GroupID: 201},
	}
	if len(mods) != len(want) {
		t.Fatalf("modifiers = %+v, want %+v", mods, want)
	}
	for i := range want {
		if mods[i] != want[i] {
			t.Errorf("modifier %d = %+v, want %+v", i, mods[i], want[i])
		}
	}

	// Partial match of a group's published types must fail.
	partial := makeData()
	partial.Types[2004] = &sde.Type{Key: 2004, Name: sde.Localized{En: "Alpha Untagged"}, GroupID: 200, CategoryID: 6, Published: true}
	if _, err := Apply(spec, partial); err == nil || !strings.Contains(err.Error(), "only partially") {
		t.Errorf("partial group match error = %v, want partial group error", err)
	}

	applyErrors := []struct {
		name  string
		files tree
		want  string
	}{
		{
			name:  "unknown selector",
			files: tree{"agility": "effects: [{on: name(\"Rifter\"), category: passive, rules: [{mul: agility, func: locationGroupModifier, groups: nope}]}]\n"},
			want:  `no selector named "nope"`,
		},
		{
			name: "selector matches no types",
			files: tree{
				"selectors": "selectors: [{name: empty, match: category(\"Ship\") and category(\"Drone\")}]\n",
				"agility":   "effects: [{on: name(\"Rifter\"), category: passive, rules: [{mul: agility, func: locationGroupModifier, groups: empty}]}]\n",
			},
			want: `selector "empty" matches no types`,
		},
	}
	for _, test := range applyErrors {
		t.Run(test.name, func(t *testing.T) {
			_, err := Apply(load(t, test.files), makeData())
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}

	validateErrors := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "group and groups",
			yaml: "effects: [{on: published(), category: passive, rules: [{mul: agility, func: locationGroupModifier, group: Alpha, groups: isTagged}]}]\n",
			want: "cannot set both group and groups",
		},
		{
			name: "groups and skill",
			yaml: "effects: [{on: published(), category: passive, rules: [{mul: agility, func: locationGroupModifier, groups: isTagged, skill: Rifter}]}]\n",
			want: "cannot set both groups and skill",
		},
		{
			name: "groups without locationGroupModifier",
			yaml: "effects: [{on: published(), category: passive, rules: [{mul: agility, groups: isTagged}]}]\n",
			want: "groups is only valid with locationGroupModifier",
		},
	}
	for _, test := range validateErrors {
		t.Run(test.name, func(t *testing.T) {
			err := load(t, tree{"agility": test.yaml}).Validate()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}
