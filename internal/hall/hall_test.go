package hall

import (
	"math"
	"testing"

	"hall-vh/internal/material"
)

func baseSample() Sample {
	return Sample{
		Name:      "test",
		Current:   0.010,
		Field:     0.5,
		Thickness: 5e-4,
		Density:   1e21,
		Type:      material.ElectronCarrier,
	}
}

func TestHallVoltageKnownCase(t *testing.T) {
	s := baseSample()
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage error = %v; want nil", err)
	}
	want := s.Current * s.Field / (s.Density * s.Charge() * s.Thickness)
	if math.Abs(vh-want) > 1e-12 {
		t.Errorf("Voltage = %v; want %v", vh, want)
	}
	if vh >= 0 {
		t.Errorf("n-type Voltage = %v; want negative (electrons give VH < 0)", vh)
	}
}

func TestHallCoefficientKnownCase(t *testing.T) {
	s := baseSample()
	rh, err := Coefficient(s)
	if err != nil {
		t.Fatalf("Coefficient error = %v; want nil", err)
	}
	want := 1 / (s.Charge() * s.Density)
	if math.Abs(rh-want) > 1e-12 {
		t.Errorf("Coefficient = %v; want %v", rh, want)
	}
	if rh >= 0 {
		t.Errorf("n-type Coefficient = %v; want negative", rh)
	}
}

func TestReverseFieldSign(t *testing.T) {
	s := baseSample()
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage error = %v; want nil", err)
	}
	flipped := s.CopyWith(-1, -s.Field, -1, -1, "")
	vh2, err := Voltage(flipped)
	if err != nil {
		t.Fatalf("Voltage(flipped) error = %v; want nil", err)
	}
	if vh2 != -vh {
		t.Errorf("reversed field VH = %v; want %v", vh2, -vh)
	}
}

func TestDoubleCurrentDoubleVoltage(t *testing.T) {
	s := baseSample()
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage error = %v; want nil", err)
	}
	doubled := s.CopyWith(2*s.Current, -1, -1, -1, "")
	vh2, err := Voltage(doubled)
	if err != nil {
		t.Fatalf("Voltage(2I) error = %v; want nil", err)
	}
	if vh2 != 2*vh {
		t.Errorf("doubled current VH = %v; want %v", vh2, 2*vh)
	}
}

func TestDoubleThicknessHalfVoltage(t *testing.T) {
	s := baseSample()
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage error = %v; want nil", err)
	}
	thick := s.CopyWith(-1, -1, 2*s.Thickness, -1, "")
	vh2, err := Voltage(thick)
	if err != nil {
		t.Fatalf("Voltage(2t) error = %v; want nil", err)
	}
	if vh2 != vh/2 {
		t.Errorf("doubled thickness VH = %v; want %v", vh2, vh/2)
	}
}

func TestZeroFieldZeroVoltage(t *testing.T) {
	s := baseSample().CopyWith(-1, 0, -1, -1, "")
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage(B=0) error = %v; want nil", err)
	}
	if vh != 0 {
		t.Errorf("VH(B=0) = %v; want 0", vh)
	}
}

func TestZeroCurrentZeroVoltage(t *testing.T) {
	s := baseSample().CopyWith(0, -1, -1, -1, "")
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage(I=0) error = %v; want nil", err)
	}
	if vh != 0 {
		t.Errorf("VH(I=0) = %v; want 0", vh)
	}
}

func TestCarrierSignFlip(t *testing.T) {
	n := baseSample()
	vhn, err := Voltage(n)
	if err != nil {
		t.Fatalf("Voltage(n) error = %v; want nil", err)
	}
	p := n.CopyWith(-1, -1, -1, -1, material.HoleCarrier)
	vhp, err := Voltage(p)
	if err != nil {
		t.Fatalf("Voltage(p) error = %v; want nil", err)
	}
	if vhp != -vhn {
		t.Errorf("p-type VH = %v; want %v (n and p differ only in sign)", vhp, -vhn)
	}
	if rhn, _ := Coefficient(n); rhn >= 0 {
		t.Errorf("n-type RH = %v; want negative", rhn)
	}
	if rhp, _ := Coefficient(p); rhp <= 0 {
		t.Errorf("p-type RH = %v; want positive", rhp)
	}
}

