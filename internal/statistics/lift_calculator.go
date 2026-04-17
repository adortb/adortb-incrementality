package statistics

import (
	"fmt"
	"math"
)

// LiftResult 包含点估计和置信区间。
type LiftResult struct {
	TreatmentRate      float64
	ControlRate        float64
	AbsoluteLift       float64 // t_rate - c_rate
	RelativeLift       float64 // (t_rate - c_rate) / c_rate
	IncrementalConv    float64 // absolute_lift * treatment_n
	LiftCILower        float64
	LiftCIUpper        float64
	CPIncremental      float64 // spend / incremental_conv（若 spend > 0）
}

// Calculator 计算 uplift 指标，使用 delta method 近似 relative lift 的 95% CI。
type Calculator struct{}

func NewCalculator() *Calculator { return &Calculator{} }

// Compute 计算 lift 及 95% CI。
//
//   treatmentN, treatmentConv: treatment 组的曝光量和转化量
//   controlN, controlConv:     control 组的曝光量和转化量
//   treatmentSpend:            treatment 组的广告花费（为 0 时跳过 CPIncremental）
func (c *Calculator) Compute(treatmentN, treatmentConv, controlN, controlConv int64, treatmentSpend float64) (*LiftResult, error) {
	if treatmentN <= 0 || controlN <= 0 {
		return nil, fmt.Errorf("group sizes must be positive")
	}

	tRate := float64(treatmentConv) / float64(treatmentN)
	cRate := float64(controlConv) / float64(controlN)

	absLift := tRate - cRate
	var relLift float64
	if cRate != 0 {
		relLift = absLift / cRate
	}

	incrConv := absLift * float64(treatmentN)

	ciLower, ciUpper := c.deltaMethodCI(tRate, cRate, treatmentN, controlN)

	var cpIncr float64
	if incrConv > 0 && treatmentSpend > 0 {
		cpIncr = treatmentSpend / incrConv
	}

	return &LiftResult{
		TreatmentRate:   tRate,
		ControlRate:     cRate,
		AbsoluteLift:    absLift,
		RelativeLift:    relLift,
		IncrementalConv: incrConv,
		LiftCILower:     ciLower,
		LiftCIUpper:     ciUpper,
		CPIncremental:   cpIncr,
	}, nil
}

// deltaMethodCI 使用 delta method 计算 relative lift 的 95% CI。
// Var(relative_lift) ≈ (1/c_rate²) * [Var(t_rate) + (t_rate/c_rate)² * Var(c_rate)]
func (c *Calculator) deltaMethodCI(tRate, cRate float64, tN, cN int64) (lower, upper float64) {
	if cRate == 0 {
		return 0, 0
	}
	varT := tRate * (1 - tRate) / float64(tN)
	varC := cRate * (1 - cRate) / float64(cN)

	// delta method for f(t,c) = (t - c)/c
	varLift := (1/math.Pow(cRate, 2))*varT + math.Pow(tRate/math.Pow(cRate, 2), 2)*varC
	se := math.Sqrt(varLift)

	relLift := (tRate - cRate) / cRate
	z95 := 1.96
	lower = relLift - z95*se
	upper = relLift + z95*se
	return
}
