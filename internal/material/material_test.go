package material

import (
	"math"
	"testing"
)

func TestParseCarrierType(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    CarrierType
		wantErr bool
	}{
		{"electron lowercase", "n", ElectronCarrier, false},
		{"hole lowercase", "p", HoleCarrier, false},
		{"electron uppercase", "N", ElectronCarrier, false},
		{"hole uppercase", "P", HoleCarrier, false},
		{"word not a letter", "electron", "", true},
		{"empty string", "", "", true},
		{"two letters", "np", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseCarrierType(c.in)
			if c.wantErr {
				if err == nil {
					t.Errorf("ParseCarrierType(%q) = %q, nil error; want an error", c.in, got)
				}
				return
			}
			if err != nil {
				t.Errorf("ParseCarrierType(%q) error = %v; want nil", c.in, err)
			}
			if got != c.want {
				t.Errorf("ParseCarrierType(%q) = %q; want %q", c.in, got, c.want)
			}
		})
	}
}

func TestCarrierSignConsistency(t *testing.T) {
	if got, want := ElectronCarrier.Sign(), -1.0; got != want {
		t.Errorf("electron Sign() = %v; want %v (electrons must carry negative charge)", got, want)
	}
	if got, want := HoleCarrier.Sign(), 1.0; got != want {
		t.Errorf("hole Sign() = %v; want %v (holes must carry positive charge)", got, want)
	}
	if ElectronCarrier.Opposite() != HoleCarrier {
		t.Errorf("electron Opposite() = %q; want %q", ElectronCarrier.Opposite(), HoleCarrier)
	}
	if HoleCarrier.Opposite() != ElectronCarrier {
		t.Errorf("hole Opposite() = %q; want %q", HoleCarrier.Opposite(), ElectronCarrier)
	}
}

func TestDensityConversions(t *testing.T) {
	if got, want := DensityToCM3(1e21), 1e15; got != want {
		t.Errorf("DensityToCM3(1e21) = %v; want %v", got, want)
	}
	if got, want := DensityFromCM3(1e15), 1e21; got != want {
		t.Errorf("DensityFromCM3(1e15) = %v; want %v", got, want)
	}
}

func TestCoefficientDensityRoundTrip(t *testing.T) {
	for _, c := range []CarrierType{ElectronCarrier, HoleCarrier} {
		rh, err := CoefficientFromDensity(1e21, c)
		if err != nil {
			t.Fatalf("CoefficientFromDensity(1e21, %q) error = %v; want nil", c, err)
		}
		n, err := DensityFromCoefficient(rh, c)
		if err != nil {
			t.Fatalf("DensityFromCoefficient(%v, %q) error = %v; want nil", rh, c, err)
		}
		if !ApproximatelyEqual(n, 1e21) {
			t.Errorf("round trip density = %v; want 1e21", n)
		}
	}
}

func TestSignAgrees(t *testing.T) {
	if !SignAgrees(-1e-3, ElectronCarrier) {
		t.Errorf("SignAgrees(-1e-3, n) = false; want true")
	}
	if !SignAgrees(1e-3, HoleCarrier) {
		t.Errorf("SignAgrees(1e-3, p) = false; want true")
	}
	if SignAgrees(1e-3, ElectronCarrier) {
		t.Errorf("SignAgrees(1e-3, n) = true; want false (an n-type sample must have negative RH)")
	}
	if SignAgrees(-1e-3, HoleCarrier) {
		t.Errorf("SignAgrees(-1e-3, p) = true; want false (a p-type sample must have positive RH)")
	}
}

func TestValidateRejectsNonPositive(t *testing.T) {
	checks := []struct {
		name string
		fn   func() error
	}{
		{"zero thickness", func() error { return ValidateThickness(0) }},
		{"negative thickness", func() error { return ValidateThickness(-1e-3) }},
		{"zero density", func() error { return ValidateDensity(0) }},
		{"negative density", func() error { return ValidateDensity(-1e20) }},
		{"zero conductivity", func() error { return ValidateConductivity(0) }},
		{"negative width", func() error { return ValidateWidth(-0.01) }},
		{"zero hall coefficient", func() error { return ValidateCoefficient(0) }},
		{"nan thickness", func() error { return ValidateThickness(math.NaN()) }},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			if err := c.fn(); err == nil {
				t.Errorf("%s: got nil error; want an error", c.name)
			}
		})
	}
}

func TestValidateAcceptsLegitimateValues(t *testing.T) {
	if err := ValidateThickness(5e-4); err != nil {
		t.Errorf("ValidateThickness(5e-4) error = %v; want nil", err)
	}
	if err := ValidateDensity(1e21); err != nil {
		t.Errorf("ValidateDensity(1e21) error = %v; want nil", err)
	}
	if err := ValidateCurrent(-0.01); err != nil {
		t.Errorf("ValidateCurrent(-0.01) error = %v; want nil (reversing the current is legal)", err)
	}
	if err := ValidateField(0); err != nil {
		t.Errorf("ValidateField(0) error = %v; want nil (a zero field gives VH=0)", err)
	}
}

func TestPickPrefix(t *testing.T) {
	cases := []struct {
		in       float64
		want     float64
		wantPref string
	}{
		{6.24e-2, 62.4, "m"},
		{1.5e3, 1.5, "k"},
		{1.2, 1.2, ""},
		{-4.5e-7, -450.0, "n"},
		{0, 0, ""},
	}
	for _, c := range cases {
		got, pref := PickPrefix(c.in)
		if !ApproximatelyEqual(got, c.want) || pref != c.wantPref {
			t.Errorf("PickPrefix(%v) = (%v, %q); want (%v, %q)", c.in, got, pref, c.want, c.wantPref)
		}
	}
}