func TestCoefficientFormAgreement(t *testing.T) {
	s := baseSample()
	vh, err := Voltage(s)
	if err != nil {
		t.Fatalf("Voltage error = %v; want nil", err)
	}
	vh2, err := VoltageByCoefficient(s)
	if err != nil {
		t.Fatalf("VoltageByCoefficient error = %v; want nil", err)
	}
	if math.Abs(vh2-vh) > 1e-9 {
		t.Errorf("RH*I*B/t = %v; want %v", vh2, vh)
	}
}

func TestHallMobility(t *testing.T) {
	s := baseSample()
	s.Conductivity = 1e4
	s.HasCond = true
	mu, err := Mobility(s)
	if err != nil {
		t.Fatalf("Mobility error = %v; want nil", err)
	}
	rh, _ := Coefficient(s)
	want := math.Abs(rh) * s.Conductivity
	if math.Abs(mu-want) > 1e-12 {
		t.Errorf("Mobility = %v; want %v", mu, want)
	}
	if mu < 0 {
		t.Errorf("Mobility = %v; want non-negative", mu)
	}
}

func TestMobilityRequiresConductivity(t *testing.T) {
	s := baseSample()
	if _, err := Mobility(s); err != ErrConductivityRequired {
		t.Errorf("Mobility without conductivity error = %v; want ErrConductivityRequired", err)
	}
}

func TestTransverseField(t *testing.T) {
	s := baseSample()
	s.Width = 2e-3
	s.HasWidth = true
	ef, err := TransverseField(s)
	if err != nil {
		t.Fatalf("TransverseField error = %v; want nil", err)
	}
	vh, _ := Voltage(s)
	want := vh / s.Width
	if math.Abs(ef-want) > 1e-12 {
		t.Errorf("TransverseField = %v; want %v", ef, want)
	}
}

func TestTransverseFieldRequiresWidth(t *testing.T) {
	s := baseSample()
	if _, err := TransverseField(s); err != ErrWidthRequired {
		t.Errorf("TransverseField without width error = %v; want ErrWidthRequired", err)
	}
}

func TestValidateRejectsBadSamples(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Sample)
	}{
		{"zero thickness", func(s *Sample) { s.Thickness = 0 }},
		{"negative thickness", func(s *Sample) { s.Thickness = -1e-3 }},
		{"zero density", func(s *Sample) { s.Density = 0 }},
		{"negative density", func(s *Sample) { s.Density = -1e20 }},
		{"nan density", func(s *Sample) { s.Density = math.NaN() }},
		{"invalid type", func(s *Sample) { s.Type = "x" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := baseSample()
			c.mut(&s)
			if err := s.Validate(); err == nil {
				t.Errorf("Validate = nil error; want an error")
			}
			if _, err := Voltage(s); err == nil {
				t.Errorf("Voltage = nil error on invalid sample; want an error")
			}
		})
	}
}

func TestCoefficientInputConsistency(t *testing.T) {
	s := baseSample()
	rh, _ := Coefficient(s)
	s.RHSource = rh
	s.HasRH = true
	if err := s.Validate(); err != nil {
		t.Errorf("consistent RH+density Validate error = %v; want nil", err)
	}
	bad := s
	bad.RHSource = -rh
	if err := bad.Validate(); err == nil {
		t.Errorf("inconsistent RH+density Validate = nil error; want an error")
	}
}

func TestVerifySampleAllPass(t *testing.T) {
	s := baseSample()
	rep, err := VerifySample(s)
	if err != nil {
		t.Fatalf("VerifySample error = %v; want nil", err)
	}
	if !rep.AllPass() {
		t.Errorf("cross rules failed: %v", rep.FailedNames())
	}
	if rep.Passed() != len(CrossRules) {
		t.Errorf("passed = %d; want %d", rep.Passed(), len(CrossRules))
	}
}

func TestVerifySampleEdgeVoltage(t *testing.T) {
	s := baseSample().CopyWith(-1, 0, -1, -1, "")
	rep, err := VerifySample(s)
	if err != nil {
		t.Fatalf("VerifySample(B=0) error = %v; want nil", err)
	}
	if !rep.AllPass() {
		t.Errorf("cross rules on B=0 sample failed: %v", rep.FailedNames())
	}
	if rep.BaseVoltage != 0 {
		t.Errorf("base VH = %v; want 0", rep.BaseVoltage)
	}
}

func TestFieldDirectionSign(t *testing.T) {
	if got, want := EquilibriumField(material.ElectronCarrier), -DeflectionSign(material.ElectronCarrier); got != want {
		t.Errorf("electron equilibrium field sign = %v; want %v", got, want)
	}
}
