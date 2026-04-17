package statistics

import (
	"math"
	"testing"
)

func TestPowerAnalyzer_Compute_RequiredN(t *testing.T) {
	a := NewPowerAnalyzer()
	// 基线 2% 转化率，期望检测 20% 相对提升
	res, err := a.Compute(0.02, 0.20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.RequiredN <= 0 {
		t.Error("RequiredN should be positive")
	}
	// 基线 2%，MDE 20% → 大约需要 10000+ 每组
	if res.RequiredN < 5000 {
		t.Errorf("RequiredN = %d seems too low for baseline=0.02, mde=0.20", res.RequiredN)
	}
}

func TestPowerAnalyzer_Compute_PowerAtRequiredN(t *testing.T) {
	a := NewPowerAnalyzer()
	res, err := a.Compute(0.05, 0.10, 0)
	if err != nil {
		t.Fatal(err)
	}
	// 使用推荐的样本量时，功效应达到 ~80%
	res2, _ := a.Compute(0.05, 0.10, res.RequiredN)
	if res2.Power < 0.75 {
		t.Errorf("power at requiredN = %.4f, expected >= 0.75", res2.Power)
	}
}

func TestPowerAnalyzer_Compute_InvalidInputs(t *testing.T) {
	a := NewPowerAnalyzer()
	if _, err := a.Compute(0, 0.10, 0); err == nil {
		t.Error("expected error for zero baseline rate")
	}
	if _, err := a.Compute(1.5, 0.10, 0); err == nil {
		t.Error("expected error for baseline > 1")
	}
	if _, err := a.Compute(0.05, 0, 0); err == nil {
		t.Error("expected error for zero mde")
	}
}

func TestPowerAnalyzer_DetectableLift_LargerNMeansSmallMDE(t *testing.T) {
	a := NewPowerAnalyzer()
	res1, _ := a.Compute(0.05, 0.10, 1000)
	res2, _ := a.Compute(0.05, 0.10, 10000)
	if res2.DetectableLift >= res1.DetectableLift {
		t.Errorf("larger sample should have smaller MDE: n=1000 MDE=%f, n=10000 MDE=%f",
			res1.DetectableLift, res2.DetectableLift)
	}
	_ = math.Abs // ensure import used
}
