// Package fbs writes the SDE out as a flatbuffer.
//
// The eve sub-package is generated; re-generate it after changing the schema.
package fbs

//go:generate flatc --go -o . ../../specs/eve.fbs ../../specs/names.fbs ../../specs/texts.fbs

import (
	"cmp"
	"encoding/binary"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	flatbuffers "github.com/google/flatbuffers/go"

	"github.com/EVEShipFit/sde-patched/internal/fbs/eve"
	"github.com/EVEShipFit/sde-patched/internal/sde"
)

// Write serialises the data into a flatbuffer file. The names of types in
// languages other than English are not in it; see WriteNames.
func Write(data *sde.Data, filename string) error {
	builder := flatbuffers.NewBuilder(64 * 1024 * 1024)

	types := writeTypes(builder, data)
	groups := writeGroups(builder, data)
	categories := writeCategories(builder, data)
	marketGroups := writeMarketGroups(builder, data)
	metaGroups := writeMetaGroups(builder, data)
	fighterAbilities := writeFighterAbilities(builder, data)
	attributes := writeAttributes(builder, data)
	units := writeDogmaUnits(builder, data)
	attributeCategories := writeAttributeCategories(builder, data)
	effects := writeEffects(builder, data)
	dbuffCollections := writeDbuffCollections(builder, data)
	mutaplasmids := writeMutaplasmids(builder, data)
	releaseDate := writeReleaseDate(builder, data)

	eve.SdeStart(builder)
	eve.SdeAddBuildNumber(builder, data.BuildNumber)
	eve.SdeAddMajorVersion(builder, data.MajorVersion)
	eve.SdeAddReleaseDate(builder, releaseDate)
	eve.SdeAddTypes(builder, types)
	eve.SdeAddGroups(builder, groups)
	eve.SdeAddCategories(builder, categories)
	eve.SdeAddDogmaAttributes(builder, attributes)
	eve.SdeAddDogmaEffects(builder, effects)
	eve.SdeAddDbuffCollections(builder, dbuffCollections)
	eve.SdeAddMutaplasmids(builder, mutaplasmids)
	eve.SdeAddMarketGroups(builder, marketGroups)
	eve.SdeAddMetaGroups(builder, metaGroups)
	eve.SdeAddDogmaUnits(builder, units)
	eve.SdeAddDogmaAttributeCategories(builder, attributeCategories)
	eve.SdeAddFighterAbilities(builder, fighterAbilities)
	builder.FinishWithFileIdentifier(eve.SdeEnd(builder), []byte("ESF1"))

	return os.WriteFile(filename, builder.FinishedBytes(), 0o644)
}

