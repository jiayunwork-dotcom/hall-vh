package cli

import (
	"bytes"
	"strings"
	"testing"

	"hall-vh/internal/hall"
	"hall-vh/internal/material"
)

const nGaasJSON = `{
  "name": "n-GaAs Hall bar",
  "material": "n-GaAs",
  "current": 0.010,
  "field": 0.500,
  "thickness": 5e-4,
  "density": 1e21,
  "type": "n",
  "width": 2e-3,
  "conductivity": 1e4
}`

func TestParseSampleNGAAS(t *testing.T) {
	lf, err := parseSample(strings.NewReader(nGaasJSON), "mem")
	if err != nil {
		t.Fatalf("parseSample error = %v; want nil", err)
	}
	if lf.Sample.Type != material.ElectronCarrier {
		t.Errorf("type = %q; want %q", lf.Sample.Type, material.ElectronCarrier)
	}
	if lf.Sample.Current != 0.010 {
		t.Errorf("current = %v; want 0.010", lf.Sample.Current)
	}
	if lf.Sample.Density != 1e21 {
		t.Errorf("density = %v; want 1e21", lf.Sample.Density)
	}
	if !lf.Sample.HasWidth || lf.Sample.Width != 2e-3 {
		t.Errorf("width = %v (HasWidth %v); want 2e-3", lf.Sample.Width, lf.Sample.HasWidth)
	}
	if !lf.Sample.HasCond {
		t.Errorf("HasCond = false; want true")
	}
}

func TestLoadExampleFile(t *testing.T) {
	lf, err := LoadSample("../../example/n-gaas.json")
	if err != nil {
		t.Fatalf("LoadSample(example/n-gaas.json) error = %v; want nil", err)
	}
	if lf.Sample.Type != material.ElectronCarrier {
		t.Errorf("type = %q; want n", lf.Sample.Type)
	}
	if lf.Sample.Density != 1e21 {
		t.Errorf("density = %v; want 1e21", lf.Sample.Density)
	}
}

func TestRunVoltageOutput(t *testing.T) {
	lf, err := LoadSample("../../example/n-gaas.json")
	if err != nil {
		t.Fatalf("LoadSample error = %v; want nil", err)
	}
	if err := validateLoaded(&lf); err != nil {
		t.Fatalf("validateLoaded error = %v; want nil", err)
	}
	vh, err := hall.Voltage(lf.Sample)
	if err != nil {
		t.Fatalf("Voltage error = %v; want nil", err)
	}
	rh, err := hall.Coefficient(lf.Sample)
	if err != nil {
		t.Fatalf("Coefficient error = %v; want nil", err)
	}
	text := RenderVoltage(lf, vh, rh)
	for _, want := range []string{"Hall voltage VH", "Hall coefficient RH", "electron (n-type)", "-62.4 mV"} {
		if !strings.Contains(text, want) {
			t.Errorf("voltage report missing %q\nreport:\n%s", want, text)
		}
	}
}

func TestVoltageCommandRuns(t *testing.T) {
	var buf bytes.Buffer
	if err := RunVoltage(&buf, []string{"../../example/n-gaas.json"}); err != nil {
		t.Fatalf("RunVoltage error = %v; want nil", err)
	}
	if !strings.Contains(buf.String(), "Hall voltage VH") {
		t.Errorf("RunVoltage output missing VH line:\n%s", buf.String())
	}
}

func TestRejectUnknownField(t *testing.T) {
	bad := strings.Replace(nGaasJSON, `"type": "n"`, `"typ": "n"`, 1)
	if _, err := parseSample(strings.NewReader(bad), "mem"); err == nil {
		t.Errorf("parseSample with unknown field = nil error; want an error")
	}
}

func TestRejectMissingFieldB(t *testing.T) {
	bad := strings.Replace(nGaasJSON, `"field": 0.500,`, "", 1)
	if _, err := parseSample(strings.NewReader(bad), "mem"); err == nil {
		t.Errorf("parseSample without field = nil error; want an error")
	}
}

