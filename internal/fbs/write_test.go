package fbs

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/EVEShipFit/sde-patched/internal/fbs/eve"
	"github.com/EVEShipFit/sde-patched/internal/patch"
	"github.com/EVEShipFit/sde-patched/internal/sde"
)

func ptr[T any](value T) *T { return &value }

func testData() *sde.Data {
	return &sde.Data{
		BuildNumber:  42,
		MajorVersion: 11,
		ReleaseDate:  time.Date(2026, 9, 24, 11, 12, 47, 0, time.UTC),
		Categories: map[int32]*sde.Category{
			18: {Key: 18, Name: sde.Localized{En: "Drone"}, Published: true},
		},
		Groups: map[int32]*sde.Group{
			100: {Key: 100, Name: sde.Localized{En: "Combat Drone"}, CategoryID: 18, Published: true},
		},
		MarketGroups: map[int32]*sde.MarketGroup{
			157: {Key: 157, Name: sde.Localized{En: "Drones"}},
			837: {Key: 837, Name: sde.Localized{En: "Light Scout Drones"}, ParentGroupID: 157},
		},
		MetaGroups: map[int32]*sde.MetaGroup{
			1: {Key: 1, Name: sde.Localized{En: "Tech I"}},
			2: {Key: 2, Name: sde.Localized{En: "Tech II"}},
		},
		Types: map[int32]*sde.Type{
			2456: {
				Key:                   2456,
				Name:                  sde.Localized{En: "Hobgoblin II", De: "Hobgoblin II", Ja: "ホブゴブリンII"},
				GroupID:               100,
				CategoryID:            18,
				MarketGroupID:         837,
				VariationParentTypeID: 2454,
				Published:             true,
				Mass:                  ptr(4000.0),
				DogmaAttributes: []sde.TypeDogmaAttribute{
					{AttributeID: 9, Value: 168},
				},
				DogmaEffects: []sde.TypeDogmaEffect{
					{EffectID: -5, IsDefault: false},
				},
				FighterAbilities: []sde.TypeFighterAbility{
					{Slot: 0, AbilityID: 22},
					{Slot: 2, AbilityID: 33, ChargeCount: 18, RearmTimeSeconds: 4},
				},
			},
			1: {Key: 1, Name: sde.Localized{En: "Nothing"}},
		},
		DogmaAttributes: map[int32]*sde.DogmaAttribute{
			9: {
				Key:                9,
				Name:               "hp",
				HighIsGood:         true,
				Stackable:          true,
				UnitID:             113,
				CategoryID:         4,
				IconID:             67,
				TooltipTitle:       sde.Localized{En: "Structure Hitpoints", De: "Strukturhitpoints"},
				TooltipDescription: sde.Localized{En: "Structure hitpoints do not regenerate naturally"},
			},
			37:  {Key: 37, Name: "maxVelocity", TooltipTitle: sde.Localized{En: "Maximum Velocity"}},
			161: {Key: 161, Name: "volume"},
		},
		DogmaUnits: map[int32]*sde.DogmaUnit{
			113: {Key: 113, Name: "Hitpoints", DisplayName: sde.Localized{En: "HP"}},
			122: {Key: 122, Name: "Fitting slots"},
		},
		DogmaCategories: map[int32]*sde.DogmaAttributeCategory{
			4: {Key: 4, Name: "Structure"},
		},
		DogmaEffects: map[int32]*sde.DogmaEffect{
			-5: {
				Key:              -5,
				Name:             "droneLoad",
				EffectCategoryID: int32(eve.EffectCategoryPassive),
				IsWarpSafe:       true,
				IconID:           1042,
				Modifiers: []sde.Modifier{{
					Domain:               eve.ModifierDomainShipID,
					Func:                 eve.ModifierFuncItemModifier,
					Operation:            eve.ModifierOperationModAdd,
					ModifiedAttributeID:  -9,
					ModifyingAttributeID: 161,
				}},
				Buffs: []sde.EffectBuff{
					{Domain: eve.BuffDomainBurst, BuffID: 12, Value: -99.99},
					{Domain: eve.BuffDomainShip, BuffID: 12, ModifyingAttributeID: 9},
				},
			},
			16: {
				Key:              16,
				Name:             "online",
				EffectCategoryID: int32(eve.EffectCategoryOnline),
			},
		},
		DbuffCollections: map[int32]*sde.DbuffCollection{
			12: {
				Key:           12,
				DisplayName:   sde.Localized{En: "Shield HP Bonus"},
				AggregateMode: eve.DbuffAggregateModeMaximum,
				Operation:     eve.ModifierOperationPostPercent,
				Display:       eve.DbuffDisplayInverted,
				Modifiers: []sde.DbuffModifier{
					{Func: eve.ModifierFuncItemModifier, ModifiedAttributeID: 263},
					{Func: eve.ModifierFuncLocationGroupModifier, ModifiedAttributeID: 54, GroupID: 208},
				},
			},
		},
		FighterAbilities: map[int32]*sde.FighterAbility{
			26: {Key: 26, DisplayName: sde.Localized{En: "Autocannon", De: "Maschinenkanone"}, EffectID: 6465},
		},
		Mutaplasmids: map[int32]*sde.Mutaplasmid{
			60461: {
				Key:        60461,
				Attributes: []sde.MutaplasmidAttribute{{AttributeID: 9, Min: 0.7, Max: 1.15}},
				Mappings:   []sde.MutaplasmidMapping{{ApplicableTypes: []int32{2456, 2454}, ResultingType: 60478}},
			},
		},
		TypeBonuses: map[int32]*sde.TypeBonuses{
			2456: {
				Key: 2456,
				Skills: []sde.TypeBonusSkill{{SkillTypeID: 3436, Bonuses: []sde.TypeBonus{
					{Bonus: ptr(7.5), UnitID: 105, Importance: 1, Text: sde.Localized{En: "bonus to <a href=showinfo:3436>Drone</a> damage"}},
				}}},
				MiscBonuses: []sde.TypeBonus{
					{Bonus: ptr(66.6), UnitID: 105, Importance: 2, Text: sde.Localized{En: "bonus while <i>Defense Mode</i> is enabled"}},
					{Importance: 1, Text: sde.Localized{En: "<b><u>Defense Mode</b></u>"}},
				},
			},
			99999: {Key: 99999, RoleBonuses: []sde.TypeBonus{{Importance: 1, Text: sde.Localized{En: "Not a type"}}}},
		},
	}
}