func sortedKeys[T any](entries map[int32]T) []int32 {
	keys := make([]int32, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

// WriteNames serialises the name lookup into a flatbuffer file of its own.
// Every name of every type, in every language, so that a fit written in any of
// them leads back to a type.
func WriteNames(data *sde.Data, filename string) error {
	type entry struct {
		name   string
		typeID int32
	}

	entries := make([]entry, 0, len(data.Types)*4)
	seen := map[entry]bool{}

	for _, key := range sortedKeys(data.Types) {
		name := data.Types[key].Name

		for _, value := range []string{name.En, name.De, name.Es, name.Fr, name.Ja, name.Ko, name.Ru, name.Zh} {
			if value == "" {
				continue
			}

			// Most languages leave most names untouched, so the same name
			// turns up over and over for the same type.
			item := entry{name: strings.ToLower(value), typeID: key}
			if seen[item] {
				continue
			}
			seen[item] = true
			entries = append(entries, item)
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].name != entries[j].name {
			return entries[i].name < entries[j].name
		}
		return entries[i].typeID < entries[j].typeID
	})

	builder := flatbuffers.NewBuilder(64 * 1024 * 1024)

	// A vector of strings holds offsets, so every string has to be written
	// before the vector itself starts.
	offsets := make([]flatbuffers.UOffsetT, len(entries))
	for i, item := range entries {
		offsets[i] = builder.CreateSharedString(item.name)
	}

	eve.NamesStartNamesVector(builder, len(entries))
	for i := len(entries) - 1; i >= 0; i-- {
		builder.PrependUOffsetT(offsets[i])
	}
	names := builder.EndVector(len(entries))

	eve.NamesStartTypeIdsVector(builder, len(entries))
	for i := len(entries) - 1; i >= 0; i-- {
		builder.PrependInt32(entries[i].typeID)
	}
	typeIDs := builder.EndVector(len(entries))
	releaseDate := writeReleaseDate(builder, data)

	eve.NamesStart(builder)
	eve.NamesAddBuildNumber(builder, data.BuildNumber)
	eve.NamesAddReleaseDate(builder, releaseDate)
	eve.NamesAddNames(builder, names)
	eve.NamesAddTypeIds(builder, typeIDs)
	builder.FinishWithFileIdentifier(eve.NamesEnd(builder), []byte("ESFN"))

	return os.WriteFile(filename, builder.FinishedBytes(), 0o644)
}

// WriteTexts writes the tooltips of dogma attributes and the bonuses of types, in English.
func WriteTexts(data *sde.Data, filename string) error {
	builder := flatbuffers.NewBuilder(1024 * 1024)

	var offsets []flatbuffers.UOffsetT
	for _, key := range sortedKeys(data.DogmaAttributes) {
		entry := data.DogmaAttributes[key]
		if entry.TooltipTitle.En == "" && entry.TooltipDescription.En == "" {
			continue
		}

		var title, description flatbuffers.UOffsetT
		if entry.TooltipTitle.En != "" {
			title = builder.CreateSharedString(entry.TooltipTitle.En)
		}
		if entry.TooltipDescription.En != "" {
			description = builder.CreateSharedString(entry.TooltipDescription.En)
		}

		eve.DogmaAttributeTextStart(builder)
		eve.DogmaAttributeTextAddId(builder, entry.Key)
		eve.DogmaAttributeTextAddTooltipTitle(builder, title)
		eve.DogmaAttributeTextAddTooltipDescription(builder, description)
		offsets = append(offsets, eve.DogmaAttributeTextEnd(builder))
	}
	attributes := builder.CreateVectorOfSortedTables(offsets, eve.DogmaAttributeTextKeyCompare)
	typeBonuses := writeTypeBonuses(builder, data)
	releaseDate := writeReleaseDate(builder, data)

	eve.TextsStart(builder)
	eve.TextsAddBuildNumber(builder, data.BuildNumber)
	eve.TextsAddReleaseDate(builder, releaseDate)
	eve.TextsAddDogmaAttributes(builder, attributes)
	eve.TextsAddTypeBonuses(builder, typeBonuses)
	builder.FinishWithFileIdentifier(eve.TextsEnd(builder), []byte("ESFT"))

	return os.WriteFile(filename, builder.FinishedBytes(), 0o644)
}

func writeTypeBonuses(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	var offsets []flatbuffers.UOffsetT
	for _, key := range sortedKeys(data.TypeBonuses) {
		if _, ok := data.Types[key]; !ok {
			continue
		}
		entry := data.TypeBonuses[key]

		var skills []flatbuffers.UOffsetT
		for _, skill := range entry.Skills {
			bonuses := writeBonusList(builder, skill.Bonuses)
			eve.TypeBonusSkillStart(builder)
			eve.TypeBonusSkillAddSkillTypeId(builder, skill.SkillTypeID)
			eve.TypeBonusSkillAddBonuses(builder, bonuses)
			skills = append(skills, eve.TypeBonusSkillEnd(builder))
		}

		var skillVector, roleBonuses, miscBonuses flatbuffers.UOffsetT
		if len(skills) > 0 {
			skillVector = writeOffsets(builder, skills)
		}
		if len(entry.RoleBonuses) > 0 {
			roleBonuses = writeBonusList(builder, entry.RoleBonuses)
		}
		if len(entry.MiscBonuses) > 0 {
			miscBonuses = writeBonusList(builder, entry.MiscBonuses)
		}

		eve.TypeBonusesStart(builder)
		eve.TypeBonusesAddId(builder, key)
		eve.TypeBonusesAddSkills(builder, skillVector)
		eve.TypeBonusesAddRoleBonuses(builder, roleBonuses)
		eve.TypeBonusesAddMiscBonuses(builder, miscBonuses)
		offsets = append(offsets, eve.TypeBonusesEnd(builder))
	}
	return builder.CreateVectorOfSortedTables(offsets, eve.TypeBonusesKeyCompare)
}

// writeBonusList writes bonuses in the order EVE shows them.
func writeBonusList(builder *flatbuffers.Builder, bonuses []sde.TypeBonus) flatbuffers.UOffsetT {
	sorted := slices.Clone(bonuses)
	slices.SortStableFunc(sorted, func(a, b sde.TypeBonus) int { return int(a.Importance - b.Importance) })

	offsets := make([]flatbuffers.UOffsetT, 0, len(sorted))
	for _, bonus := range sorted {
		text := builder.CreateSharedString(bonus.Text.En)
		eve.TypeBonusStart(builder)
		if bonus.Bonus != nil {
			eve.TypeBonusAddBonus(builder, float32(*bonus.Bonus))
		}
		eve.TypeBonusAddUnitId(builder, bonus.UnitID)
		eve.TypeBonusAddText(builder, text)
		offsets = append(offsets, eve.TypeBonusEnd(builder))
	}
	return writeOffsets(builder, offsets)
}

func writeReleaseDate(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	return builder.CreateString(data.ReleaseDate.UTC().Format(time.RFC3339))
}

func writeTypes(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.Types))
	modes := shipModes(data)

	// Many types carry identical dogma, so identical vectors are shared.
	attributeVectors := map[string]flatbuffers.UOffsetT{}
	preciseAttributeVectors := map[string]flatbuffers.UOffsetT{}
	effectVectors := map[string]flatbuffers.UOffsetT{}

	for _, key := range sortedKeys(data.Types) {
		entry := data.Types[key]

		name := builder.CreateSharedString(entry.Name.En)

		var attributes flatbuffers.UOffsetT
		var preciseAttributes flatbuffers.UOffsetT
		if len(entry.DogmaAttributes) > 0 {
			cacheKey := attributeCacheKey(entry.DogmaAttributes)
			attributes = attributeVectors[cacheKey]
			if attributes == 0 {
				eve.TypeStartDogmaAttributesVector(builder, len(entry.DogmaAttributes))
				for i := len(entry.DogmaAttributes) - 1; i >= 0; i-- {
					attribute := entry.DogmaAttributes[i]
					eve.CreateTypeDogmaAttribute(builder, attribute.AttributeID, float32(attribute.Value))
				}
				attributes = builder.EndVector(len(entry.DogmaAttributes))
				attributeVectors[cacheKey] = attributes
			}

			var precise []sde.TypeDogmaAttribute
			for _, attribute := range entry.DogmaAttributes {
				if needsPrecise(attribute.Value) {
					precise = append(precise, attribute)
				}
			}
			if len(precise) > 0 {
				slices.SortFunc(precise, func(a, b sde.TypeDogmaAttribute) int {
					return cmp.Compare(a.AttributeID, b.AttributeID)
				})
				preciseKey := preciseAttributeCacheKey(precise)
				preciseAttributes = preciseAttributeVectors[preciseKey]
				if preciseAttributes == 0 {
					eve.TypeStartDogmaAttributesPreciseVector(builder, len(precise))
					for i := len(precise) - 1; i >= 0; i-- {
						attribute := precise[i]
						eve.CreateTypeDogmaAttributePrecise(builder, attribute.AttributeID, attribute.Value)
					}
					preciseAttributes = builder.EndVector(len(precise))
					preciseAttributeVectors[preciseKey] = preciseAttributes
				}
			}
		}

		var effects flatbuffers.UOffsetT
		if len(entry.DogmaEffects) > 0 {
			cacheKey := effectCacheKey(entry.DogmaEffects)
			effects = effectVectors[cacheKey]
			if effects == 0 {
				eve.TypeStartDogmaEffectsVector(builder, len(entry.DogmaEffects))
				for i := len(entry.DogmaEffects) - 1; i >= 0; i-- {
					effect := entry.DogmaEffects[i]
					eve.CreateTypeDogmaEffect(builder, effect.EffectID, effect.IsDefault)
				}
				effects = builder.EndVector(len(entry.DogmaEffects))
				effectVectors[cacheKey] = effects
			}
		}

		var abilities flatbuffers.UOffsetT
		if len(entry.FighterAbilities) > 0 {
			eve.TypeStartFighterAbilitiesVector(builder, len(entry.FighterAbilities))
			for i := len(entry.FighterAbilities) - 1; i >= 0; i-- {
				ability := entry.FighterAbilities[i]
				eve.CreateTypeFighterAbility(builder,
					ability.Slot,
					ability.AbilityID,
					float32(ability.CooldownSeconds),
					ability.ChargeCount,
					float32(ability.RearmTimeSeconds),
				)
			}
			abilities = builder.EndVector(len(entry.FighterAbilities))
		}

		modeTypeIDs := writeInt32s(builder, modes[key])

		eve.TypeStart(builder)
		eve.TypeAddId(builder, entry.Key)
		eve.TypeAddName(builder, name)
		eve.TypeAddGroupId(builder, entry.GroupID)
		eve.TypeAddCategoryId(builder, entry.CategoryID)
		eve.TypeAddPublished(builder, entry.Published)
		eve.TypeAddFactionId(builder, entry.FactionID)
		eve.TypeAddMarketGroupId(builder, entry.MarketGroupID)
		eve.TypeAddMetaGroupId(builder, entry.MetaGroupID)
		eve.TypeAddRaceId(builder, entry.RaceID)
		eve.TypeAddVariationParentTypeId(builder, entry.VariationParentTypeID)
		if entry.Capacity != nil {
			eve.TypeAddCapacity(builder, float32(*entry.Capacity))
			if needsPrecise(*entry.Capacity) {
				eve.TypeAddCapacityPrecise(builder, *entry.Capacity)
			}
		}
		if entry.Mass != nil {
			eve.TypeAddMass(builder, float32(*entry.Mass))
			if needsPrecise(*entry.Mass) {
				eve.TypeAddMassPrecise(builder, *entry.Mass)
			}
		}
		if entry.Radius != nil {
			eve.TypeAddRadius(builder, float32(*entry.Radius))
			if needsPrecise(*entry.Radius) {
				eve.TypeAddRadiusPrecise(builder, *entry.Radius)
			}
		}
		if entry.Volume != nil {
			eve.TypeAddVolume(builder, float32(*entry.Volume))
			if needsPrecise(*entry.Volume) {
				eve.TypeAddVolumePrecise(builder, *entry.Volume)
			}
		}
		if attributes != 0 {
			eve.TypeAddDogmaAttributes(builder, attributes)
		}
		if preciseAttributes != 0 {
			eve.TypeAddDogmaAttributesPrecise(builder, preciseAttributes)
		}
		if effects != 0 {
			eve.TypeAddDogmaEffects(builder, effects)
		}
		if abilities != 0 {
			eve.TypeAddFighterAbilities(builder, abilities)
		}
		if modeTypeIDs != 0 {
			eve.TypeAddModeTypeIds(builder, modeTypeIDs)
		}
		offsets = append(offsets, eve.TypeEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.TypeKeyCompare)
}

