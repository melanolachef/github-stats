# github-stats

Lightweight, zero-dependency Go CLI that queries the GitHub GraphQL API and renders SVG cards for a GitHub profile README.

## Cards

<p align="center">
  <img src="dist/stats.svg" alt="GitHub Stats" />
  <img src="dist/langs.svg" alt="Most Used Languages" />
</p>

## Highlights

- **Zero external dependencies** — built solely on the Go standard library (`net/http`, `encoding/json`, `html/template`).
- **Single round-trip GraphQL fetch** — retrieves profile metrics and the first 100 repositories in one request, paginating only when needed.
- **Static & server-free** — runs via GitHub Actions on a daily schedule and commits updated SVGs to `dist/`.
- **Atomic writes & safe rendering** — validates language colors, escapes all XML output, and writes SVGs atomically.

## Usage

```bash
export GITHUB_TOKEN="your_token"
go run ./cmd/stats -user melanolachef -out dist -theme shinji
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-user` | `$GITHUB_USER` / `$GITHUB_REPOSITORY_OWNER` | GitHub username |
| `-out` | `dist` | Output directory for `stats.svg` and `langs.svg` |
| `-theme` | `shinji` | Theme: `shinji`, `dark`, `light`, `tokyonight`, `catppuccin` |
| `-top` | `6` | Maximum number of languages before grouping into `Other` |
| `-exclude` | `""` | Comma-separated languages to ignore (e.g. `HTML,CSS`) |
| `-include-forks` | `false` | Include forked repositories |
| `-timeout` | `20s` | HTTP request timeout |

## Embed in Your Profile README

```md
![GitHub Stats](https://raw.githubusercontent.com/melanolachef/github-stats/main/dist/stats.svg)
![Top Languages](https://raw.githubusercontent.com/melanolachef/github-stats/main/dist/langs.svg)
```

> To include private repository contributions, create a fine-grained Personal Access Token with read access to repositories and add it as a repository secret named `STATS_TOKEN`.

## Development

```bash
go test -race ./...
go vet ./...
```
