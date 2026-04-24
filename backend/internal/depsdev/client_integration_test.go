//go:build integration

// Integration tests that hit the real deps.dev v3 API.
// Run with: go test -tags=integration ./internal/depsdev/ -v -run TestIntegration
package depsdev

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

const realBaseURL = "https://api.deps.dev"

func newLiveClient() *Client {
	return New(realBaseURL, 10*time.Second)
}

func dump(t *testing.T, label string, v any) {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", label, err)
	}
	t.Logf("%s:\n%s", label, b)
}

func TestIntegration_FetchPackage_React(t *testing.T) {
	pkg, err := newLiveClient().FetchPackage(context.Background(), "NPM", "react")
	if err != nil {
		t.Fatalf("FetchPackage: %v", err)
	}
	dump(t, "package react", pkg)
	t.Logf("default version: %q", pkg.DefaultVersion())
}

func TestIntegration_FetchVersion_React(t *testing.T) {
	ver, err := newLiveClient().FetchVersion(context.Background(), "NPM", "react", "18.2.0")
	if err != nil {
		t.Fatalf("FetchVersion: %v", err)
	}
	dump(t, "version react@18.2.0", ver)
	t.Logf("source repo id: %q", ver.SourceRepoID())
}

func TestIntegration_FetchProject_FacebookReact(t *testing.T) {
	proj, err := newLiveClient().FetchProject(context.Background(), "github.com/facebook/react")
	if err != nil {
		t.Fatalf("FetchProject: %v", err)
	}
	dump(t, "project github.com/facebook/react", proj)
	if s := proj.OverallScore(); s != nil {
		t.Logf("overall score: %.2f", *s)
	}
}

func TestIntegration_FetchOpenSSFScore_End2End(t *testing.T) {
	score, err := newLiveClient().FetchOpenSSFScore(context.Background(), "NPM", "react", "18.2.0")
	if err != nil {
		t.Fatalf("FetchOpenSSFScore: %v", err)
	}
	if score == nil {
		t.Log("score: <nil>")
	} else {
		t.Logf("score: %.2f", *score)
	}
}