func attributeCacheKey(entries []sde.TypeDogmaAttribute) string {
	key := make([]byte, 0, len(entries)*8)
	for _, entry := range entries {
		key = binary.LittleEndian.AppendUint32(key, uint32(entry.AttributeID))
		key = binary.LittleEndian.AppendUint32(key, math.Float32bits(float32(entry.Value)))
	}
	return string(key)
}

func preciseAttributeCacheKey(entries []sde.TypeDogmaAttribute) string {
	key := make([]byte, 0, len(entries)*12)
	for _, entry := range entries {
		key = binary.LittleEndian.AppendUint32(key, uint32(entry.AttributeID))
		key = binary.LittleEndian.AppendUint64(key, math.Float64bits(entry.Value))
	}
	return string(key)
}

func effectCacheKey(entries []sde.TypeDogmaEffect) string {
	key := make([]byte, 0, len(entries)*5)
	for _, entry := range entries {
		key = binary.LittleEndian.AppendUint32(key, uint32(entry.EffectID))
		if entry.IsDefault {
			key = append(key, 1)
		} else {
			key = append(key, 0)
		}
	}
	return string(key)
}

func writeGroups(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.Groups))
	typeIDs := typeIDsBy(data, func(entry *sde.Type) int32 { return entry.GroupID })

	for _, key := range sortedKeys(data.Groups) {
		entry := data.Groups[key]
		name := builder.CreateString(entry.Name.En)
		types := writeInt32s(builder, typeIDs[key])

		eve.GroupStart(builder)
		eve.GroupAddId(builder, entry.Key)
		eve.GroupAddName(builder, name)
		eve.GroupAddCategoryId(builder, entry.CategoryID)
		eve.GroupAddPublished(builder, entry.Published)
		if types != 0 {
			eve.GroupAddTypeIds(builder, types)
		}
		offsets = append(offsets, eve.GroupEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.GroupKeyCompare)
}

