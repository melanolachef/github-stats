package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultEndpoint = "https://api.github.com/graphql"

type Client struct {
	endpoint   string
	token      string
	httpClient *http.Client
}

type Option func(*Client)

func WithEndpoint(endpoint string) Option {
	return func(c *Client) {
		c.endpoint = endpoint
	}
}

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

func NewClient(token string, opts ...Option) *Client {
	c := &Client{
		endpoint: defaultEndpoint,
		token:    token,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type Profile struct {
	Login         string
	Name          string
	Commits       int
	PullRequests  int
	Issues        int
	Reviews       int
	ContributedTo int
	TotalRepos    int
	Repositories  []Repository
}

type Repository struct {
	Name      string
	Stars     int
	Forks     int
	Languages []LanguageEdge
}

type LanguageEdge struct {
	Name  string
	Color string
	Size  int
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type initialResponse struct {
	Data struct {
		User *struct {
			Login                   string `json:"login"`
			Name                    string `json:"name"`
			ContributionsCollection struct {
				TotalCommitContributions            int `json:"totalCommitContributions"`
				RestrictedContributionsCount        int `json:"restrictedContributionsCount"`
				TotalPullRequestReviewContributions int `json:"totalPullRequestReviewContributions"`
			} `json:"contributionsCollection"`
			PullRequests struct {
				TotalCount int `json:"totalCount"`
			} `json:"pullRequests"`
			Issues struct {
				TotalCount int `json:"totalCount"`
			} `json:"issues"`
			RepositoriesContributedTo struct {
				TotalCount int `json:"totalCount"`
			} `json:"repositoriesContributedTo"`
			Repositories repoConnection `json:"repositories"`
		} `json:"user"`
	} `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type pageResponse struct {
	Data struct {
		User *struct {
			Repositories repoConnection `json:"repositories"`
		} `json:"user"`
	} `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type repoConnection struct {
	TotalCount int `json:"totalCount"`
	PageInfo   struct {
		HasNextPage bool   `json:"hasNextPage"`
		EndCursor   string `json:"endCursor"`
	} `json:"pageInfo"`
	Nodes []struct {
		Name           string `json:"name"`
		StargazerCount int    `json:"stargazerCount"`
		ForkCount      int    `json:"forkCount"`
		Languages      struct {
			Edges []struct {
				Size int `json:"size"`
				Node struct {
					Name  string `json:"name"`
					Color string `json:"color"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"languages"`
	} `json:"nodes"`
}

const initialQuery = `
query($login: String!, $isFork: Boolean) {
  user(login: $login) {
    login
    name
    contributionsCollection {
      totalCommitContributions
      restrictedContributionsCount
      totalPullRequestReviewContributions
    }
    pullRequests(states: [OPEN, CLOSED, MERGED]) {
      totalCount
    }
    issues(states: [OPEN, CLOSED]) {
      totalCount
    }
    repositoriesContributedTo(first: 1, contributionTypes: [COMMIT, ISSUE, PULL_REQUEST, REPOSITORY]) {
      totalCount
    }
    repositories(first: 100, ownerAffiliations: OWNER, isFork: $isFork, orderBy: {field: PUSHED_AT, direction: DESC}) {
      totalCount
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        name
        stargazerCount
        forkCount
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges {
            size
            node {
              name
              color
            }
          }
        }
      }
    }
  }
}`

const nextPageQuery = `
query($login: String!, $isFork: Boolean, $cursor: String!) {
  user(login: $login) {
    repositories(first: 100, ownerAffiliations: OWNER, isFork: $isFork, orderBy: {field: PUSHED_AT, direction: DESC}, after: $cursor) {
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        name
        stargazerCount
        forkCount
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges {
            size
            node {
              name
              color
            }
          }
        }
      }
    }
  }
}`

func (c *Client) FetchProfile(ctx context.Context, login string, includeForks bool) (*Profile, error) {
	if login == "" {
		return nil, errors.New("github login is required")
	}
	if c.token == "" {
		return nil, errors.New("github token is required")
	}

	var isFork *bool
	if !includeForks {
		f := false
		isFork = &f
	}

	var resp initialResponse
	if err := c.doQuery(ctx, initialQuery, map[string]any{
		"login":  login,
		"isFork": isFork,
	}, &resp); err != nil {
		return nil, err
	}

	if err := checkErrors(resp.Errors); err != nil {
		return nil, err
	}
	if resp.Data.User == nil {
		return nil, fmt.Errorf("github user %q not found", login)
	}

	u := resp.Data.User
	profile := &Profile{
		Login:         u.Login,
		Name:          u.Name,
		Commits:       u.ContributionsCollection.TotalCommitContributions + u.ContributionsCollection.RestrictedContributionsCount,
		PullRequests:  u.PullRequests.TotalCount,
		Issues:        u.Issues.TotalCount,
		Reviews:       u.ContributionsCollection.TotalPullRequestReviewContributions,
		ContributedTo: u.RepositoriesContributedTo.TotalCount,
		TotalRepos:    u.Repositories.TotalCount,
		Repositories:  make([]Repository, 0, u.Repositories.TotalCount),
	}

	appendRepos(&profile.Repositories, u.Repositories)

	hasNext := u.Repositories.PageInfo.HasNextPage
	cursor := u.Repositories.PageInfo.EndCursor
	for hasNext && cursor != "" {
		var page pageResponse
		if err := c.doQuery(ctx, nextPageQuery, map[string]any{
			"login":  login,
			"isFork": isFork,
			"cursor": cursor,
		}, &page); err != nil {
			return nil, err
		}
		if err := checkErrors(page.Errors); err != nil {
			return nil, err
		}
		if page.Data.User == nil {
			break
		}
		appendRepos(&profile.Repositories, page.Data.User.Repositories)
		hasNext = page.Data.User.Repositories.PageInfo.HasNextPage
		cursor = page.Data.User.Repositories.PageInfo.EndCursor
	}

	return profile, nil
}

func appendRepos(dst *[]Repository, conn repoConnection) {
	for _, n := range conn.Nodes {
		langs := make([]LanguageEdge, 0, len(n.Languages.Edges))
		for _, e := range n.Languages.Edges {
			if e.Size <= 0 || e.Node.Name == "" {
				continue
			}
			langs = append(langs, LanguageEdge{
				Name:  e.Node.Name,
				Color: e.Node.Color,
				Size:  e.Size,
			})
		}
		*dst = append(*dst, Repository{
			Name:      n.Name,
			Stars:     n.StargazerCount,
			Forks:     n.ForkCount,
			Languages: langs,
		})
	}
}

func (c *Client) doQuery(ctx context.Context, query string, vars map[string]any, out any) error {
	body, err := json.Marshal(graphQLRequest{
		Query:     query,
		Variables: vars,
	})
	if err != nil {
		return fmt.Errorf("encode graphql request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "github-stats")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute graphql request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("github api status %d: %s", res.StatusCode, bytes.TrimSpace(snippet))
	}

	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("decode graphql response: %w", err)
	}
	return nil
}

func checkErrors(errs []graphQLError) error {
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("github graphql error: %s", errs[0].Message)
}