// lookupName searches the file the way a consumer would: lowercase, then a
// binary search.
func lookupName(root *eve.Names, name string) int32 {
	wanted := strings.ToLower(name)

	index := sort.Search(root.NamesLength(), func(i int) bool { return string(root.Names(i)) >= wanted })
	if index >= root.NamesLength() || string(root.Names(index)) != wanted {
		return 0
	}
	return root.TypeIds(index)
}

func TestWriteRoundTrip(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "sde.dat")
	if err := Write(testData(), filename); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !eve.SdeBufferHasIdentifier(raw) {
		t.Fatal("file identifier missing")
	}

	root := eve.GetRootAsSde(raw, 0)
	if root.BuildNumber() != 42 {
		t.Errorf("build number = %d, want 42", root.BuildNumber())
	}
	if root.MajorVersion() != 11 {
		t.Errorf("major version = %d, want 11", root.MajorVersion())
	}
	if got := string(root.ReleaseDate()); got != "2026-09-24T11:12:47Z" {
		t.Errorf("release date = %q, want 2026-09-24T11:12:47Z", got)
	}

	var entry eve.Type
	if !root.TypesByKey(&entry, 2456) {
		t.Fatal("type 2456 not found")
	}
	if got := string(entry.Name()); got != "Hobgoblin II" {
		t.Errorf("name = %q", got)
	}
	if got := entry.Mass(); got == nil || *got != 4000 {
		t.Errorf("mass = %v, want 4000", got)
	}
	if entry.Volume() != nil {
		t.Error("volume should be absent, not zero")
	}
	if got := entry.CategoryId(); got != 18 {
		t.Errorf("categoryID = %d, want 18", got)
	}
	if got := entry.VariationParentTypeId(); got != 2454 {
		t.Errorf("variation parent = %d, want 2454", got)
	}

	if entry.DogmaAttributesLength() != 1 || entry.DogmaEffectsLength() != 1 {
		t.Fatalf("dogma: %d attributes, %d effects", entry.DogmaAttributesLength(), entry.DogmaEffectsLength())
	}

	var ability eve.TypeFighterAbility
	if entry.FighterAbilitiesLength() != 2 || !entry.FighterAbilities(&ability, 1) {
		t.Fatalf("fighter abilities: %d", entry.FighterAbilitiesLength())
	}
	if ability.Slot() != 2 || ability.AbilityId() != 33 || ability.ChargeCount() != 18 || ability.RearmTimeSeconds() != 4 {
		t.Errorf("fighter ability = slot %d, ability %d, %d charges, %v rearm", ability.Slot(), ability.AbilityId(), ability.ChargeCount(), ability.RearmTimeSeconds())
	}

	var marketGroup eve.MarketGroup
	if !root.MarketGroupsByKey(&marketGroup, 837) {
		t.Fatal("market group 837 not found")
	}
	if got := string(marketGroup.Name()); got != "Light Scout Drones" {
		t.Errorf("market group name = %q", got)
	}
	if marketGroup.ParentGroupId() != 157 {
		t.Errorf("market group parent = %d, want 157", marketGroup.ParentGroupId())
	}

	if marketGroup.TypeIdsLength() != 1 || marketGroup.TypeIds(0) != 2456 {
		t.Errorf("market group types = %d", marketGroup.TypeIdsLength())
	}
	if !root.MarketGroupsByKey(&marketGroup, 157) || marketGroup.TypeIdsLength() != 0 {
		t.Error("market group 157 should hold no types")
	}

	var group eve.Group
	if !root.GroupsByKey(&group, 100) {
		t.Fatal("group 100 not found")
	}
	if group.TypeIdsLength() != 1 || group.TypeIds(0) != 2456 {
		t.Errorf("group types = %d", group.TypeIdsLength())
	}

	var metaGroup eve.MetaGroup
	if !root.MetaGroupsByKey(&metaGroup, 2) {
		t.Fatal("meta group 2 not found")
	}
	if got := string(metaGroup.Name()); got != "Tech II" {
		t.Errorf("meta group name = %q", got)
	}

	var fighterAbility eve.FighterAbility
	if !root.FighterAbilitiesByKey(&fighterAbility, 26) {
		t.Fatal("fighter ability 26 not found")
	}
	if got := string(fighterAbility.Name()); got != "Autocannon" {
		t.Errorf("fighter ability name = %q", got)
	}
	if got := fighterAbility.EffectId(); got != 6465 {
		t.Errorf("fighter ability effect = %d", got)
	}

	var attribute eve.DogmaAttribute
	if !root.DogmaAttributesByKey(&attribute, 9) {
		t.Fatal("attribute 9 not found")
	}
	if attribute.UnitId() != 113 || attribute.CategoryId() != 4 {
		t.Errorf("attribute unit = %d, category = %d", attribute.UnitId(), attribute.CategoryId())
	}
	if got := attribute.IconId(); got != 67 {
		t.Errorf("attribute icon = %d", got)
	}

	var unit eve.DogmaUnit
	if !root.DogmaUnitsByKey(&unit, 113) {
		t.Fatal("unit 113 not found")
	}
	if got := string(unit.Name()); got != "Hitpoints" {
		t.Errorf("unit name = %q", got)
	}
	if got := string(unit.DisplayName()); got != "HP" {
		t.Errorf("unit display name = %q", got)
	}

	if !root.DogmaUnitsByKey(&unit, 122) {
		t.Fatal("unit 122 not found")
	}
	if got := string(unit.DisplayName()); got != "" {
		t.Errorf("unit without a display name = %q", got)
	}

	var attributeCategory eve.DogmaAttributeCategory
	if !root.DogmaAttributeCategoriesByKey(&attributeCategory, 4) {
		t.Fatal("attribute category 4 not found")
	}
	if got := string(attributeCategory.Name()); got != "Structure" {
		t.Errorf("attribute category name = %q", got)
	}

	var effect eve.DogmaEffect
	if !root.DogmaEffectsByKey(&effect, -5) {
		t.Fatal("effect -5 not found")
	}
	if got := string(effect.Name()); got != "droneLoad" {
		t.Errorf("effect name = %q", got)
	}
	if got := effect.EffectCategory(); got != eve.EffectCategoryPassive {
		t.Errorf("effect category = %v", got)
	}
	if got := effect.IconId(); got != 1042 {
		t.Errorf("effect icon = %d", got)
	}

	var modifier eve.Modifier
	if !effect.Modifiers(&modifier, 0) {
		t.Fatal("modifier missing")
	}
	if modifier.Domain() != eve.ModifierDomainShipID || modifier.Operation() != eve.ModifierOperationModAdd {
		t.Errorf("modifier = %v / %v", modifier.Domain(), modifier.Operation())
	}
	if modifier.ModifyingAttributeId() != 161 {
		t.Errorf("modifyingAttributeID = %d", modifier.ModifyingAttributeId())
	}

	var effectBuff eve.EffectBuff
	if effect.BuffsLength() != 2 || !effect.Buffs(&effectBuff, 0) {
		t.Fatalf("effect buffs: %d", effect.BuffsLength())
	}
	if effectBuff.Domain() != eve.BuffDomainBurst || effectBuff.BuffId() != 12 || effectBuff.ModifyingAttributeId() != 0 || effectBuff.Value() != float32(-99.99) {
		t.Errorf("effect buff 0 = %v, buff %d, attr %d, value %v", effectBuff.Domain(), effectBuff.BuffId(), effectBuff.ModifyingAttributeId(), effectBuff.Value())
	}
	if !effect.Buffs(&effectBuff, 1) || effectBuff.Domain() != eve.BuffDomainShip || effectBuff.BuffId() != 12 || effectBuff.ModifyingAttributeId() != 9 || effectBuff.Value() != 0 {
		t.Errorf("effect buff 1 = %v, buff %d, attr %d, value %v", effectBuff.Domain(), effectBuff.BuffId(), effectBuff.ModifyingAttributeId(), effectBuff.Value())
	}
	if !root.DogmaEffectsByKey(&effect, 16) || effect.BuffsLength() != 0 {
		t.Errorf("effect without buffs has %d", effect.BuffsLength())
	}

	var buff eve.DbuffCollection
	if !root.DbuffCollectionsByKey(&buff, 12) {
		t.Fatal("buff 12 not found")
	}
	if got := string(buff.DisplayName()); got != "Shield HP Bonus" {
		t.Errorf("buff display name = %q", got)
	}
	if buff.AggregateMode() != eve.DbuffAggregateModeMaximum || buff.Operation() != eve.ModifierOperationPostPercent {
		t.Errorf("buff = %v / %v", buff.AggregateMode(), buff.Operation())
	}
	if buff.Display() != eve.DbuffDisplayInverted {
		t.Errorf("buff display = %v", buff.Display())
	}

	var buffModifier eve.DbuffModifier
	if buff.ModifiersLength() != 2 || !buff.Modifiers(&buffModifier, 1) {
		t.Fatalf("buff modifiers: %d", buff.ModifiersLength())
	}
	if buffModifier.Func() != eve.ModifierFuncLocationGroupModifier || buffModifier.ModifiedAttributeId() != 54 || buffModifier.GroupId() != 208 {
		t.Errorf("buff modifier = %v, attribute %d, group %d", buffModifier.Func(), buffModifier.ModifiedAttributeId(), buffModifier.GroupId())
	}

	var mutaplasmid eve.Mutaplasmid
	if !root.MutaplasmidsByKey(&mutaplasmid, 60461) {
		t.Fatal("mutaplasmid 60461 not found")
	}

	var roll eve.MutaplasmidAttribute
	if mutaplasmid.AttributesLength() != 1 || !mutaplasmid.Attributes(&roll, 0) {
		t.Fatalf("mutaplasmid attributes: %d", mutaplasmid.AttributesLength())
	}
	if roll.AttributeId() != 9 || roll.Min() != 0.7 || roll.Max() != 1.15 {
		t.Errorf("mutaplasmid attribute = %d, %v to %v", roll.AttributeId(), roll.Min(), roll.Max())
	}

	var mapping eve.MutaplasmidMapping
	if mutaplasmid.MappingsLength() != 1 || !mutaplasmid.Mappings(&mapping, 0) {
		t.Fatalf("mutaplasmid mappings: %d", mutaplasmid.MappingsLength())
	}
	if mapping.ResultingTypeId() != 60478 {
		t.Errorf("resulting type = %d, want 60478", mapping.ResultingTypeId())
	}
	if mapping.ApplicableTypeIdsLength() != 2 || mapping.ApplicableTypeIds(0) != 2454 || mapping.ApplicableTypeIds(1) != 2456 {
		t.Errorf("applicable types are not the sorted input")
	}

	if err := VerifyPrecision(testData(), raw); err != nil {
		t.Errorf("VerifyPrecision failed on testData: %v", err)
	}
}