func TestRejectMissingDensityAndRH(t *testing.T) {
	bad := strings.Replace(nGaasJSON, `"density": 1e21,`, "", 1)
	if _, err := parseSample(strings.NewReader(bad), "mem"); err == nil {
		t.Errorf("parseSample without density and RH = nil error; want an error")
	}
}

func TestRejectBadCarrierType(t *testing.T) {
	bad := strings.Replace(nGaasJSON, `"type": "n"`, `"type": "electron"`, 1)
	if _, err := parseSample(strings.NewReader(bad), "mem"); err == nil {
		t.Errorf("parseSample with invalid type = nil error; want an error")
	}
}

func TestRejectZeroThickness(t *testing.T) {
	bad := strings.Replace(nGaasJSON, `"thickness": 5e-4`, `"thickness": 0`, 1)
	lf, err := parseSample(strings.NewReader(bad), "mem")
	if err != nil {
		t.Fatalf("parseSample error = %v; want nil", err)
	}
	if err := validateLoaded(&lf); err == nil {
		t.Errorf("validateLoaded with t=0 = nil error; want an error")
	}
}

func TestRejectNegativeDensity(t *testing.T) {
	bad := strings.Replace(nGaasJSON, `"density": 1e21`, `"density": -1e21`, 1)
	lf, err := parseSample(strings.NewReader(bad), "mem")
	if err != nil {
		t.Fatalf("parseSample error = %v; want nil", err)
	}
	if err := validateLoaded(&lf); err == nil {
		t.Errorf("validateLoaded with n<0 = nil error; want an error")
	}
}

func TestCoefficientInputPath(t *testing.T) {
	byRH := strings.Replace(nGaasJSON, `"density": 1e21,`, `"hall_coefficient": -6.24e-3,`, 1)
	lf, err := parseSample(strings.NewReader(byRH), "mem")
	if err != nil {
		t.Fatalf("parseSample with RH error = %v; want nil", err)
	}
	if err := validateLoaded(&lf); err != nil {
		t.Fatalf("validateLoaded with RH error = %v; want nil", err)
	}
	vh, err := hall.Voltage(lf.Sample)
	if err != nil {
		t.Fatalf("Voltage with RH error = %v; want nil", err)
	}
	if vh >= 0 {
		t.Errorf("VH from RH input = %v; want negative for n-type", vh)
	}
}

func TestRunFieldAndMobility(t *testing.T) {
	var buf bytes.Buffer
	if err := RunField(&buf, []string{"../../example/n-gaas.json"}); err != nil {
		t.Fatalf("RunField error = %v; want nil", err)
	}
	if !strings.Contains(buf.String(), "EH") {
		t.Errorf("RunField output missing EH:\n%s", buf.String())
	}
	buf.Reset()
	if err := RunMobility(&buf, []string{"../../example/n-gaas.json"}); err != nil {
		t.Fatalf("RunMobility error = %v; want nil", err)
	}
	if !strings.Contains(buf.String(), "mu") {
		t.Errorf("RunMobility output missing mu:\n%s", buf.String())
	}
}

func TestChecksCommandPasses(t *testing.T) {
	var buf bytes.Buffer
	if err := RunChecks(&buf, []string{"../../example/n-gaas.json"}); err != nil {
		t.Fatalf("RunChecks error = %v; want nil", err)
	}
	if !strings.Contains(buf.String(), "7/7") {
		t.Errorf("checks output missing 7/7 tally:\n%s", buf.String())
	}
}

func TestRunVoltageBadArgs(t *testing.T) {
	var buf bytes.Buffer
	if err := RunVoltage(&buf, nil); err == nil {
		t.Errorf("RunVoltage with no args = nil error; want an error")
	}
	if err := RunVoltage(&buf, []string{"a.json", "b.json"}); err == nil {
		t.Errorf("RunVoltage with two args = nil error; want an error")
	}
}
