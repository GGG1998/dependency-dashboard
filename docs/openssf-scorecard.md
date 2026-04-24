# OpenSSF Scorecard

**OpenSSF Scorecard** is an open source tool created by the **Open Source Security Foundation** (OpenSSF, part of the Linux Foundation) that automatically evaluates security practices in open source projects. It produces a score (0–10) computed from a set of heuristics that analyze a repository (primarily GitHub/GitLab).

## How it works

Scorecard runs a series of **checks** (18+), including:

- **Branch-Protection** — whether the main branch is protected
- **Code-Review** — whether changes go through review
- **Dangerous-Workflow** — detects unsafe patterns in GitHub Actions
- **Dependency-Update-Tool** — whether Dependabot/Renovate is used
- **Pinned-Dependencies** — whether dependencies and CI actions are pinned to specific versions/SHAs
- **SAST** — whether static analysis is applied (e.g., CodeQL)
- **Signed-Releases** — whether releases are cryptographically signed
- **Token-Permissions** — whether CI tokens have minimal permissions
- **Vulnerabilities** — whether the project has known vulnerabilities (OSV)
- **Maintained**, **License**, **CII-Best-Practices**, **Fuzzing**, **Binary-Artifacts**, and others

Each check returns a 0–10 score and a weight (critical/high/medium/low), which are used to compute the aggregate score.

## Goals

1. **Automating supply chain risk assessment** — instead of manual audits, a developer/organization can quickly assess the "health" of dependencies.
2. **Standardizing security metrics** — a shared, objective language for describing OSS project hygiene.
3. **Transparency** — public scores motivate maintainers to improve practices; data is available via `deps.dev` and a public BigQuery dataset with results for millions of repositories.
4. **Early warning** — detecting risks (e.g., unsigned releases, dangerous workflows) before they become SolarWinds/xz-utils-style incidents.
5. **Compliance support** — providing evidence for requirements such as SLSA, SSDF (NIST), and the EU Cyber Resilience Act (CRA).
6. **CI/CD integration** — a GitHub Action publishes results to the repo's Security tab, allowing security to be treated like tests.

## Typical use cases

- Filtering dependencies in dashboards (e.g., "show only packages with a score ≥ 7")
- Gating in procurement/internal policies before a library is approved
- Monitoring security regressions in your own repositories

Repo: `github.com/ossf/scorecard`