func TestWriteNamesRoundTrip(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "names.dat")
	if err := WriteNames(testData(), filename); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !eve.NamesBufferHasIdentifier(raw) {
		t.Fatal("file identifier missing")
	}

	root := eve.GetRootAsNames(raw, 0)
	if root.BuildNumber() != 42 {
		t.Errorf("build number = %d, want 42", root.BuildNumber())
	}
	if got := string(root.ReleaseDate()); got != "2026-09-24T11:12:47Z" {
		t.Errorf("release date = %q, want 2026-09-24T11:12:47Z", got)
	}

	// The Japanese name has to lead back to the type, same as the English one.
	if got := lookupName(root, "ホブゴブリンII"); got != 2456 {
		t.Errorf("lookup of japanese name = %d, want 2456", got)
	}
	if got := lookupName(root, "Hobgoblin II"); got != 2456 {
		t.Errorf("lookup of english name = %d, want 2456", got)
	}
	if got := lookupName(root, "hObGoBlIn ii"); got != 2456 {
		t.Errorf("lookup ignoring case = %d, want 2456", got)
	}
	if got := lookupName(root, "Nothing at all"); got != 0 {
		t.Errorf("lookup of unknown name = %d, want 0", got)
	}

	// German repeats the English name; it must not show up twice.
	if got := root.NamesLength(); got != 3 {
		t.Errorf("names length = %d, want 3", got)
	}
	for i := 1; i < root.NamesLength(); i++ {
		if string(root.Names(i-1)) > string(root.Names(i)) {
			t.Fatalf("names are not sorted at %d", i)
		}
	}
}

