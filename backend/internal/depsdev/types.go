package depsdev

type versionKey struct {
	System  string `json:"system"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type projectKey struct {
	ID string `json:"id"`
}

type relatedProject struct {
	ProjectKey   projectKey `json:"projectKey"`
	RelationType string     `json:"relationType"`
}

// Package is the minimal shape we read from /v3/systems/{system}/packages/{name}.
type Package struct {
	PackageKey struct {
		System string `json:"system"`
		Name   string `json:"name"`
	} `json:"packageKey"`
	Versions []struct {
		VersionKey versionKey `json:"versionKey"`
		IsDefault  bool       `json:"isDefault"`
	} `json:"versions"`
}

// DefaultVersion returns the version flagged as default, or the empty string if none.
func (p *Package) DefaultVersion() string {
	if p == nil {
		return ""
	}
	for _, v := range p.Versions {
		if v.IsDefault {
			return v.VersionKey.Version
		}
	}
	return ""
}

// Version is the minimal shape we read from
// /v3/systems/{system}/packages/{name}/versions/{version}.
type Version struct {
	VersionKey      versionKey       `json:"versionKey"`
	RelatedProjects []relatedProject `json:"relatedProjects"`
}

// SourceRepoID returns the first relatedProject with relationType=SOURCE_REPO,
// or the empty string if there is none.
func (v *Version) SourceRepoID() string {
	if v == nil {
		return ""
	}
	for _, rp := range v.RelatedProjects {
		if rp.RelationType == "SOURCE_REPO" {
			return rp.ProjectKey.ID
		}
	}
	return ""
}

// Project is the minimal shape we read from /v3/projects/{id}.
type Project struct {
	ProjectKey projectKey `json:"projectKey"`
	Scorecard  *struct {
		OverallScore *float64 `json:"overallScore"`
	} `json:"scorecard"`
}

// OverallScore returns the Scorecard overall score, or nil if the project has none.
func (p *Project) OverallScore() *float64 {
	if p == nil || p.Scorecard == nil {
		return nil
	}
	return p.Scorecard.OverallScore
}
