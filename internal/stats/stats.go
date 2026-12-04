package stats

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/melanolachef/github-stats/internal/github"
)

const defaultLangColor = "#8b949e"

type Options struct {
	TopN    int
	Exclude map[string]struct{}
}

type Summary struct {
	Login         string
	DisplayName   string
	Stars         int
	Forks         int
	Repos         int
	Commits       int
	PullRequests  int
	Issues        int
	Reviews       int
	ContributedTo int
	Languages     []Language
}

type Language struct {
	Name    string
	Color   string
	Bytes   int
	Percent float64
}

func ParseExclude(csv string) map[string]struct{} {
	if strings.TrimSpace(csv) == "" {
		return nil
	}
	out := make(map[string]struct{})
	for part := range strings.SplitSeq(csv, ",") {
		name := strings.ToLower(strings.TrimSpace(part))
		if name != "" {
			out[name] = struct{}{}
		}
	}
	return out
}

func Build(p *github.Profile, opts Options) Summary {
	displayName := strings.TrimSpace(p.Name)
	if displayName == "" {
		displayName = p.Login
	}

	s := Summary{
		Login:         p.Login,
		DisplayName:   displayName,
		Repos:         len(p.Repositories),
		Commits:       p.Commits,
		PullRequests:  p.PullRequests,
		Issues:        p.Issues,
		Reviews:       p.Reviews,
		ContributedTo: p.ContributedTo,
	}

	type langAcc struct {
		name  string
		color string
		bytes int
	}

	acc := make(map[string]*langAcc)
	totalBytes := 0

	for _, repo := range p.Repositories {
		s.Stars += repo.Stars
		s.Forks += repo.Forks
		for _, edge := range repo.Languages {
			if edge.Size <= 0 || edge.Name == "" {
				continue
			}
			key := strings.ToLower(edge.Name)
			if _, skip := opts.Exclude[key]; skip {
				continue
			}
			entry, ok := acc[key]
			if !ok {
				color := edge.Color
				if color == "" {
					color = defaultLangColor
				}
				entry = &langAcc{
					name:  edge.Name,
					color: color,
				}
				acc[key] = entry
			}
			entry.bytes += edge.Size
			totalBytes += edge.Size
		}
	}

	if totalBytes == 0 {
		return s
	}

	all := make([]Language, 0, len(acc))
	for _, entry := range acc {
		all = append(all, Language{
			Name:    entry.name,
			Color:   entry.color,
			Bytes:   entry.bytes,
			Percent: float64(entry.bytes) * 100 / float64(totalBytes),
		})
	}

	slices.SortFunc(all, func(a, b Language) int {
		if c := cmp.Compare(b.Bytes, a.Bytes); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	topN := opts.TopN
	if topN <= 0 {
		topN = 6
	}

	if len(all) > topN {
		keep := topN - 1
		if keep < 1 {
			keep = 1
		}
		otherBytes := 0
		for _, l := range all[keep:] {
			otherBytes += l.Bytes
		}
		all = all[:keep]
		if otherBytes > 0 {
			all = append(all, Language{
				Name:    "Other",
				Color:   defaultLangColor,
				Bytes:   otherBytes,
				Percent: float64(otherBytes) * 100 / float64(totalBytes),
			})
		}
	}

	s.Languages = all
	return s
}

func FormatCompact(n int) string {
	switch {
	case n >= 1_000_000:
		return trimZeroDecimal(float64(n)/1_000_000, "M")
	case n >= 1_000:
		return trimZeroDecimal(float64(n)/1_000, "k")
	default:
		return fmt.Sprintf("%d", n)
	}
}

func trimZeroDecimal(v float64, suffix string) string {
	s := fmt.Sprintf("%.1f", v)
	s = strings.TrimSuffix(s, ".0")
	return s + suffix
}