func TestWriteTextsRoundTrip(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "texts.dat")
	if err := WriteTexts(testData(), filename); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !eve.TextsBufferHasIdentifier(raw) {
		t.Fatal("file identifier missing")
	}

	root := eve.GetRootAsTexts(raw, 0)
	if root.BuildNumber() != 42 {
		t.Errorf("build number = %d, want 42", root.BuildNumber())
	}
	if got := string(root.ReleaseDate()); got != "2026-09-24T11:12:47Z" {
		t.Errorf("release date = %q, want 2026-09-24T11:12:47Z", got)
	}

	if got := root.DogmaAttributesLength(); got != 2 {
		t.Errorf("attributes length = %d, want 2", got)
	}

	var attribute eve.DogmaAttributeText
	if !root.DogmaAttributesByKey(&attribute, 9) {
		t.Fatal("attribute 9 not found")
	}
	if got := string(attribute.TooltipTitle()); got != "Structure Hitpoints" {
		t.Errorf("tooltip title = %q", got)
	}
	if got := string(attribute.TooltipDescription()); got != "Structure hitpoints do not regenerate naturally" {
		t.Errorf("tooltip description = %q", got)
	}

	if !root.DogmaAttributesByKey(&attribute, 37) {
		t.Fatal("attribute 37 not found")
	}
	if attribute.TooltipDescription() != nil {
		t.Errorf("tooltip description should be absent, not %q", attribute.TooltipDescription())
	}
}

func TestWriteTextsTypeBonuses(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "texts.dat")
	if err := WriteTexts(testData(), filename); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	root := eve.GetRootAsTexts(raw, 0)

	if got := root.TypeBonusesLength(); got != 1 {
		t.Errorf("type bonuses length = %d, want 1", got)
	}

	var bonuses eve.TypeBonuses
	if !root.TypeBonusesByKey(&bonuses, 2456) {
		t.Fatal("type 2456 not found")
	}
	if bonuses.RoleBonusesLength() != 0 {
		t.Errorf("role bonuses length = %d, want 0", bonuses.RoleBonusesLength())
	}

	var skill eve.TypeBonusSkill
	if bonuses.SkillsLength() != 1 || !bonuses.Skills(&skill, 0) {
		t.Fatalf("skills length = %d, want 1", bonuses.SkillsLength())
	}
	var bonus eve.TypeBonus
	skill.Bonuses(&bonus, 0)
	if skill.SkillTypeId() != 3436 || *bonus.Bonus() != 7.5 || bonus.UnitId() != 105 {
		t.Errorf("skill bonus = %d, %v, %d", skill.SkillTypeId(), *bonus.Bonus(), bonus.UnitId())
	}

	if bonuses.MiscBonusesLength() != 2 {
		t.Fatalf("misc bonuses length = %d, want 2", bonuses.MiscBonusesLength())
	}
	bonuses.MiscBonuses(&bonus, 0)
	if got := string(bonus.Text()); got != "<b><u>Defense Mode</b></u>" {
		t.Errorf("first misc bonus = %q", got)
	}
	if bonus.Bonus() != nil {
		t.Errorf("bonus should be absent, not %v", *bonus.Bonus())
	}
}

