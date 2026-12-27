package model

import "time"

type Status string

const (
	Pass Status = "pass"
	Warn Status = "warn"
	Fail Status = "fail"
	Skip Status = "skip"
)

type Fix struct {
	Kind        string   `json:"kind"`
	Description string   `json:"description"`
	Source      string   `json:"source,omitempty"`
	Target      string   `json:"target,omitempty"`
	Command     string   `json:"command,omitempty"`
	Args        []string `json:"args,omitempty"`
}

type Result struct {
	ID         string `json:"id"`
	Category   string `json:"category"`
	Name       string `json:"name"`
	Status     Status `json:"status"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion,omitempty"`
	Fix        *Fix   `json:"fix,omitempty"`
}

type Summary struct {
	Passed   int `json:"passed"`
	Warnings int `json:"warnings"`
	Failed   int `json:"failed"`
	Skipped  int `json:"skipped"`
}

type Report struct {
	Version     string    `json:"version"`
	ScannedAt   time.Time `json:"scanned_at"`
	Directory   string    `json:"directory"`
	Projects    []string  `json:"projects"`
	Results     []Result  `json:"results"`
	Summary     Summary   `json:"summary"`
	HealthScore int       `json:"health_score"`
}

func (r *Report) Summarize() {
	r.Summary = Summary{}
	for _, result := range r.Results {
		switch result.Status {
		case Pass:
			r.Summary.Passed++
		case Warn:
			r.Summary.Warnings++
		case Fail:
			r.Summary.Failed++
		case Skip:
			r.Summary.Skipped++
		}
	}
	total := r.Summary.Passed + r.Summary.Warnings + r.Summary.Failed
	r.HealthScore = 100
	if total > 0 {
		r.HealthScore = (r.Summary.Passed*100 + r.Summary.Warnings*50 + total/2) / total
	}
}
