package experiment

import (
	"fmt"

	"github.com/cespare/xxhash/v2"
)

const bucketCount = 10000

// Splitter 基于 xxHash 确定性地将 unit 分配到桶，保证同一 unit 始终落入同一组。
// 与 adortb-experiment 协同，使用相同哈希算法保证一致性。
type Splitter struct{}

func NewSplitter() *Splitter { return &Splitter{} }

// Assign 根据实验 ID + unit ID 确定分组。
// treatmentPct: 0-100，表示 treatment 组占比。
func (s *Splitter) Assign(experimentID int64, unitID string, treatmentPct int) Group {
	key := fmt.Sprintf("%d:%s", experimentID, unitID)
	bucket := xxhash.Sum64String(key) % bucketCount
	threshold := uint64(treatmentPct) * bucketCount / 100
	if bucket < threshold {
		return GroupTreatment
	}
	return GroupControl
}

// BucketOf 返回 unit 落在的桶（0~9999），供调试/审计用。
func (s *Splitter) BucketOf(experimentID int64, unitID string) uint64 {
	key := fmt.Sprintf("%d:%s", experimentID, unitID)
	return xxhash.Sum64String(key) % bucketCount
}
