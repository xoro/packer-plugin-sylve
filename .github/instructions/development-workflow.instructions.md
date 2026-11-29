---
applyTo: "**"
---

<!-- SPDX-License-Identifier: BSD-2-Clause -->
<!-- Copyright (c) 2026, Timo Pallach (timo@pallach.de). -->

# Development and Release Workflow Rules

## Overview

This rule documents the standardized development and release workflow for the packer-plugin-sylve project, ensuring consistent
practices across all development activities.

## Development Workflow

### Branch Strategy

- **Development Branch**: All active development happens on the `development` branch
- **Main Branch**: Contains stable, release-ready code — **NEVER commit directly to main**
- **Feature Branches**: Optional; create from `development` for complex features

### Important: Main Branch Protection

- **NEVER make commits directly to the `main` branch**
- **NEVER push changes directly to `main`**
- **The `main` branch is ONLY used for:**
  1. Merging changes from `development` or feature branches
  2. Creating version tags for releases
  3. Hotfix branches (in emergency situations only)

### Development Process

1. All changes are made on the `development` branch
2. Use conventional commit messages for all commits (see `git-commit.instructions.md`)
3. Run quality checks before committing:

```bash
./bin/format_files.sh          # Apply formatting
./bin/run_format_checks.sh    # Verify formatting
./bin/run_linter_checks.sh    # Lint checks
go test ./...                 # Unit tests
```

- Push to `development`

## Release Workflow

### Release Preparation

1. All planned features implemented and tested
2. All quality gates passing (format, lint, tests)
3. Documentation updated for new features
4. Version bump determined (MAJOR.MINOR.PATCH)

### Release Process

**Release (typical):** on `main` with a clean working tree, bump MINOR (PATCH 0: `0.2.7` → `0.3.0`), refresh
`CHANGELOG.md`, commit, tag, and push -- as FlyingMonit releases (its ADR 0054: a release from `main` is `x.y.0`). A
**fix release** to the line already out (nothing new) bumps PATCH alone: `./bin/create_release.sh --patch`
(`0.3.0` → `0.3.1`):

```bash
./bin/format_files.sh
./bin/run_format_checks.sh
./bin/run_linter_checks.sh
go test ./...
./bin/create_release.sh
```

**What `bin/create_release.sh` does:**

1. Requires the current branch to be `main` (override with `--branch <name>`) and the working tree to be clean
2. Reads `Version` from `version/version.go`, increments **MINOR** and sets PATCH to 0 (e.g. `0.2.7` → `0.3.0`);
   with `--patch`, **PATCH** alone (e.g. `0.3.0` → `0.3.1`)
3. Prepends a new section to `CHANGELOG.md` using **git-cliff** (`--unreleased`) when `git-cliff` is in `PATH`, else a
   minimal stub
4. Writes the new `Version` into `version/version.go`
5. Runs `format_files.sh`, `go test ./...`, and `run_linter_checks.sh` unless `--skip-checks` is passed
6. Commits with `chore(release): X.Y.Z` and creates an annotated tag **`vX.Y.Z`**
7. Pushes `git push origin main` and `git push origin vX.Y.Z` by default (use `--no-push` to skip)

For tags **after** `v0.1.0` / `v0.1.1`, **GoReleaser** in GitHub Actions (`.github/workflows/release.yml`) builds and attaches
artifacts. Use **`--dry-run`** to print the next version without changing files.

**MAJOR and MINOR bumps** are not automated: edit `version/version.go` and `CHANGELOG.md` by hand, then commit; tag and
push as usual.

See also [`docs/GITHUB_RELEASES.md`](../../docs/GITHUB_RELEASES.md) for manual zips and the older `v0.1.0` / `v0.1.1`
exception.

### Manual Release (Alternative)

```bash
# 1. Generate changelog on development
git checkout development
git-cliff --output CHANGELOG.md
git add CHANGELOG.md
git commit --message "docs: update changelog for <version>"
git push origin development

# 2. Merge to main
git checkout main
git merge --ff-only development

# 3. Tag and push (Git tag MUST use the v prefix — e.g. v0.1.0, not 0.1.0)
git tag -a "v${version}" --message "Release v${version}"
git push origin main --tags

# 4. Return to development
git checkout development
```

### Post-Release

```bash
git checkout development
git merge main
```

### Hotfixes

Only for emergency production fixes:

```bash
git checkout main
git checkout -b hotfix/critical-fix
# ... minimal fix ...
git checkout main
git merge hotfix/critical-fix
git tag -a "v${patch-version}" --message "Hotfix v${patch-version}"
git push origin main --tags
git checkout development
git merge main
git push origin development
```

## Version Management

### Semantic Versioning (SemVer) Requirement

Use **SemVer** `X.Y.Z` for the version _value_ (what users see in `packer version` and templates).

- **MAJOR (X)**: Breaking changes to the plugin config or builder API
- **MINOR (Y)**: Every release from `main` (`./bin/create_release.sh`), new backwards-compatible features with it
- **PATCH (Z)**: A fix to the released line alone, nothing new (`./bin/create_release.sh --patch`)
- **Pre-release** (optional): `X.Y.Z-alpha.1`, `X.Y.Z-beta.1`, `X.Y.Z-rc.1`

### Git tags and Packer releases (HashiCorp-style)

**Git tags for releases MUST use a `v` prefix** (`vX.Y.Z`), matching
[HashiCorp Packer plugin installation](https://developer.hashicorp.com/packer/docs/plugins/install-plugins)
expectations and GitHub Releases (e.g. `v0.1.0`, `v1.2.3`).

**Do not** put the `v` in `version/version.go`: keep **`Version = "0.1.0"`** (bare SemVer). The `v` is only for **Git**
tags and release metadata, not for the string compiled into the binary.

### Version Location

The version is defined in `version/version.go` and may be overridden or augmented via goreleaser ldflags at release time.

## Automated Changelog Integration

git-cliff parses conventional commits to generate `CHANGELOG.md`. Configuration is in `cliff.toml`. The changelog is generated
automatically by the release script.