func writeCategories(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.Categories))

	for _, key := range sortedKeys(data.Categories) {
		entry := data.Categories[key]
		name := builder.CreateString(entry.Name.En)

		eve.CategoryStart(builder)
		eve.CategoryAddId(builder, entry.Key)
		eve.CategoryAddName(builder, name)
		eve.CategoryAddPublished(builder, entry.Published)
		offsets = append(offsets, eve.CategoryEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.CategoryKeyCompare)
}

func writeMarketGroups(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.MarketGroups))
	typeIDs := typeIDsBy(data, func(entry *sde.Type) int32 { return entry.MarketGroupID })

	for _, key := range sortedKeys(data.MarketGroups) {
		entry := data.MarketGroups[key]
		name := builder.CreateString(entry.Name.En)
		types := writeInt32s(builder, typeIDs[key])

		eve.MarketGroupStart(builder)
		eve.MarketGroupAddId(builder, entry.Key)
		eve.MarketGroupAddName(builder, name)
		eve.MarketGroupAddParentGroupId(builder, entry.ParentGroupID)
		if types != 0 {
			eve.MarketGroupAddTypeIds(builder, types)
		}
		offsets = append(offsets, eve.MarketGroupEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.MarketGroupKeyCompare)
}

// typeIDsBy lists the IDs of all types by the key `by` gives them, lowest ID first.
func typeIDsBy(data *sde.Data, by func(*sde.Type) int32) map[int32][]int32 {
	typeIDs := map[int32][]int32{}
	for _, key := range sortedKeys(data.Types) {
		group := by(data.Types[key])
		typeIDs[group] = append(typeIDs[group], key)
	}
	return typeIDs
}