func TestShipModes(t *testing.T) {
	data := &sde.Data{Types: map[int32]*sde.Type{
		1: {Key: 1, Name: sde.Localized{En: "Jackdaw"}, CategoryID: categoryShip, Published: true},
		2: {Key: 2, Name: sde.Localized{En: "Jackdaw Sharpshooter Mode"}, GroupID: groupShipModifiers},
		3: {Key: 3, Name: sde.Localized{En: "Jackdaw Defense Mode"}, GroupID: groupShipModifiers},
		4: {Key: 4, Name: sde.Localized{En: "Navy Jackdaw"}, CategoryID: categoryShip, Published: true},
		5: {Key: 5, Name: sde.Localized{En: "Navy Jackdaw Defense Mode"}, GroupID: groupShipModifiers},
		6: {Key: 6, Name: sde.Localized{En: "Unknown Defense Mode"}, GroupID: groupShipModifiers},
		7: {Key: 7, Name: sde.Localized{En: "Jackdaw Blueprint Mode"}},
	}}

	modes := shipModes(data)
	if got := modes[1]; len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Errorf("modes of Jackdaw = %v, want [2 3]", got)
	}
	if got := modes[4]; len(got) != 1 || got[0] != 5 {
		t.Errorf("modes of Navy Jackdaw = %v, want [5]", got)
	}
	if len(modes) != 2 {
		t.Errorf("%d ships with modes, want 2", len(modes))
	}
}

// Regression test: load the repository's patches/effects.yaml, apply it, write
// sde.dat, and verify the PANIC effect carries all 12 burst dbuffs.
func TestPanicEffectBuffsRegression(t *testing.T) {
	dir := t.TempDir()
	rawEffects, err := os.ReadFile(filepath.Join("..", "..", "patches", patch.EffectsFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, patch.EffectsFile), rawEffects, 0o644); err != nil {
		t.Fatal(err)
	}

	spec, err := patch.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	wantBuffs := []struct {
		id    int32
		value float32
	}{
		{3, -50},
		{4, 100},
		{5, 1},
		{6, 1},
		{8, -99.99},
		{9, -90},
		{55, -75},
		{56, 100},
		{57, 1},
		{58, -100},
		{59, 1},
		{61, 1},
	}

	dbuffs := make(map[int32]*sde.DbuffCollection, len(wantBuffs))
	for _, b := range wantBuffs {
		dbuffs[b.id] = &sde.DbuffCollection{Key: b.id}
	}

	data := &sde.Data{
		BuildNumber: 1,
		Categories: map[int32]*sde.Category{
			7:  {Key: 7, Name: sde.Localized{En: "Module"}},
			66: {Key: 66, Name: sde.Localized{En: "Structure Module"}},
		},
		Types: map[int32]*sde.Type{
			37599: {
				Key:          37599,
				Name:         sde.Localized{En: "Pulse Activated Nexus Invulnerability Core"},
				CategoryID:   7,
				DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 6719}},
			},
		},
		DogmaAttributes: map[int32]*sde.DogmaAttribute{
			6:    {Key: 6, Name: "capacitorNeed"},
			1349: {Key: 1349, Name: "activationBlocked"},
		},
		DogmaEffects: map[int32]*sde.DogmaEffect{
			16:   {Key: 16, Name: "online", EffectCategoryID: int32(eve.EffectCategoryActive)},
			6465: {Key: 6465, Name: "fighterAbilityAttackM", EffectCategoryID: int32(eve.EffectCategoryTarget)},
			6431: {Key: 6431, Name: "fighterAbilityMissiles", EffectCategoryID: int32(eve.EffectCategoryTarget)},
			6719: {Key: 6719, Name: "moduleBonusIndustrialInvulnerability", EffectCategoryID: int32(eve.EffectCategoryActive)},
		},
		DbuffCollections: dbuffs,
	}

	if _, err := patch.Apply(spec, data); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "sde.dat")
	if err := Write(data, filename); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	root := eve.GetRootAsSde(raw, 0)

	var effect eve.DogmaEffect
	if !root.DogmaEffectsByKey(&effect, 6719) {
		t.Fatal("effect 6719 not found")
	}
	if effect.BuffsLength() != len(wantBuffs) {
		t.Fatalf("effect 6719 buffs = %d, want %d", effect.BuffsLength(), len(wantBuffs))
	}
	for i, want := range wantBuffs {
		var got eve.EffectBuff
		if !effect.Buffs(&got, i) {
			t.Fatalf("buff %d missing", i)
		}
		if got.Domain() != eve.BuffDomainBurst || got.BuffId() != want.id || got.ModifyingAttributeId() != 0 || got.Value() != want.value {
			t.Errorf("buff %d = domain=%v id=%d attr=%d value=%v, want burst id=%d attr=0 value=%v",
				i, got.Domain(), got.BuffId(), got.ModifyingAttributeId(), got.Value(), want.id, want.value)
		}
	}
}

