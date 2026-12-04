package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchProfilePagination(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("unexpected auth header: %q", got)
		}

		var req graphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		if calls == 1 {
			if req.Variables["login"] != "melanolachef" {
				t.Errorf("unexpected login var: %v", req.Variables["login"])
			}
			if req.Variables["isFork"] != false {
				t.Errorf("expected isFork=false, got %v", req.Variables["isFork"])
			}
			w.Write([]byte(`{
				"data": {
					"user": {
						"login": "melanolachef",
						"name": "Lucas",
						"contributionsCollection": {
							"totalCommitContributions": 120,
							"restrictedContributionsCount": 30,
							"totalPullRequestReviewContributions": 12
						},
						"pullRequests": {"totalCount": 18},
						"issues": {"totalCount": 7},
						"repositoriesContributedTo": {"totalCount": 9},
						"repositories": {
							"totalCount": 2,
							"pageInfo": {"hasNextPage": true, "endCursor": "cursor-1"},
							"nodes": [{
								"name": "repo-a",
								"stargazerCount": 10,
								"forkCount": 2,
								"languages": {
									"edges": [
										{"size": 5000, "node": {"name": "Go", "color": "#00ADD8"}}
									]
								}
							}]
						}
					}
				}
			}`))
			return
		}

		if req.Variables["cursor"] != "cursor-1" {
			t.Errorf("unexpected cursor: %v", req.Variables["cursor"])
		}
		w.Write([]byte(`{
			"data": {
				"user": {
					"repositories": {
						"pageInfo": {"hasNextPage": false, "endCursor": ""},
						"nodes": [{
							"name": "repo-b",
							"stargazerCount": 5,
							"forkCount": 1,
							"languages": {
								"edges": [
									{"size": 3000, "node": {"name": "TypeScript", "color": "#3178c6"}}
								]
							}
						}]
					}
				}
			}
		}`))
	}))
	defer srv.Close()

	client := NewClient("test-token", WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))
	profile, err := client.FetchProfile(context.Background(), "melanolachef", false)
	if err != nil {
		t.Fatalf("FetchProfile failed: %v", err)
	}

	if calls != 2 {
		t.Fatalf("expected 2 requests, got %d", calls)
	}
	if profile.Commits != 150 {
		t.Errorf("expected 150 commits, got %d", profile.Commits)
	}
	if len(profile.Repositories) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(profile.Repositories))
	}
	if profile.Repositories[0].Stars != 10 || profile.Repositories[1].Stars != 5 {
		t.Errorf("unexpected repo stars: %+v", profile.Repositories)
	}
}

func TestFetchProfileErrors(t *testing.T) {
	t.Run("graphql error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"errors": [{"message": "API rate limit exceeded"}]}`))
		}))
		defer srv.Close()

		client := NewClient("tok", WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))
		_, err := client.FetchProfile(context.Background(), "user", true)
		if err == nil || !strings.Contains(err.Error(), "rate limit") {
			t.Fatalf("expected rate limit error, got %v", err)
		}
	})

	t.Run("http 401", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Bad credentials", http.StatusUnauthorized)
		}))
		defer srv.Close()

		client := NewClient("bad", WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))
		_, err := client.FetchProfile(context.Background(), "user", false)
		if err == nil || !strings.Contains(err.Error(), "401") {
			t.Fatalf("expected 401 error, got %v", err)
		}
	})
}
