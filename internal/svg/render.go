package svg

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"github.com/melanolachef/github-stats/internal/stats"
)

type Theme struct {
	Bg     string
	Border string
	Title  string
	Text   string
	Muted  string
	Accent string
	Track  string
}

var themes = map[string]Theme{
	"shinji": {
		Bg:     "#0e0d11",
		Border: "#3a3122",
		Title:  "#f2c249",
		Text:   "#f3eee6",
		Muted:  "#a1988e",
		Accent: "#e04754",
		Track:  "#1e1b22",
	},
	"dark": {
		Bg:     "#0d1117",
		Border: "#30363d",
		Title:  "#58a6ff",
		Text:   "#e6edf3",
		Muted:  "#8b949e",
		Accent: "#58a6ff",
		Track:  "#21262d",
	},
	"light": {
		Bg:     "#ffffff",
		Border: "#d0d7de",
		Title:  "#0969da",
		Text:   "#1f2328",
		Muted:  "#656d76",
		Accent: "#0969da",
		Track:  "#eaeef2",
	},
	"tokyonight": {
		Bg:     "#1a1b27",
		Border: "#2f3549",
		Title:  "#70a5fd",
		Text:   "#c0caf5",
		Muted:  "#7aa2f7",
		Accent: "#bf91f3",
		Track:  "#24283b",
	},
	"catppuccin": {
		Bg:     "#1e1e2e",
		Border: "#313244",
		Title:  "#cba6f7",
		Text:   "#cdd6f4",
		Muted:  "#a6adc8",
		Accent: "#89b4fa",
		Track:  "#313244",
	},
}

func ThemeByName(name string) (Theme, error) {
	t, ok := themes[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q (available: shinji, dark, light, tokyonight, catppuccin)", name)
	}
	return t, nil
}

type metricItem struct {
	Label string
	Value string
	Icon  string
	X     int
	Y     int
	ValX  int
	Delay int
}

type statsView struct {
	Theme   Theme
	Title   string
	Login   string
	Metrics []metricItem
}

type barSegment struct {
	Color string
	X     string
	Width string
}

type langItem struct {
	Name       string
	Color      string
	PercentStr string
	DotX       int
	TextX      int
	PctX       int
	Y          int
	DotY       int
	Delay      int
}

type langsView struct {
	Theme      Theme
	Height     int
	InnerH     int
	ReposLabel string
	Segments   []barSegment
	Items      []langItem
}

var (
	statsTmpl = template.Must(template.New("stats").Parse(statsSVGTemplate))
	langsTmpl = template.Must(template.New("langs").Parse(langsSVGTemplate))
)

func RenderStats(s stats.Summary, theme Theme) ([]byte, error) {
	title := s.DisplayName + "'s GitHub Stats"
	if strings.HasSuffix(strings.ToLower(s.DisplayName), "s") {
		title = s.DisplayName + "' GitHub Stats"
	}

	rows := []struct {
		label string
		value string
		icon  string
	}{
		{"Total Stars", stats.FormatCompact(s.Stars), "star"},
		{"Commits (Year)", stats.FormatCompact(s.Commits), "commit"},
		{"Pull Requests", stats.FormatCompact(s.PullRequests), "pr"},
		{"Issues", stats.FormatCompact(s.Issues), "issue"},
		{"Code Reviews", stats.FormatCompact(s.Reviews), "review"},
		{"Contributed To", stats.FormatCompact(s.ContributedTo), "repo"},
	}

	metrics := make([]metricItem, 0, len(rows))
	for i, r := range rows {
		col := i % 2
		row := i / 2
		x := 24
		valX := 214
		if col == 1 {
			x = 246
			valX = 436
		}
		metrics = append(metrics, metricItem{
			Label: r.label,
			Value: r.value,
			Icon:  r.icon,
			X:     x,
			Y:     78 + row*34,
			ValX:  valX,
			Delay: 120 + i*60,
		})
	}

	var buf bytes.Buffer
	err := statsTmpl.Execute(&buf, statsView{
		Theme:   theme,
		Title:   title,
		Login:   s.Login,
		Metrics: metrics,
	})
	if err != nil {
		return nil, fmt.Errorf("render stats svg: %w", err)
	}
	return buf.Bytes(), nil
}