// Regression test: load the repository's patches/effects.yaml, apply it, write
// sde.dat, and verify activationBlocked (1349) = 0 is set on activatable
// modules and omitted on passive modules, rigs, charges and ships.
func TestActivationBlockedRegression(t *testing.T) {
	dir := t.TempDir()
	rawEffects, err := os.ReadFile(filepath.Join("..", "..", "patches", patch.EffectsFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, patch.EffectsFile), rawEffects, 0o644); err != nil {
		t.Fatal(err)
	}

	spec, err := patch.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}

	dbuffs := make(map[int32]*sde.DbuffCollection)
	for _, id := range []int32{3, 4, 5, 6, 8, 9, 55, 56, 57, 58, 59, 61} {
		dbuffs[id] = &sde.DbuffCollection{Key: id}
	}

	data := &sde.Data{
		BuildNumber: 1,
		Categories: map[int32]*sde.Category{
			6:  {Key: 6, Name: sde.Localized{En: "Ship"}},
			7:  {Key: 7, Name: sde.Localized{En: "Module"}},
			8:  {Key: 8, Name: sde.Localized{En: "Charge"}},
			66: {Key: 66, Name: sde.Localized{En: "Structure Module"}},
		},
		DogmaAttributes: map[int32]*sde.DogmaAttribute{
			6:    {Key: 6, Name: "capacitorNeed"},
			1349: {Key: 1349, Name: "activationBlocked"},
		},
		DogmaEffects: map[int32]*sde.DogmaEffect{
			10:   {Key: 10, Name: "targetAttack", EffectCategoryID: int32(eve.EffectCategoryTarget)},
			16:   {Key: 16, Name: "online", EffectCategoryID: int32(eve.EffectCategoryActive)},
			101:  {Key: 101, Name: "useMissiles", EffectCategoryID: int32(eve.EffectCategoryActive)},
			2302: {Key: 2302, Name: "damageControl", EffectCategoryID: int32(eve.EffectCategoryOnline)},
			2663: {Key: 2663, Name: "rigSlot", EffectCategoryID: int32(eve.EffectCategoryPassive)},
			6465: {Key: 6465, Name: "fighterAbilityAttackM", EffectCategoryID: int32(eve.EffectCategoryTarget)},
			6431: {Key: 6431, Name: "fighterAbilityMissiles", EffectCategoryID: int32(eve.EffectCategoryTarget)},
			6719: {Key: 6719, Name: "moduleBonusIndustrialInvulnerability", EffectCategoryID: int32(eve.EffectCategoryActive)},
		},
		DbuffCollections: dbuffs,
		Types: map[int32]*sde.Type{
			587:  {Key: 587, Name: sde.Localized{En: "Rifter"}, CategoryID: 6, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 101}}},
			2048: {Key: 2048, Name: sde.Localized{En: "Damage Control II"}, CategoryID: 7, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 2302}}},
			2410: {Key: 2410, Name: sde.Localized{En: "Heavy Missile Launcher II"}, CategoryID: 7, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 101}}},
			2629: {Key: 2629, Name: sde.Localized{En: "Scourge Fury Heavy Missile"}, CategoryID: 8},
			3001: {Key: 3001, Name: sde.Localized{En: "Pulse Laser"}, CategoryID: 7, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 10}}},
			3002: {Key: 3002, Name: sde.Localized{En: "Cap Only Module"}, CategoryID: 7, DogmaAttributes: []sde.TypeDogmaAttribute{{AttributeID: 6, Value: 15}}, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}}},
			3003: {Key: 3003, Name: sde.Localized{En: "Rig"}, CategoryID: 7, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 2663}}},
			3004: {Key: 3004, Name: sde.Localized{En: "Standup Launcher"}, CategoryID: 66, DogmaEffects: []sde.TypeDogmaEffect{{EffectID: 16}, {EffectID: 101}}},
		},
	}

	if _, err := patch.Apply(spec, data); err != nil {
		t.Fatal(err)
	}

	filename := filepath.Join(t.TempDir(), "sde.dat")
	if err := Write(data, filename); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	root := eve.GetRootAsSde(raw, 0)

	want := map[int32]bool{
		587:  false, // Ship
		2048: false, // Passive module (online only)
		2410: true,  // Active-effect module
		2629: false, // Charge
		3001: true,  // Target-effect module
		3002: true,  // capacitorNeed module
		3003: false, // Rig
		3004: true,  // Activatable structure module
	}
	for id, expect := range want {
		var entry eve.Type
		if !root.TypesByKey(&entry, id) {
			t.Fatalf("type %d not found", id)
		}
		found := false
		var attr eve.TypeDogmaAttribute
		for i := range entry.DogmaAttributesLength() {
			if entry.DogmaAttributes(&attr, i) && attr.AttributeId() == 1349 {
				found = true
				if attr.Value() != 0 {
					t.Errorf("type %d activationBlocked = %v, want 0", id, attr.Value())
				}
			}
		}
		if found != expect {
			t.Errorf("type %d has activationBlocked = %t, want %t", id, found, expect)
		}
	}
}