// writeInt32s returns 0 for an empty list.
func writeOffsets(builder *flatbuffers.Builder, offsets []flatbuffers.UOffsetT) flatbuffers.UOffsetT {
	builder.StartVector(4, len(offsets), 4)
	for i := len(offsets) - 1; i >= 0; i-- {
		builder.PrependUOffsetT(offsets[i])
	}
	return builder.EndVector(len(offsets))
}

func writeInt32s(builder *flatbuffers.Builder, values []int32) flatbuffers.UOffsetT {
	if len(values) == 0 {
		return 0
	}
	builder.StartVector(4, len(values), 4)
	for i := len(values) - 1; i >= 0; i-- {
		builder.PrependInt32(values[i])
	}
	return builder.EndVector(len(values))
}

func writeMetaGroups(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.MetaGroups))

	for _, key := range sortedKeys(data.MetaGroups) {
		entry := data.MetaGroups[key]
		name := builder.CreateString(entry.Name.En)

		eve.MetaGroupStart(builder)
		eve.MetaGroupAddId(builder, entry.Key)
		eve.MetaGroupAddName(builder, name)
		offsets = append(offsets, eve.MetaGroupEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.MetaGroupKeyCompare)
}

func writeFighterAbilities(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.FighterAbilities))

	for _, key := range sortedKeys(data.FighterAbilities) {
		entry := data.FighterAbilities[key]
		name := builder.CreateString(entry.DisplayName.En)

		eve.FighterAbilityStart(builder)
		eve.FighterAbilityAddId(builder, entry.Key)
		eve.FighterAbilityAddName(builder, name)
		eve.FighterAbilityAddEffectId(builder, entry.EffectID)
		offsets = append(offsets, eve.FighterAbilityEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.FighterAbilityKeyCompare)
}

func writeAttributes(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.DogmaAttributes))

	for _, key := range sortedKeys(data.DogmaAttributes) {
		entry := data.DogmaAttributes[key]
		name := builder.CreateString(entry.Name)
		displayName := builder.CreateString(entry.DisplayName.En)

		eve.DogmaAttributeStart(builder)
		eve.DogmaAttributeAddId(builder, entry.Key)
		eve.DogmaAttributeAddName(builder, name)
		eve.DogmaAttributeAddDisplayName(builder, displayName)
		eve.DogmaAttributeAddDefaultValue(builder, float32(entry.DefaultValue))
		if needsPrecise(entry.DefaultValue) {
			eve.DogmaAttributeAddDefaultValuePrecise(builder, entry.DefaultValue)
		}
		eve.DogmaAttributeAddHighIsGood(builder, entry.HighIsGood)
		eve.DogmaAttributeAddStackable(builder, entry.Stackable)
		eve.DogmaAttributeAddPublished(builder, entry.Published)
		eve.DogmaAttributeAddUnitId(builder, entry.UnitID)
		eve.DogmaAttributeAddMinAttributeId(builder, entry.MinAttributeID)
		eve.DogmaAttributeAddMaxAttributeId(builder, entry.MaxAttributeID)
		eve.DogmaAttributeAddCategoryId(builder, entry.CategoryID)
		eve.DogmaAttributeAddIconId(builder, entry.IconID)
		offsets = append(offsets, eve.DogmaAttributeEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.DogmaAttributeKeyCompare)
}

