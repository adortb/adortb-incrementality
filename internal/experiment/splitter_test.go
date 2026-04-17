package experiment

import (
	"fmt"
	"testing"
)

func TestSplitter_Determinism(t *testing.T) {
	s := NewSplitter()
	for i := 0; i < 1000; i++ {
		g1 := s.Assign(1, "user-abc", 80)
		g2 := s.Assign(1, "user-abc", 80)
		if g1 != g2 {
			t.Fatalf("non-deterministic: got %s then %s", g1, g2)
		}
	}
}

func TestSplitter_Distribution(t *testing.T) {
	s := NewSplitter()
	const total = 100000
	treatmentCount := 0
	for i := 0; i < total; i++ {
		uid := fmt.Sprintf("user-%d", i)
		if s.Assign(1, uid, 80) == GroupTreatment {
			treatmentCount++
		}
	}
	rate := float64(treatmentCount) / total
	// 期望 80% treatment，允许 ±2% 误差
	if rate < 0.78 || rate > 0.82 {
		t.Errorf("treatment rate = %.4f, want ~0.80", rate)
	}
}

func TestSplitter_DifferentExperiments(t *testing.T) {
	s := NewSplitter()
	g1 := s.Assign(1, "user-x", 50)
	g2 := s.Assign(2, "user-x", 50)
	_ = g1
	_ = g2
}

func TestSplitter_BoundaryTreatmentPct(t *testing.T) {
	s := NewSplitter()
	controlCount := 0
	for i := 0; i < 10000; i++ {
		uid := fmt.Sprintf("user-%d", i)
		if s.Assign(100, uid, 1) == GroupControl {
			controlCount++
		}
	}
	if controlCount < 9800 {
		t.Errorf("1%% treatment should give ~99%% control, got %d/10000 control", controlCount)
	}
}

func TestSplitter_BucketOf(t *testing.T) {
	s := NewSplitter()
	b := s.BucketOf(1, "user-test")
	if b >= bucketCount {
		t.Errorf("bucket %d out of range [0, %d)", b, bucketCount)
	}
}
