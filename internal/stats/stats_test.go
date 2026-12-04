package stats

import (
	"math"
	"testing"

	"github.com/melanolachef/github-stats/internal/github"
)

func TestBuildAggregatesAndBucketsOther(t *testing.T) {
	profile := &github.Profile{
		Login:         "melanolachef",
		Name:          "Lucas",
		Commits:       245,
		PullRequests:  14,
		Issues:        3,
		Reviews:       9,
		ContributedTo: 6,
		Repositories: []github.Repository{
			{
				Name:  "a",
				Stars: 12,
				Forks: 3,
				Languages: []github.LanguageEdge{
					{Name: "Go", Color: "#00ADD8", Size: 600},
					{Name: "HTML", Color: "#e34c26", Size: 500},
					{Name: "TypeScript", Color: "#3178c6", Size: 200},
				},
			},
			{
				Name:  "b",
				Stars: 8,
				Forks: 1,
				Languages: []github.LanguageEdge{
					{Name: "Go", Color: "#00ADD8", Size: 100},
					{Name: "Shell", Color: "", Size: 100},
				},
			},
		},
	}

	got := Build(profile, Options{
		TopN:    2,
		Exclude: ParseExclude("html"),
	})

	if got.Stars != 20 || got.Forks != 4 || got.Repos != 2 {
		t.Fatalf("unexpected totals: %+v", got)
	}
	if len(got.Languages) != 3 {
		t.Fatalf("expected 3 language entries (2 top + Other), got %d: %+v", len(got.Languages), got.Languages)
	}
	if got.Languages[0].Name != "Go" || math.Abs(got.Languages[0].Percent-70.0) > 0.01 {
		t.Errorf("unexpected first language: %+v", got.Languages[0])
	}
	if got.Languages[1].Name != "TypeScript" || math.Abs(got.Languages[1].Percent-20.0) > 0.01 {
		t.Errorf("unexpected second language: %+v", got.Languages[1])
	}
	if got.Languages[2].Name != "Other" || math.Abs(got.Languages[2].Percent-10.0) > 0.01 {
		t.Errorf("unexpected Other bucket: %+v", got.Languages[2])
	}
}

func TestFormatCompact(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1k"},
		{1250, "1.2k"},
		{15400, "15.4k"},
		{1000000, "1M"},
		{2350000, "2.4M"},
	}

	for _, tc := range cases {
		if got := FormatCompact(tc.in); got != tc.want {
			t.Errorf("FormatCompact(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