func writeDogmaUnits(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.DogmaUnits))

	for _, key := range sortedKeys(data.DogmaUnits) {
		entry := data.DogmaUnits[key]
		name := builder.CreateString(entry.Name)
		displayName := builder.CreateString(entry.DisplayName.En)

		eve.DogmaUnitStart(builder)
		eve.DogmaUnitAddId(builder, entry.Key)
		eve.DogmaUnitAddName(builder, name)
		eve.DogmaUnitAddDisplayName(builder, displayName)
		offsets = append(offsets, eve.DogmaUnitEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.DogmaUnitKeyCompare)
}

func writeAttributeCategories(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.DogmaCategories))

	for _, key := range sortedKeys(data.DogmaCategories) {
		entry := data.DogmaCategories[key]
		name := builder.CreateString(entry.Name)

		eve.DogmaAttributeCategoryStart(builder)
		eve.DogmaAttributeCategoryAddId(builder, entry.Key)
		eve.DogmaAttributeCategoryAddName(builder, name)
		offsets = append(offsets, eve.DogmaAttributeCategoryEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.DogmaAttributeCategoryKeyCompare)
}

func writeEffects(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.DogmaEffects))

	for _, key := range sortedKeys(data.DogmaEffects) {
		entry := data.DogmaEffects[key]
		name := builder.CreateString(entry.Name)
		displayName := builder.CreateString(entry.DisplayName.En)

		eve.DogmaEffectStartModifiersVector(builder, len(entry.Modifiers))
		for i := len(entry.Modifiers) - 1; i >= 0; i-- {
			modifier := entry.Modifiers[i]
			eve.CreateModifier(builder,
				modifier.Domain,
				modifier.Func,
				modifier.Operation,
				modifier.ModifiedAttributeID,
				modifier.ModifyingAttributeID,
				modifier.GroupID,
				modifier.SkillTypeID,
			)
		}
		modifiers := builder.EndVector(len(entry.Modifiers))

		var buffs flatbuffers.UOffsetT
		if len(entry.Buffs) > 0 {
			eve.DogmaEffectStartBuffsVector(builder, len(entry.Buffs))
			for i := len(entry.Buffs) - 1; i >= 0; i-- {
				buff := entry.Buffs[i]
				eve.CreateEffectBuff(builder,
					buff.Domain,
					buff.BuffID,
					buff.ModifyingAttributeID,
					float32(buff.Value),
				)
			}
			buffs = builder.EndVector(len(entry.Buffs))
		}

		eve.DogmaEffectStart(builder)
		eve.DogmaEffectAddId(builder, entry.Key)
		eve.DogmaEffectAddName(builder, name)
		eve.DogmaEffectAddDisplayName(builder, displayName)
		eve.DogmaEffectAddEffectCategory(builder, eve.EffectCategory(entry.EffectCategoryID))
		eve.DogmaEffectAddPublished(builder, entry.Published)
		eve.DogmaEffectAddElectronicChance(builder, entry.ElectronicChance)
		eve.DogmaEffectAddIsAssistance(builder, entry.IsAssistance)
		eve.DogmaEffectAddIsOffensive(builder, entry.IsOffensive)
		eve.DogmaEffectAddIsWarpSafe(builder, entry.IsWarpSafe)
		eve.DogmaEffectAddPropulsionChance(builder, entry.PropulsionChance)
		eve.DogmaEffectAddRangeChance(builder, entry.RangeChance)
		eve.DogmaEffectAddDisallowAutoRepeat(builder, entry.DisallowAutoRepeat)
		eve.DogmaEffectAddDischargeAttributeId(builder, entry.DischargeAttributeID)
		eve.DogmaEffectAddDurationAttributeId(builder, entry.DurationAttributeID)
		eve.DogmaEffectAddFalloffAttributeId(builder, entry.FalloffAttributeID)
		eve.DogmaEffectAddFittingUsageChanceAttributeId(builder, entry.FittingUsageChanceAttributeID)
		eve.DogmaEffectAddRangeAttributeId(builder, entry.RangeAttributeID)
		eve.DogmaEffectAddResistanceAttributeId(builder, entry.ResistanceAttributeID)
		eve.DogmaEffectAddTrackingSpeedAttributeId(builder, entry.TrackingSpeedAttributeID)
		eve.DogmaEffectAddModifiers(builder, modifiers)
		eve.DogmaEffectAddIconId(builder, entry.IconID)
		if buffs != 0 {
			eve.DogmaEffectAddBuffs(builder, buffs)
		}
		offsets = append(offsets, eve.DogmaEffectEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.DogmaEffectKeyCompare)
}

