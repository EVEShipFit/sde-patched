package fbs

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"github.com/EVEShipFit/sde-patched/internal/fbs/eve"
	"github.com/EVEShipFit/sde-patched/internal/sde"
)

// sdeDecimal recovers the decimal f64 value a dogma-engine reconstructs from a
// float32 stored in sde.dat, matching Rust's format!("{v:e}").parse::<f64>().
func sdeDecimal(v float32) float64 {
	f := float64(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return f
	}
	if math.Abs(f) <= 16777216 && math.Trunc(f) == f {
		return f
	}

	s := strconv.FormatFloat(f, 'e', -1, 32)
	parsed, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return f
	}

	// Go's strconv uses Ryū (round-half-to-even on exact decimal midpoints),
	// while Rust's format!("{v:e}") breaks exact midpoints away from zero.
	// When float64(v) is the exact midpoint between Go's even shortest decimal
	// and the adjacent decimal away from zero (and the latter also round-trips
	// back to v), return the away-from-zero value to match Rust exactly.
	if math.Abs(parsed) < math.Abs(f) {
		if alt, mid, ok := tieCandidates(s); ok {
			if altVal, err := strconv.ParseFloat(alt, 64); err == nil && float32(altVal) == v {
				var midRat, fRat big.Rat
				if _, ok := midRat.SetString(mid); ok && fRat.SetFloat64(f) != nil && midRat.Cmp(&fRat) == 0 {
					return altVal
				}
			}
		}
	}

	return parsed
}

// tieCandidates, given a Go shortest 'e' decimal whose last mantissa digit is
// even, returns the adjacent decimal one ULP away from zero and the exact
// decimal midpoint between the two.
func tieCandidates(s string) (alt, mid string, ok bool) {
	eIdx := strings.IndexByte(s, 'e')
	if eIdx < 1 {
		return "", "", false
	}
	mant := s[:eIdx]
	exp := s[eIdx:]
	last := mant[len(mant)-1]
	if last < '0' || last > '9' || (last-'0')%2 != 0 {
		return "", "", false
	}
	altBytes := []byte(mant)
	altBytes[len(altBytes)-1] = last + 1
	alt = string(altBytes) + exp
	if strings.ContainsRune(mant, '.') {
		mid = mant + "5" + exp
	} else {
		mid = mant + ".5" + exp
	}
	return alt, mid, true
}

// needsPrecise reports whether raw loses precision when round-tripped through
// float32 and reconstructed via sdeDecimal.
func needsPrecise(raw float64) bool {
	if math.IsNaN(raw) {
		return false
	}
	return sdeDecimal(float32(raw)) != raw
}

// lookupPreciseAttribute binary-searches a type's sorted
// dogma_attributes_precise vector for attributeID.
func lookupPreciseAttribute(entry *eve.Type, attributeID int32) (float64, bool) {
	n := entry.DogmaAttributesPreciseLength()
	if n == 0 {
		return 0, false
	}
	var item eve.TypeDogmaAttributePrecise
	idx := sort.Search(n, func(i int) bool {
		entry.DogmaAttributesPrecise(&item, i)
		return item.AttributeId() >= attributeID
	})
	if idx < n {
		entry.DogmaAttributesPrecise(&item, idx)
		if item.AttributeId() == attributeID {
			return item.Value(), true
		}
	}
	return 0, false
}

