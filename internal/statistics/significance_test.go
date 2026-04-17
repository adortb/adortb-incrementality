package statistics

import (
	"math"
	"testing"
)

func TestTester_TwoProportionZTest_Significant(t *testing.T) {
	tester := NewTester()
	// 大样本，明显差异 → 显著
	res, err := tester.TwoProportionZTest(10000, 1200, 10000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsSignificant {
		t.Errorf("expected significant result, p_value=%f", res.PValue)
	}
	if res.PValue >= 0.05 {
		t.Errorf("p_value = %f, expected < 0.05", res.PValue)
	}
}

func TestTester_TwoProportionZTest_NotSignificant(t *testing.T) {
	tester := NewTester()
	// 小样本，微小差异 → 不显著
	res, err := tester.TwoProportionZTest(100, 11, 100, 10)
	if err != nil {
		t.Fatal(err)
	}
	if res.IsSignificant {
		t.Errorf("expected not significant, p_value=%f", res.PValue)
	}
}

func TestTester_TwoProportionZTest_EqualRates(t *testing.T) {
	tester := NewTester()
	res, err := tester.TwoProportionZTest(1000, 100, 1000, 100)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.ZStat) > 1e-9 {
		t.Errorf("z-stat for equal rates should be 0, got %f", res.ZStat)
	}
	if res.IsSignificant {
		t.Error("equal rates should not be significant")
	}
}

func TestTester_TwoProportionZTest_InvalidInputs(t *testing.T) {
	tester := NewTester()
	if _, err := tester.TwoProportionZTest(0, 0, 1000, 100); err == nil {
		t.Error("expected error for zero tN")
	}
}
