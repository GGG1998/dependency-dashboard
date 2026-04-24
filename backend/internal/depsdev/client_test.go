package depsdev

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return b
}

const (
	pathReactPackage    = "/v3/systems/NPM/packages/react"
	pathReactVersion18  = "/v3/systems/NPM/packages/react/versions/18.2.0"
	pathReactVersion19  = "/v3/systems/NPM/packages/react/versions/19.0.0"
	pathFacebookProject = "/v3/projects/github.com/facebook/react"
	pathXVersion        = "/v3/systems/NPM/packages/x/versions/1.0.0"
	pathFooBarProject   = "/v3/projects/github.com/foo/bar"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(srv.URL, 5*time.Second)
}

func TestFetchOpenSSFScore_Versioned(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case pathReactVersion18:
			w.Write(readFixture(t, "version_react_18.json"))
		case pathFacebookProject:
			w.Write(readFixture(t, "project_facebook_react_score_6_6.json"))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	})

	score, err := c.FetchOpenSSFScore(context.Background(), "NPM", "react", "18.2.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score == nil || *score != 6.6 {
		t.Fatalf("expected score 6.6, got %v", score)
	}
}

func TestFetchOpenSSFScore_Unversioned_UsesDefault(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case pathReactPackage:
			w.Write(readFixture(t, "package_react.json"))
		case pathReactVersion19:
			w.Write(readFixture(t, "version_react_19.json"))
		case pathFacebookProject:
			w.Write(readFixture(t, "project_facebook_react_score_7_2.json"))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	})

	score, err := c.FetchOpenSSFScore(context.Background(), "NPM", "react", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score == nil || *score != 7.2 {
		t.Fatalf("expected 7.2, got %v", score)
	}
}

func TestFetchOpenSSFScore_Unversioned_NoDefault(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(readFixture(t, "package_obscure_empty.json"))
	})
	score, err := c.FetchOpenSSFScore(context.Background(), "NPM", "obscure", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != nil {
		t.Fatalf("expected nil score, got %v", *score)
	}
}

func TestFetchOpenSSFScore_PackageNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	_, err := c.FetchOpenSSFScore(context.Background(), "NPM", "nope", "1.0.0")
	if !errors.Is(err, ErrPackageNotFound) {
		t.Fatalf("expected ErrPackageNotFound, got %v", err)
	}
}

func TestFetchOpenSSFScore_NoSourceRepo(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(readFixture(t, "version_no_source.json"))
	})
	score, err := c.FetchOpenSSFScore(context.Background(), "NPM", "x", "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != nil {
		t.Fatalf("expected nil score, got %v", *score)
	}
}

func TestFetchOpenSSFScore_ScorecardAbsent(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case pathXVersion:
			w.Write(readFixture(t, "version_x_source.json"))
		case pathFooBarProject:
			w.Write(readFixture(t, "project_foobar_no_scorecard.json"))
		}
	})
	score, err := c.FetchOpenSSFScore(context.Background(), "NPM", "x", "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != nil {
		t.Fatalf("expected nil score, got %v", *score)
	}
}

func TestFetchOpenSSFScore_UpstreamError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	_, err := c.FetchOpenSSFScore(context.Background(), "NPM", "x", "1.0.0")
	if !errors.Is(err, ErrUpstream) {
		t.Fatalf("expected ErrUpstream, got %v", err)
	}
}
