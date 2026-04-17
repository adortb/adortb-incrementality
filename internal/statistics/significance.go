package statistics

import (
	"fmt"
	"math"
)

const defaultAlpha = 0.05

// ZTestResult 双样本比例 z-test 结果。
type ZTestResult struct {
	ZStat         float64
	PValue        float64
	IsSignificant bool
}

// Tester 执行统计显著性检验。
type Tester struct {
	Alpha float64 // 显著性水平，默认 0.05
}

func NewTester() *Tester { return &Tester{Alpha: defaultAlpha} }

// TwoProportionZTest 双样本比例 z-test（双尾）。
// 适用于：两组的转化率是否有显著差异。
func (t *Tester) TwoProportionZTest(tN, tConv, cN, cConv int64) (*ZTestResult, error) {
	if tN <= 0 || cN <= 0 {
		return nil, fmt.Errorf("group sizes must be positive")
	}
	p1 := float64(tConv) / float64(tN)
	p2 := float64(cConv) / float64(cN)

	// 合并估计
	pooled := float64(tConv+cConv) / float64(tN+cN)
	se := math.Sqrt(pooled * (1 - pooled) * (1/float64(tN) + 1/float64(cN)))

	if se == 0 {
		return &ZTestResult{ZStat: 0, PValue: 1, IsSignificant: false}, nil
	}

	z := (p1 - p2) / se
	pVal := 2 * (1 - normalCDF(math.Abs(z)))

	return &ZTestResult{
		ZStat:         z,
		PValue:        pVal,
		IsSignificant: pVal < t.Alpha,
	}, nil
}

// normalCDF 标准正态分布 CDF，使用 math.Erfc 近似。
func normalCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}
