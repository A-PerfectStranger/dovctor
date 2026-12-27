package model

import "testing"

func TestSummarize(t *testing.T) {
	r := Report{Results: []Result{{Status: Pass}, {Status: Pass}, {Status: Warn}, {Status: Fail}, {Status: Skip}}}
	r.Summarize()
	if r.HealthScore != 63 || r.Summary != (Summary{Passed: 2, Warnings: 1, Failed: 1, Skipped: 1}) {
		t.Fatalf("unexpected summary: %+v score=%d", r.Summary, r.HealthScore)
	}
	r.Summarize()
	if r.Summary.Passed != 2 {
		t.Fatal("summarizing twice accumulated results")
	}
	empty := Report{}
	empty.Summarize()
	if empty.HealthScore != 100 {
		t.Fatal("empty score should be 100")
	}
}
