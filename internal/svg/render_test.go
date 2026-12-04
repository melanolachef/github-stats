package svg

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/melanolachef/github-stats/internal/stats"
)

func assertValidXML(t *testing.T, data []byte) {
	t.Helper()
	if bytes.Contains(data, []byte("ZgotmplZ")) {
		t.Fatalf("template produced ZgotmplZ:\n%s", data)
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		if _, err := dec.Token(); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatalf("invalid XML: %v\n%s", err, data)
		}
	}
}

func TestRenderStatsAndLanguages(t *testing.T) {
	summary := stats.Summary{
		Login:         "melanolachef",
		DisplayName:   "Lucas <dev>",
		Stars:         128,
		Repos:         14,
		Commits:       1420,
		PullRequests:  35,
		Issues:        12,
		Reviews:       48,
		ContributedTo: 11,
		Languages: []stats.Language{
			{Name: "Go", Color: "#00ADD8", Bytes: 50000, Percent: 50.0},
			{Name: "C++ & Rust", Color: "invalid", Bytes: 30000, Percent: 30.0},
			{Name: "TypeScript", Color: "#3178c6", Bytes: 20000, Percent: 20.0},
		},
	}

	for _, name := range []string{"shinji", "dark", "light", "tokyonight", "catppuccin"} {
		theme, err := ThemeByName(name)
		if err != nil {
			t.Fatalf("ThemeByName(%q): %v", name, err)
		}

		statsSVG, err := RenderStats(summary, theme)
		if err != nil {
			t.Fatalf("RenderStats(%q): %v", name, err)
		}
		assertValidXML(t, statsSVG)
		if !strings.Contains(string(statsSVG), "1.4k") {
			t.Errorf("expected compact commits value in stats SVG")
		}
		if strings.Contains(string(statsSVG), "<dev>") {
			t.Errorf("expected HTML escaping on display name")
		}

		langsSVG, err := RenderLanguages(summary, theme)
		if err != nil {
			t.Fatalf("RenderLanguages(%q): %v", name, err)
		}
		assertValidXML(t, langsSVG)
		if !strings.Contains(string(langsSVG), "&amp; Rust") {
			t.Errorf("expected escaped ampersand in langs SVG:\n%s", langsSVG)
		}
		if strings.Contains(string(langsSVG), "& Rust") {
			t.Errorf("unexpected raw ampersand in langs SVG")
		}
		if !strings.Contains(string(langsSVG), `height="174"`) {
			t.Errorf("expected langs SVG height 174 to match stats card")
		}
		if strings.Contains(string(langsSVG), `fill="invalid"`) {
			t.Errorf("expected invalid color to be sanitized")
		}
	}
}

func TestRenderLanguagesEmpty(t *testing.T) {
	theme, _ := ThemeByName("dark")
	out, err := RenderLanguages(stats.Summary{Login: "empty", Repos: 0}, theme)
	if err != nil {
		t.Fatalf("RenderLanguages empty: %v", err)
	}
	assertValidXML(t, out)
	if !strings.Contains(string(out), "No language data available") {
		t.Errorf("expected empty state message")
	}
}