func writeDbuffCollections(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.DbuffCollections))

	for _, key := range sortedKeys(data.DbuffCollections) {
		entry := data.DbuffCollections[key]
		displayName := builder.CreateString(entry.DisplayName.En)

		eve.DbuffCollectionStartModifiersVector(builder, len(entry.Modifiers))
		for i := len(entry.Modifiers) - 1; i >= 0; i-- {
			modifier := entry.Modifiers[i]
			eve.CreateDbuffModifier(builder,
				modifier.Func,
				modifier.ModifiedAttributeID,
				modifier.GroupID,
				modifier.SkillTypeID,
			)
		}
		modifiers := builder.EndVector(len(entry.Modifiers))

		eve.DbuffCollectionStart(builder)
		eve.DbuffCollectionAddId(builder, entry.Key)
		eve.DbuffCollectionAddDisplayName(builder, displayName)
		eve.DbuffCollectionAddAggregateMode(builder, entry.AggregateMode)
		eve.DbuffCollectionAddOperation(builder, entry.Operation)
		eve.DbuffCollectionAddDisplay(builder, entry.Display)
		eve.DbuffCollectionAddModifiers(builder, modifiers)
		offsets = append(offsets, eve.DbuffCollectionEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.DbuffCollectionKeyCompare)
}

func writeMutaplasmids(builder *flatbuffers.Builder, data *sde.Data) flatbuffers.UOffsetT {
	offsets := make([]flatbuffers.UOffsetT, 0, len(data.Mutaplasmids))

	for _, key := range sortedKeys(data.Mutaplasmids) {
		entry := data.Mutaplasmids[key]

		mappingOffsets := make([]flatbuffers.UOffsetT, len(entry.Mappings))
		for i, mapping := range entry.Mappings {
			applicable := slices.Sorted(slices.Values(mapping.ApplicableTypes))
			eve.MutaplasmidMappingStartApplicableTypeIdsVector(builder, len(applicable))
			for j := len(applicable) - 1; j >= 0; j-- {
				builder.PrependInt32(applicable[j])
			}
			applicableTypeIDs := builder.EndVector(len(applicable))

			eve.MutaplasmidMappingStart(builder)
			eve.MutaplasmidMappingAddApplicableTypeIds(builder, applicableTypeIDs)
			eve.MutaplasmidMappingAddResultingTypeId(builder, mapping.ResultingType)
			mappingOffsets[i] = eve.MutaplasmidMappingEnd(builder)
		}

		eve.MutaplasmidStartMappingsVector(builder, len(mappingOffsets))
		for i := len(mappingOffsets) - 1; i >= 0; i-- {
			builder.PrependUOffsetT(mappingOffsets[i])
		}
		mappings := builder.EndVector(len(mappingOffsets))

		eve.MutaplasmidStartAttributesVector(builder, len(entry.Attributes))
		for i := len(entry.Attributes) - 1; i >= 0; i-- {
			attribute := entry.Attributes[i]
			eve.CreateMutaplasmidAttribute(builder, attribute.AttributeID, float32(attribute.Min), float32(attribute.Max))
		}
		attributes := builder.EndVector(len(entry.Attributes))

		eve.MutaplasmidStart(builder)
		eve.MutaplasmidAddId(builder, entry.Key)
		eve.MutaplasmidAddAttributes(builder, attributes)
		eve.MutaplasmidAddMappings(builder, mappings)
		offsets = append(offsets, eve.MutaplasmidEnd(builder))
	}

	return builder.CreateVectorOfSortedTables(offsets, eve.MutaplasmidKeyCompare)
}