func TestSdeDecimalAndNeedsPrecise(t *testing.T) {
	tests := []struct {
		name        string
		raw         float64
		wantPrecise bool
	}{
		{"zero", 0, false},
		{"negative zero", math.Copysign(0, -1), false},
		{"small int", 168, false},
		{"exact 2^24", 16777216, false},
		{"exact -2^24", -16777216, false},
		{"2^24+1 lossy", 16777217, true},
		{"2^24+2 lossless", 16777218, false},
		{"clean decimal 0.7", 0.7, false},
		{"clean decimal 1.15", 1.15, false},
		{"clean decimal -99.99", -99.99, false},
		{"maxDirectionalScanRange", 2147483647000, true},
		{"maxDirectionalScanRange default", 2147483648000, true},
		{"warpItemActivationLimit default", 149599993856, true},
		{"Customs Office Gantry capacity", 19500001, true},
		{"Cockroach capacity", 999999999, true},
		{"repeating decimal radius", 13.33333333, true},
		{"repeating decimal mass", 6666.666667, true},
		{"alignTime -ln(0.25)", 1.3862943611198906, true},
		// Exact midpoint ties between Go Ryū (half-to-even) and Rust flt2dec (half-away-from-zero).
		{"tie exact midpoint 3.69140625", 3.69140625, true},
		{"tie even side 3.6914062 (Rust produces 3.6914063)", 3.6914062, true},
		{"tie away-from-zero side 3.6914063 (matches Rust)", 3.6914063, false},
		{"tie power-of-two 2^-12 exact", 0.000244140625, true},
		{"tie power-of-two even side", 0.00024414062, true},
		{"tie power-of-two away-from-zero side", 0.00024414063, false},
		// Special floats.
		{"positive inf", math.Inf(1), false},
		{"negative inf", math.Inf(-1), false},
		{"NaN", math.NaN(), false},
		{"f32 overflow", 1e300, true},
		{"f32 underflow", 1e-50, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsPrecise(tc.raw); got != tc.wantPrecise {
				t.Errorf("needsPrecise(%.17g) = %v (sdeDecimal(f32)=%.17g), want %v",
					tc.raw, got, sdeDecimal(float32(tc.raw)), tc.wantPrecise)
			}
		})
	}
}

func TestWritePreciseOverrides(t *testing.T) {
	data := &sde.Data{
		BuildNumber: 1,
		Types: map[int32]*sde.Type{
			1: {
				Key:      1,
				Name:     sde.Localized{En: "Lossless Ship"},
				Capacity: ptr(500.0),
				Mass:     ptr(1000000.0),
				Radius:   ptr(35.5),
				Volume:   ptr(2500.0),
				DogmaAttributes: []sde.TypeDogmaAttribute{
					{AttributeID: 9, Value: 168},
					{AttributeID: 64, Value: 1.15},
				},
			},
			2: {
				Key:      2,
				Name:     sde.Localized{En: "Lossy Ship A"},
				Capacity: ptr(19500001.0),
				Mass:     ptr(6666.666667),
				Radius:   ptr(13.33333333),
				Volume:   ptr(65449847.0),
				// Intentionally unsorted to verify dogma_attributes_precise is sorted.
				DogmaAttributes: []sde.TypeDogmaAttribute{
					{AttributeID: 5796, Value: 2147483647000},
					{AttributeID: 9, Value: 168},
					{AttributeID: 64, Value: 1.3862943611198906},
				},
			},
			3: {
				Key:  3,
				Name: sde.Localized{En: "Lossy Ship B (identical precise vector)"},
				DogmaAttributes: []sde.TypeDogmaAttribute{
					{AttributeID: 64, Value: 1.3862943611198906},
					{AttributeID: 5796, Value: 2147483647000},
				},
			},
			4: {
				Key:  4,
				Name: sde.Localized{En: "Lossy Ship C (same f32, different f64)"},
				DogmaAttributes: []sde.TypeDogmaAttribute{
					{AttributeID: 5796, Value: 2147483647001},
				},
			},
		},
		DogmaAttributes: map[int32]*sde.DogmaAttribute{
			9:    {Key: 9, Name: "hp", DefaultValue: 0},
			5432: {Key: 5432, Name: "warpItemActivationLimit", DefaultValue: 149599993856},
			5796: {Key: 5796, Name: "maxDirectionalScanRange", DefaultValue: 2147483648000},
		},
	}

	filename := filepath.Join(t.TempDir(), "sde.dat")
	if err := Write(data, filename); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	if err := VerifyPrecision(data, raw); err != nil {
		t.Fatalf("VerifyPrecision failed: %v", err)
	}

	root := eve.GetRootAsSde(raw, 0)

	// Lossless type must omit all *_precise fields.
	var lossless eve.Type
	if !root.TypesByKey(&lossless, 1) {
		t.Fatal("type 1 not found")
	}
	if lossless.DogmaAttributesPreciseLength() != 0 {
		t.Errorf("lossless type has %d precise attributes, want 0", lossless.DogmaAttributesPreciseLength())
	}
	if lossless.CapacityPrecise() != nil || lossless.MassPrecise() != nil || lossless.RadiusPrecise() != nil || lossless.VolumePrecise() != nil {
		t.Error("lossless type should omit all *_precise property overrides")
	}

	// Lossy type 2 must keep f32 fields AND emit sorted precise overrides.
	var lossy eve.Type
	if !root.TypesByKey(&lossy, 2) {
		t.Fatal("type 2 not found")
	}
	if lossy.DogmaAttributesLength() != 3 {
		t.Errorf("type 2 dogma_attributes length = %d, want 3", lossy.DogmaAttributesLength())
	}
	if lossy.DogmaAttributesPreciseLength() != 2 {
		t.Fatalf("type 2 dogma_attributes_precise length = %d, want 2", lossy.DogmaAttributesPreciseLength())
	}
	var p0, p1 eve.TypeDogmaAttributePrecise
	lossy.DogmaAttributesPrecise(&p0, 0)
	lossy.DogmaAttributesPrecise(&p1, 1)
	if p0.AttributeId() != 64 || p0.Value() != 1.3862943611198906 {
		t.Errorf("precise[0] = (%d, %.17g), want (64, 1.3862943611198906)", p0.AttributeId(), p0.Value())
	}
	if p1.AttributeId() != 5796 || p1.Value() != 2147483647000 {
		t.Errorf("precise[1] = (%d, %.17g), want (5796, 2147483647000)", p1.AttributeId(), p1.Value())
	}
	if got := lossy.CapacityPrecise(); got == nil || *got != 19500001.0 {
		t.Errorf("capacity_precise = %v, want 19500001", got)
	}
	if got := lossy.MassPrecise(); got == nil || *got != 6666.666667 {
		t.Errorf("mass_precise = %v, want 6666.666667", got)
	}
	if got := lossy.RadiusPrecise(); got == nil || *got != 13.33333333 {
		t.Errorf("radius_precise = %v, want 13.33333333", got)
	}
	if got := lossy.VolumePrecise(); got == nil || *got != 65449847.0 {
		t.Errorf("volume_precise = %v, want 65449847", got)
	}

	// DogmaAttribute defaults.
	var attr eve.DogmaAttribute
	if !root.DogmaAttributesByKey(&attr, 9) || attr.DefaultValuePrecise() != nil {
		t.Error("attribute 9 should omit default_value_precise")
	}
	if !root.DogmaAttributesByKey(&attr, 5432) || attr.DefaultValuePrecise() == nil || *attr.DefaultValuePrecise() != 149599993856 {
		t.Errorf("attribute 5432 default_value_precise = %v, want 149599993856", attr.DefaultValuePrecise())
	}
	if !root.DogmaAttributesByKey(&attr, 5796) || attr.DefaultValuePrecise() == nil || *attr.DefaultValuePrecise() != 2147483648000 {
		t.Errorf("attribute 5796 default_value_precise = %v, want 2147483648000", attr.DefaultValuePrecise())
	}
}

