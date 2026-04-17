package statistics

import (
	"fmt"
	"math"
)

// PowerResult 统计功效分析结果。
type PowerResult struct {
	Power          float64 // 检测到真实效果的概率（目标 ≥ 0.80）
	RequiredN      int64   // 每组需要的样本量
	DetectableLift float64 // 当前样本量下最小可检测提升（MDE）
}

// PowerAnalyzer 统计功效分析器。
type PowerAnalyzer struct {
	Alpha float64 // 显著性水平
	Beta  float64 // 1 - Power（期望功效为 1-Beta）
}

func NewPowerAnalyzer() *PowerAnalyzer {
	return &PowerAnalyzer{Alpha: 0.05, Beta: 0.20} // 默认 80% 功效
}

// Compute 给定基线转化率、期望提升比例和当前样本量，计算功效及所需样本量。
//
//   baselineRate: 控制组基线转化率（e.g. 0.02）
//   mde:          最小可检测效果（relative lift，e.g. 0.10 = 10%）
//   currentN:     每组当前样本量（0 表示计算所需样本量）
func (a *PowerAnalyzer) Compute(baselineRate, mde float64, currentN int64) (*PowerResult, error) {
	if baselineRate <= 0 || baselineRate >= 1 {
		return nil, fmt.Errorf("baselineRate must be in (0,1)")
	}
	if mde <= 0 {
		return nil, fmt.Errorf("mde must be positive")
	}

	p1 := baselineRate
	p2 := baselineRate * (1 + mde)
	if p2 >= 1 {
		p2 = 0.999
	}

	zAlpha := a.zScore(1 - a.Alpha/2)
	zBeta := a.zScore(1 - a.Beta)

	// 两组等比例时每组所需样本量（Fleiss formula）
	pBar := (p1 + p2) / 2
	required := int64(math.Ceil(
		math.Pow(zAlpha*math.Sqrt(2*pBar*(1-pBar))+zBeta*math.Sqrt(p1*(1-p1)+p2*(1-p2)), 2) /
			math.Pow(p2-p1, 2),
	))

	var power float64
	var detectableLift float64
	if currentN > 0 {
		power = a.calcPower(p1, p2, currentN)
		detectableLift = a.minDetectableLift(p1, currentN)
	}

	return &PowerResult{
		Power:          power,
		RequiredN:      required,
		DetectableLift: detectableLift,
	}, nil
}

func (a *PowerAnalyzer) calcPower(p1, p2 float64, n int64) float64 {
	se := math.Sqrt(p1*(1-p1)/float64(n) + p2*(1-p2)/float64(n))
	if se == 0 {
		return 0
	}
	zAlpha := a.zScore(1 - a.Alpha/2)
	z := math.Abs(p2-p1)/se - zAlpha
	return normalCDF(z)
}

func (a *PowerAnalyzer) minDetectableLift(baselineRate float64, n int64) float64 {
	zAlpha := a.zScore(1 - a.Alpha/2)
	zBeta := a.zScore(1 - a.Beta)
	p := baselineRate
	// 近似 MDE（absolute）
	se := math.Sqrt(2 * p * (1 - p) / float64(n))
	absMDE := (zAlpha + zBeta) * se
	if baselineRate == 0 {
		return 0
	}
	return absMDE / baselineRate
}

// zScore 返回正态分布的 z 分位数（probit function 近似）。
func (a *PowerAnalyzer) zScore(p float64) float64 {
	// Rational approximation (Abramowitz & Stegun)
	if p <= 0 || p >= 1 {
		return 0
	}
	if p < 0.5 {
		return -a.rationalApprox(math.Sqrt(-2 * math.Log(p)))
	}
	return a.rationalApprox(math.Sqrt(-2 * math.Log(1-p)))
}

func (a *PowerAnalyzer) rationalApprox(t float64) float64 {
	c := []float64{2.515517, 0.802853, 0.010328}
	d := []float64{1.432788, 0.189269, 0.001308}
	return t - (c[0]+c[1]*t+c[2]*t*t)/(1+d[0]*t+d[1]*t*t+d[2]*t*t*t)
}