func RenderLanguages(s stats.Summary, theme Theme) ([]byte, error) {
	const barWidth = 412.0

	reposLabel := fmt.Sprintf("%d repos", s.Repos)
	if s.Repos == 1 {
		reposLabel = "1 repo"
	}

	segments := make([]barSegment, 0, len(s.Languages))
	items := make([]langItem, 0, len(s.Languages))

	offset := 0.0
	for i, lang := range s.Languages {
		color := sanitizeColor(lang.Color)
		w := (lang.Percent / 100.0) * barWidth
		if i == len(s.Languages)-1 {
			w = max(barWidth-offset, 0)
		}
		segments = append(segments, barSegment{
			Color: color,
			X:     fmt.Sprintf("%.2f", 24.0+offset),
			Width: fmt.Sprintf("%.2f", w),
		})
		offset += w

		col := i % 2
		row := i / 2
		baseX := 24
		if col == 1 {
			baseX = 244
		}
		y := 90 + row*28
		items = append(items, langItem{
			Name:       truncate(lang.Name, 18),
			Color:      color,
			PercentStr: fmt.Sprintf("%.1f%%", lang.Percent),
			DotX:       baseX + 5,
			TextX:      baseX + 18,
			PctX:       baseX + 192,
			Y:          y,
			DotY:       y - 4,
			Delay:      120 + i*50,
		})
	}

	const minHeight = 174
	height := minHeight
	if len(items) > 0 {
		rows := (len(items) + 1) / 2
		height = max(minHeight, 90+(rows-1)*28+28)
	}

	var buf bytes.Buffer
	err := langsTmpl.Execute(&buf, langsView{
		Theme:      theme,
		Height:     height,
		InnerH:     height - 1,
		ReposLabel: reposLabel,
		Segments:   segments,
		Items:      items,
	})
	if err != nil {
		return nil, fmt.Errorf("render languages svg: %w", err)
	}
	return buf.Bytes(), nil
}

func sanitizeColor(c string) string {
	if len(c) != 4 && len(c) != 7 {
		return "#8b949e"
	}
	if c[0] != '#' {
		return "#8b949e"
	}
	for i := 1; i < len(c); i++ {
		ch := c[i]
		isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
		if !isHex {
			return "#8b949e"
		}
	}
	return c
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-1]) + "…"
}

const statsSVGTemplate = `<svg xmlns="http://www.w3.org/2000/svg" width="460" height="174" viewBox="0 0 460 174" fill="none" role="img" aria-label="{{.Title}}">
  <title>{{.Title}}</title>
  <defs>
    <clipPath id="stats-card">
      <rect x="0.5" y="0.5" width="459" height="173" rx="8"/>
    </clipPath>
    <linearGradient id="stats-accent" x1="0" y1="0" x2="460" y2="0" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="{{.Theme.Title}}"/>
      <stop offset="100%" stop-color="{{.Theme.Accent}}"/>
    </linearGradient>
  </defs>
  <style>
    .font { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; }
    .title { font-size: 15px; font-weight: 600; }
    .muted { font-size: 12px; font-weight: 500; }
    .label { font-size: 12.5px; font-weight: 500; }
    .value { font-size: 13px; font-weight: 700; }
    .fade { opacity: 0; animation: fadeIn 0.45s ease forwards; }
    @keyframes fadeIn { from { opacity: 0; transform: translateY(3px); } to { opacity: 1; transform: translateY(0); } }
  </style>
  <rect x="0.5" y="0.5" width="459" height="173" rx="8" fill="{{.Theme.Bg}}" stroke="{{.Theme.Border}}"/>
  <rect x="0.5" y="0.5" width="459" height="2.5" fill="url(#stats-accent)" clip-path="url(#stats-card)"/>
  <text x="24" y="32" class="font title" fill="{{.Theme.Title}}">{{.Title}}</text>
  <text x="436" y="32" text-anchor="end" class="font muted" fill="{{.Theme.Muted}}">@{{.Login}}</text>
  <line x1="24" y1="46" x2="436" y2="46" stroke="{{.Theme.Border}}" stroke-opacity="0.65"/>
  {{- range .Metrics}}
  <g class="fade" style="animation-delay: {{.Delay}}ms">
    <g transform="translate({{.X}}, {{.Y}})">
      {{- if eq .Icon "star"}}
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M8 .25a.75.75 0 0 1 .673.418l1.882 3.815 4.21.612a.75.75 0 0 1 .416 1.279l-3.046 2.97.719 4.192a.751.751 0 0 1-1.088.791L8 12.347l-3.766 1.98a.75.75 0 0 1-1.088-.79l.72-4.194L.818 6.374a.75.75 0 0 1 .416-1.28l4.21-.611L7.327.668A.75.75 0 0 1 8 .25Z"/>
      {{- else if eq .Icon "commit"}}
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M11.93 8.5a4.002 4.002 0 0 1-7.86 0H.75a.75.75 0 0 1 0-1.5h3.32a4.002 4.002 0 0 1 7.86 0h3.32a.75.75 0 0 1 0 1.5Zm-1.43-.75a2.5 2.5 0 1 0-5 0 2.5 2.5 0 0 0 5 0Z"/>
      {{- else if eq .Icon "pr"}}
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M1.5 3.25a2.25 2.25 0 1 1 3 2.122v5.256a2.251 2.251 0 1 1-1.5 0V5.372A2.25 2.25 0 0 1 1.5 3.25Zm5.677-.177L9.573.677A.25.25 0 0 1 10 .854V2.5h1A2.5 2.5 0 0 1 13.5 5v5.628a2.251 2.251 0 1 1-1.5 0V5a1 1 0 0 0-1-1h-1v1.646a.25.25 0 0 1-.427.177L7.177 3.427a.25.25 0 0 1 0-.354ZM3.75 2.5a.75.75 0 1 0 0 1.5.75.75 0 0 0 0-1.5Zm0 9.5a.75.75 0 1 0 0 1.5.75.75 0 0 0 0-1.5Zm8.25.75a.75.75 0 1 0 1.5 0 .75.75 0 0 0-1.5 0Z"/>
      {{- else if eq .Icon "issue"}}
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M8 9.5a1.5 1.5 0 1 0 0-3 1.5 1.5 0 0 0 0 3Z"/>
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0ZM1.5 8a6.5 6.5 0 1 0 13 0 6.5 6.5 0 0 0-13 0Z"/>
      {{- else if eq .Icon "review"}}
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M13.78 4.22a.75.75 0 0 1 0 1.06l-7.25 7.25a.75.75 0 0 1-1.06 0L2.22 9.28a.751.751 0 0 1 .018-1.042.751.751 0 0 1 1.042-.018L6 10.94l6.72-6.72a.75.75 0 0 1 1.06 0Z"/>
      {{- else}}
      <path transform="translate(0, -12)" fill="{{$.Theme.Accent}}" d="M2 2.5A2.5 2.5 0 0 1 4.5 0h8.75a.75.75 0 0 1 .75.75v12.5a.75.75 0 0 1-.75.75h-2.5a.75.75 0 0 1 0-1.5h1.75v-2h-8a1 1 0 0 0-.714 1.7.75.75 0 1 1-1.072 1.05A2.495 2.495 0 0 1 2 11.5Zm10.5-1h-8a1 1 0 0 0-1 1v6.708A2.486 2.486 0 0 1 4.5 9h8ZM5 12.25a.25.25 0 0 1 .25-.25h3.5a.25.25 0 0 1 .25.25v3.25a.25.25 0 0 1-.4.2l-1.45-1.087a.249.249 0 0 0-.3 0L5.4 15.7a.25.25 0 0 1-.4-.2Z"/>
      {{- end}}
      <text x="24" y="0" class="font label" fill="{{$.Theme.Muted}}">{{.Label}}</text>
    </g>
    <text x="{{.ValX}}" y="{{.Y}}" text-anchor="end" class="font value" fill="{{$.Theme.Text}}">{{.Value}}</text>
  </g>
  {{- end}}
</svg>
`

