package metrics

import (
	"testing"
	"time"

	"fangyunok/agent-sidecar/internal/ingest"
)

func TestStrategyDenominatorsAndMissingTimes(t *testing.T) {
	stamp := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	s := Summarise([]ingest.Bundle{
		{Strategy: "rag", Reviewed: true, DurationMS: 20},
		{Strategy: " agent ", RevisedChecks: ingest.BundleChecks{Passed: true}, StartedAt: stamp},
		{Strategy: "rag", DurationMS: 0, RevisedChecks: ingest.BundleChecks{Passed: true}},
		{Strategy: "unknown"},
		{},
	})
	if s.PassedCount != 2 || s.ReviewedCount != 1 || s.PassRate != .4 || len(s.ByStrategy) != 3 {
		t.Fatalf("unexpected totals %+v", s)
	}
	a, r, u := s.ByStrategy[0], s.ByStrategy[1], s.ByStrategy[2]
	if a.Strategy != "agent" || a.RunLatency.Count != 0 || a.PassRate != 1 || a.ReviewedCount != 0 {
		t.Fatal(a)
	}
	if r.Strategy != "rag" || r.RunCount != 2 || r.PassRate != .5 || r.ReviewedCount != 1 || r.RunLatency.Count != 1 || r.RunLatency.P50MS != 20 {
		t.Fatal(r)
	}
	if u.Strategy != "unspecified" || u.RunCount != 2 || u.PassRate != 0 {
		t.Fatal(u)
	}
	if s.TimeRange.Start != stamp || s.TimeRange.End != stamp {
		t.Fatal(s.TimeRange)
	}
}
