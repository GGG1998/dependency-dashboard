// Package depsdev is a thin HTTP client for the public deps.dev v3 API.
// It exposes only the fields this project actually consumes (see types.go).
package depsdev

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// deps.dev v3 REST paths consumed by this client. All segments are treated as
// format verbs passed through url.PathEscape at call sites.
const (
	pathPackage = "/v3/systems/%s/packages/%s"
	pathVersion = "/v3/systems/%s/packages/%s/versions/%s"
	pathProject = "/v3/projects/%s"
)

// Client talks to the deps.dev v3 REST API. The ecosystem (`system`) is passed
// per call so a single client can be reused across ecosystems.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string, timeout time.Duration) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) FetchPackage(ctx context.Context, system, name string) (*Package, error) {
	path := fmt.Sprintf(pathPackage, url.PathEscape(system), url.PathEscape(name))
	var out Package
	if err := c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) FetchVersion(ctx context.Context, system, name, version string) (*Version, error) {
	path := fmt.Sprintf(pathVersion, url.PathEscape(system), url.PathEscape(name), url.PathEscape(version))
	var out Version
	if err := c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FetchProject retrieves project-level data (incl. Scorecard) for the given
// deps.dev project id (e.g. "github.com/facebook/react").
func (c *Client) FetchProject(ctx context.Context, projectID string) (*Project, error) {
	path := fmt.Sprintf(pathProject, url.PathEscape(projectID))
	var out Project
	if err := c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FetchOpenSSFScore resolves the OpenSSF Scorecard overall score for the given
// package (and optional version) in the given ecosystem. Returns (nil, nil) when
// the package exists but has no source-repo project or no scorecard — both are
// valid non-error states. An empty version is treated as "use the package's
// default version".
func (c *Client) FetchOpenSSFScore(ctx context.Context, system, name, version string) (*float64, error) {
	if version == "" {
		pkg, err := c.FetchPackage(ctx, system, name)
		if err != nil {
			return nil, err
		}
		version = pkg.DefaultVersion()
		if version == "" {
			return nil, nil
		}
	}
	ver, err := c.FetchVersion(ctx, system, name, version)
	if err != nil {
		return nil, err
	}
	projectID := ver.SourceRepoID()
	if projectID == "" {
		return nil, nil
	}
	proj, err := c.FetchProject(ctx, projectID)
	if err != nil {
		// A project that is linked by the version but missing from deps.dev is
		// a scorecard-absent state, not a fatal error.
		if errors.Is(err, ErrPackageNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return proj.OverallScore(), nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return fmt.Errorf("%w: build request: %v", ErrUpstream, err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrPackageNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%w: status %d: %s", ErrUpstream, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%w: decode: %v", ErrUpstream, err)
	}
	return nil
}