func TestFullSDEPrecision(t *testing.T) {
	sdeDir := filepath.Join("..", "..", "sde")
	build := sde.LocalBuild(sdeDir)
	if build == 0 {
		t.Skip("no local SDE downloaded in sde/")
	}

	path, err := sde.Download(sdeDir, "tranquility", build)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Verify raw EVE SDE round-trips with zero precision loss.
	rawData, err := sde.Load(path, build)
	if err != nil {
		t.Fatal(err)
	}
	rawFile := filepath.Join(t.TempDir(), "sde-raw.dat")
	if err := Write(rawData, rawFile); err != nil {
		t.Fatal(err)
	}
	rawBuf, err := os.ReadFile(rawFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPrecision(rawData, rawBuf); err != nil {
		t.Fatalf("raw SDE precision verification failed: %v", err)
	}

	// 2. Verify patched SDE round-trips with zero precision loss.
	spec, err := patch.Load(filepath.Join("..", "..", "patches"))
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}
	patchedData := rawData
	if _, err := patch.Apply(spec, patchedData); err != nil {
		t.Fatal(err)
	}
	patchedFile := filepath.Join(t.TempDir(), "sde-patched.dat")
	if err := Write(patchedData, patchedFile); err != nil {
		t.Fatal(err)
	}
	patchedBuf, err := os.ReadFile(patchedFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPrecision(patchedData, patchedBuf); err != nil {
		t.Fatalf("patched SDE precision verification failed: %v", err)
	}

	root := eve.GetRootAsSde(patchedBuf, 0)
	var attrOverrides, publishedAttrOverrides, typesWithAttrOverrides int
	var capOverrides, massOverrides, radOverrides, volOverrides int
	var fbType eve.Type
	for i := range root.TypesLength() {
		root.Types(&fbType, i)
		if n := fbType.DogmaAttributesPreciseLength(); n > 0 {
			typesWithAttrOverrides++
			attrOverrides += n
			if fbType.Published() {
				publishedAttrOverrides += n
			}
		}
		if fbType.CapacityPrecise() != nil {
			capOverrides++
		}
		if fbType.MassPrecise() != nil {
			massOverrides++
		}
		if fbType.RadiusPrecise() != nil {
			radOverrides++
		}
		if fbType.VolumePrecise() != nil {
			volOverrides++
		}
	}
	var defaultOverrides int
	var fbAttr eve.DogmaAttribute
	for i := range root.DogmaAttributesLength() {
		root.DogmaAttributes(&fbAttr, i)
		if fbAttr.DefaultValuePrecise() != nil {
			defaultOverrides++
		}
	}
	t.Logf("SDE build %d precise overrides: %d TypeDogmaAttributePrecise (%d on published types) across %d types; %d Type property overrides (capacity=%d mass=%d radius=%d volume=%d); %d DogmaAttribute default overrides",
		build, attrOverrides, publishedAttrOverrides, typesWithAttrOverrides,
		capOverrides+massOverrides+radOverrides+volOverrides, capOverrides, massOverrides, radOverrides, volOverrides,
		defaultOverrides)
}
