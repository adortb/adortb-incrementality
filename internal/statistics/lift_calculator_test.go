package statistics

import (
	"math"
	"testing"
)

func TestCalculator_Compute_BasicLift(t *testing.T) {
	c := NewCalculator()
	// treatment: 1000 人中 100 转化 (10%)
	// control:   1000 人中 80 转化 (8%)
	// relative lift = (0.10 - 0.08) / 0.08 = 0.25
	res, err := c.Compute(1000, 100, 1000, 80, 0)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(res.TreatmentRate-0.10) > 1e-9 {
		t.Errorf("TreatmentRate = %f, want 0.10", res.TreatmentRate)
	}
	if math.Abs(res.ControlRate-0.08) > 1e-9 {
		t.Errorf("ControlRate = %f, want 0.08", res.ControlRate)
	}
	if math.Abs(res.RelativeLift-0.25) > 1e-6 {
		t.Errorf("RelativeLift = %f, want 0.25", res.RelativeLift)
	}
	if math.Abs(res.AbsoluteLift-0.02) > 1e-9 {
		t.Errorf("AbsoluteLift = %f, want 0.02", res.AbsoluteLift)
	}
	if math.Abs(res.IncrementalConv-20) > 1e-6 {
		t.Errorf("IncrementalConv = %f, want 20", res.IncrementalConv)
	}
}

func TestCalculator_Compute_ZeroControlRate(t *testing.T) {
	c := NewCalculator()
	res, err := c.Compute(1000, 50, 1000, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.RelativeLift != 0 {
		t.Errorf("RelativeLift with zero control rate should be 0, got %f", res.RelativeLift)
	}
}

func TestCalculator_Compute_CIContainsLift(t *testing.T) {
	c := NewCalculator()
	res, err := c.Compute(10000, 1000, 10000, 800, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.LiftCILower > res.RelativeLift || res.LiftCIUpper < res.RelativeLift {
		t.Errorf("CI [%f, %f] does not contain RelativeLift %f",
			res.LiftCILower, res.LiftCIUpper, res.RelativeLift)
	}
}

func TestCalculator_Compute_InvalidInputs(t *testing.T) {
	c := NewCalculator()
	if _, err := c.Compute(0, 0, 1000, 80, 0); err == nil {
		t.Error("expected error for zero treatmentN")
	}
	if _, err := c.Compute(1000, 100, 0, 0, 0); err == nil {
		t.Error("expected error for zero controlN")
	}
}

func TestCalculator_Compute_CPIncremental(t *testing.T) {
	c := NewCalculator()
	// spend=200, incremental_conv=20 → CPI=10
	res, err := c.Compute(1000, 100, 1000, 80, 200)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.CPIncremental-10) > 1e-6 {
		t.Errorf("CPIncremental = %f, want 10", res.CPIncremental)
	}
}
