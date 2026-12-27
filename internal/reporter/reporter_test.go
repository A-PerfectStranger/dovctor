package reporter

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/A-PerfectStranger/dovctor/internal/model"
)

func TestReports(t *testing.T) {
	r := model.Report{Version: "0.1.0", Results: []model.Result{{ID: "test", Category: "PROJECT", Name: "Env\x1b[31m", Detail: "Missing\n.env", Status: model.Fail}}}
	r.Summarize()
	var out bytes.Buffer
	if err := Text(&out, r, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\x1b") || !strings.Contains(out.String(), "Health score: 0%") {
		t.Fatalf("unexpected text: %q", out.String())
	}
	out.Reset()
	if err := JSON(&out, r); err != nil {
		t.Fatal(err)
	}
	var decoded model.Report
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Summary.Failed != 1 || decoded.Results[0].Status != model.Fail {
		t.Fatalf("invalid JSON report: %+v", decoded)
	}
}
