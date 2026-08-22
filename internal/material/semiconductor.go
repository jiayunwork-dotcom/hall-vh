package material

import (
	"fmt"
	"sort"
	"strings"
)

// Semiconductor describes the typical doping range of a common
// semiconductor material. The ranges are order-of-magnitude guidance
// used by the plausibility check; they are not a hard gate because real
// samples can be doped outside the textbook window.
type Semiconductor struct {
	Name        string
	Type        CarrierType
	DensityMin  float64 // m^-3
	DensityMax  float64 // m^-3
	MobilityRef float64 // m^2/(V*s) order of magnitude
}

// ReferenceMaterials is the built-in table of common semiconductors.
// Entries carry the majority carrier so a sample whose material name
// implies a type conflicting with its declared type can be flagged.
var ReferenceMaterials = []Semiconductor{
	{
		Name:        "n-GaAs",
		Type:        ElectronCarrier,
		DensityMin:  1e20,
		DensityMax:  1e25,
		MobilityRef: 0.85,
	},
	{
		Name:        "p-GaAs",
		Type:        HoleCarrier,
		DensityMin:  1e20,
		DensityMax:  1e25,
		MobilityRef: 0.04,
	},
	{
		Name:        "n-Si",
		Type:        ElectronCarrier,
		DensityMin:  1e19,
		DensityMax:  1e26,
		MobilityRef: 0.14,
	},
	{
		Name:        "p-Si",
		Type:        HoleCarrier,
		DensityMin:  1e19,
		DensityMax:  1e26,
		MobilityRef: 0.045,
	},
	{
		Name:        "n-Ge",
		Type:        ElectronCarrier,
		DensityMin:  1e19,
		DensityMax:  1e25,
		MobilityRef: 0.39,
	},
	{
		Name:        "p-Ge",
		Type:        HoleCarrier,
		DensityMin:  1e19,
		DensityMax:  1e25,
		MobilityRef: 0.19,
	},
}

// LookupMaterial finds a reference entry by its exact material name
// (case insensitive). Unknown names return false so the caller can
// decide whether a warning is appropriate.
func LookupMaterial(name string) (Semiconductor, bool) {
	for _, m := range ReferenceMaterials {
		if strings.EqualFold(m.Name, name) {
			return m, true
		}
	}
	return Semiconductor{}, false
}

// MaterialNames lists every known material for help text.
func MaterialNames() string {
	names := make([]string, 0, len(ReferenceMaterials))
	for _, m := range ReferenceMaterials {
		names = append(names, m.Name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// DensityInRange reports whether n lies inside the typical window of
// the reference material.
func (s Semiconductor) DensityInRange(n float64) bool {
	return n >= s.DensityMin && n <= s.DensityMax
}

// TypeConflict reports whether the reference entry for the material has
// a majority carrier different from the declared type. A conflict is
// worth a warning because n-GaAs declared as "p" is almost certainly a
// field mix-up.
func (s Semiconductor) TypeConflict(t CarrierType) bool {
	return s.Type != t
}

// PlausibilityNote inspects a (material, type, density) triple and
// returns a human readable warning, or an empty string when everything
// looks ordinary. It never rejects the input; it only reports what a
// textbook reference would find surprising.
func PlausibilityNote(materialName string, t CarrierType, n float64) string {
	if materialName == "" {
		return ""
	}
	m, ok := LookupMaterial(materialName)
	if !ok {
		return fmt.Sprintf("unknown material %q (known: %s)", materialName, MaterialNames())
	}
	if m.TypeConflict(t) {
		return fmt.Sprintf("material %s is normally %s but the sample declares %s",
			m.Name, m.Type.ShortName(), t.ShortName())
	}
	if !m.DensityInRange(n) {
		return fmt.Sprintf("density %.3g m^-3 is outside the typical %.0e..%.0e m^-3 window for %s",
			n, m.DensityMin, m.DensityMax, m.Name)
	}
	return ""
}
