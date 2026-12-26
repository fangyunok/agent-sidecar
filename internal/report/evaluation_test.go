package report

import (
	"bytes"
	"strings"
	"testing"

	"fangyunok/agent-sidecar/internal/ingest"
	"fangyunok/agent-sidecar/internal/metrics"
)

func TestRulePassAndReviewUseIndependentCounts(t *testing.T) {
	scan, err := ingest.Scan("../../testdata/sample_runs")
	if err != nil {
		t.Fatal(err)
	}
	s := metrics.Summarise(scan.Loaded)
	var buf bytes.Buffer
	if err := WriteMarkdown(&buf, scan, s, Options{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"50.0%** (2 passed / 4 total)", "Human reviewed: 1 / 4", "| agent |", "| rag |"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}