// VerifyPrecision checks that every type property, type dogma attribute, and
// dogma attribute default value in raw recovers its exact float64 value from
// data when reading the *_precise override and falling back to sdeDecimal(f32).
func VerifyPrecision(data *sde.Data, raw []byte) error {
	if !eve.SdeBufferHasIdentifier(raw) {
		return fmt.Errorf("missing ESF1 file identifier")
	}
	root := eve.GetRootAsSde(raw, 0)

	var fbType eve.Type
	var fbAttr eve.TypeDogmaAttribute
	var fbPrecise eve.TypeDogmaAttributePrecise

	for _, key := range sortedKeys(data.Types) {
		src := data.Types[key]
		if !root.TypesByKey(&fbType, key) {
			return fmt.Errorf("type %d missing from flatbuffer", key)
		}

		// Verify dogma_attributes_precise is strictly sorted by attribute_id.
		preciseLen := fbType.DogmaAttributesPreciseLength()
		for i := 1; i < preciseLen; i++ {
			fbType.DogmaAttributesPrecise(&fbPrecise, i-1)
			prev := fbPrecise.AttributeId()
			fbType.DogmaAttributesPrecise(&fbPrecise, i)
			if fbPrecise.AttributeId() <= prev {
				return fmt.Errorf("type %d dogma_attributes_precise not sorted at %d (%d <= %d)", key, i, fbPrecise.AttributeId(), prev)
			}
		}

		// Verify every dogma attribute recovers the exact raw float64 value.
		if fbType.DogmaAttributesLength() != len(src.DogmaAttributes) {
			return fmt.Errorf("type %d dogma_attributes length = %d, want %d", key, fbType.DogmaAttributesLength(), len(src.DogmaAttributes))
		}
		expectedPrecise := 0
		for i, want := range src.DogmaAttributes {
			if !fbType.DogmaAttributes(&fbAttr, i) {
				return fmt.Errorf("type %d dogma_attributes[%d] missing", key, i)
			}
			if fbAttr.AttributeId() != want.AttributeID {
				return fmt.Errorf("type %d dogma_attributes[%d] id = %d, want %d", key, i, fbAttr.AttributeId(), want.AttributeID)
			}
			got := sdeDecimal(fbAttr.Value())
			if override, ok := lookupPreciseAttribute(&fbType, want.AttributeID); ok {
				got = override
			}
			if !sameFloat64(got, want.Value) {
				return fmt.Errorf("type %d attr %d: got %.17g, want %.17g", key, want.AttributeID, got, want.Value)
			}
			if needsPrecise(want.Value) {
				expectedPrecise++
			}
		}
		if preciseLen != expectedPrecise {
			return fmt.Errorf("type %d dogma_attributes_precise length = %d, want %d", key, preciseLen, expectedPrecise)
		}

		// Verify optional type properties.
		if err := verifyOptProp(key, "capacity", src.Capacity, fbType.Capacity(), fbType.CapacityPrecise()); err != nil {
			return err
		}
		if err := verifyOptProp(key, "mass", src.Mass, fbType.Mass(), fbType.MassPrecise()); err != nil {
			return err
		}
		if err := verifyOptProp(key, "radius", src.Radius, fbType.Radius(), fbType.RadiusPrecise()); err != nil {
			return err
		}
		if err := verifyOptProp(key, "volume", src.Volume, fbType.Volume(), fbType.VolumePrecise()); err != nil {
			return err
		}
	}

	var fbDogmaAttr eve.DogmaAttribute
	for _, key := range sortedKeys(data.DogmaAttributes) {
		src := data.DogmaAttributes[key]
		if !root.DogmaAttributesByKey(&fbDogmaAttr, key) {
			return fmt.Errorf("dogma attribute %d missing from flatbuffer", key)
		}
		got := sdeDecimal(fbDogmaAttr.DefaultValue())
		if override := fbDogmaAttr.DefaultValuePrecise(); override != nil {
			got = *override
			if !needsPrecise(src.DefaultValue) {
				return fmt.Errorf("dogma attribute %d has unnecessary default_value_precise override", key)
			}
		}
		if !sameFloat64(got, src.DefaultValue) {
			return fmt.Errorf("dogma attribute %d default_value: got %.17g, want %.17g", key, got, src.DefaultValue)
		}
	}

	return nil
}

func verifyOptProp(typeID int32, name string, src *float64, fbVal *float32, fbPrecise *float64) error {
	if src == nil {
		if fbVal != nil || fbPrecise != nil {
			return fmt.Errorf("type %d %s: expected absent, got f32=%v f64=%v", typeID, name, fbVal, fbPrecise)
		}
		return nil
	}
	if fbVal == nil {
		return fmt.Errorf("type %d %s: missing float32 value", typeID, name)
	}
	got := sdeDecimal(*fbVal)
	if fbPrecise != nil {
		got = *fbPrecise
		if !needsPrecise(*src) {
			return fmt.Errorf("type %d %s: unnecessary *_precise override", typeID, name)
		}
	}
	if !sameFloat64(got, *src) {
		return fmt.Errorf("type %d %s: got %.17g, want %.17g", typeID, name, got, *src)
	}
	return nil
}

func sameFloat64(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return a == b
}