const langsSVGTemplate = `<svg xmlns="http://www.w3.org/2000/svg" width="460" height="{{.Height}}" viewBox="0 0 460 {{.Height}}" fill="none" role="img" aria-label="Most Used Languages">
  <title>Most Used Languages</title>
  <defs>
    <clipPath id="langs-card">
      <rect x="0.5" y="0.5" width="459" height="{{.InnerH}}" rx="8"/>
    </clipPath>
    <clipPath id="lang-bar">
      <rect x="24" y="50" width="412" height="10" rx="5"/>
    </clipPath>
    <linearGradient id="langs-accent" x1="0" y1="0" x2="460" y2="0" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="{{.Theme.Title}}"/>
      <stop offset="100%" stop-color="{{.Theme.Accent}}"/>
    </linearGradient>
  </defs>
  <style>
    .font { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; }
    .title { font-size: 15px; font-weight: 600; }
    .muted { font-size: 12px; font-weight: 500; }
    .lang { font-size: 12.5px; font-weight: 600; }
    .pct { font-size: 12px; font-weight: 500; }
    .fade { opacity: 0; animation: fadeIn 0.45s ease forwards; }
    @keyframes fadeIn { from { opacity: 0; transform: translateY(3px); } to { opacity: 1; transform: translateY(0); } }
  </style>
  <rect x="0.5" y="0.5" width="459" height="{{.InnerH}}" rx="8" fill="{{.Theme.Bg}}" stroke="{{.Theme.Border}}"/>
  <rect x="0.5" y="0.5" width="459" height="2.5" fill="url(#langs-accent)" clip-path="url(#langs-card)"/>
  <text x="24" y="32" class="font title" fill="{{.Theme.Title}}">Most Used Languages</text>
  <text x="436" y="32" text-anchor="end" class="font muted" fill="{{.Theme.Muted}}">{{.ReposLabel}}</text>
  <rect x="24" y="50" width="412" height="10" rx="5" fill="{{.Theme.Track}}"/>
  {{- if .Segments}}
  <g clip-path="url(#lang-bar)">
    {{- range .Segments}}
    <rect x="{{.X}}" y="50" width="{{.Width}}" height="10" fill="{{.Color}}"/>
    {{- end}}
  </g>
  {{- range .Items}}
  <g class="fade" style="animation-delay: {{.Delay}}ms">
    <circle cx="{{.DotX}}" cy="{{.DotY}}" r="5" fill="{{.Color}}"/>
    <text x="{{.TextX}}" y="{{.Y}}" class="font lang" fill="{{$.Theme.Text}}">{{.Name}}</text>
    <text x="{{.PctX}}" y="{{.Y}}" text-anchor="end" class="font pct" fill="{{$.Theme.Muted}}">{{.PercentStr}}</text>
  </g>
  {{- end}}
  {{- else}}
  <text x="230" y="88" text-anchor="middle" class="font muted" fill="{{.Theme.Muted}}">No language data available</text>
  {{- end}}
</svg>
`
