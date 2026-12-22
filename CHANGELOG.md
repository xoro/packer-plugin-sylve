<!-- SPDX-License-Identifier: BSD-2-Clause -->
<!-- Copyright (c) 2026, Timo Pallach (timo@pallach.de). -->

# Changelog

## [0.5.0] - 2026-12-22

### Features

- _(builders)_ Cpu_pinning pins the clone's vCPUs before its start

## [0.4.1] - 2026-12-08

### Bug Fixes

- _(builders)_ The guest shuts itself down before Sylve stops it

## [0.4.0] - 2026-12-07

### Features

- _(vm)_ Template_name saves the provisioned VM as a template
- _(vm)_ Ssh_bastion_disabled skips the WinRM tunnel too

## [0.3.0] - 2026-11-29

### Features

- _(vm)_ Cpu_sockets, cpu_cores, cpu_threads and ram for the clone
- _(release)_ A release from main is x.y.0, --patch for a fix

### Bug Fixes

- _(deps)_ Gorilla/websocket at the fix of GO-2026-6278

## [0.2.7] - 2026-11-28

### Bug Fixes

- _(iso)_ Select another VNC port when Sylve refuses the chosen one

### Testing

- _(iso)_ The refused VNC port's listener released, a failing reselection halts

## [0.2.6] - 2026-11-22

### Bug Fixes

- _(vm)_ Ask Sylve again for the NIC fix's stop it refused

### Miscellaneous Tasks

- _(ci)_ GitHub Actions to their newest releases

## [0.2.5] - 2026-11-21

### Bug Fixes

- _(builder)_ Sylve-vm waits while its template is busy

## [0.2.4] - 2026-11-20

### Bug Fixes

- _(builder)_ Sylve-vm waits up to 10 minutes for its NIC fix's start and stop

## [0.2.3] - 2026-11-19

### Bug Fixes

- _(builder)_ Sylve-vm builds at once never take another's VM

## [0.2.2] - 2026-11-18

### Features

- _(builder)_ Ssh_bastion_disabled turns the auto-bastion off

## [0.2.1] - 2026-11-17

### Features

- _(iso)_ Save the built VM as a Sylve template with template_name
- _(iso)_ Add ignore_umsrs for guests that touch unimplemented MSRs
- _(iso)_ Verify the ISO with iso_checksum before Sylve gets it

### Bug Fixes

- _(client)_ Use Sylve's REST routes for VM templates
- _(iso)_ Release the VNC port before creating the VM on the Sylve host
- _(vm)_ Replace characters Sylve rejects in vm_name, as sylve-iso does

### Other

- _(deps)_ Update Go module dependencies

## [0.2.0] - 2026-08-20

### Bug Fixes

- _(iso)_ Fail fast when Sylve stop lifecycle task is wedged
- _(client)_ Update REST routes and payloads for Sylve's REST-semantics refactor

### Other

- _(deps)_ Update Go module dependencies
- _(deps)_ Bump go.mod to go 1.26.6
- _(deps)_ Bump go.mod go directive automatically in update_go_mods.sh

### Documentation

- _(security)_ Document .trivyignore mechanism in scanner script header

### Miscellaneous Tasks

- Remove project-local caveman skills, use global integration
- Pin GitHub Actions to commit SHAs instead of mutable tags

## [0.1.12] - 2026-05-30

### Bug Fixes

- _(builder)_ Add storage inventory debug logging before VM delete
- _(iso)_ Join VNC poller/reconnect goroutines to fix data race

### Other

- _(deps)_ Update Go module dependencies

### Testing

- _(coverage)_ Cover storage-inventory logging and ZFS error paths
- _(iso)_ Fix flaky TestSelectVNCPort_RemoteProbeSkipsWhenTCPResponds

### Miscellaneous Tasks

- Add nightly workflow for quality checks and acceptance tests
- _(nightly)_ Always check out development branch
- _(nightly)_ Disable Go cache upload and install staticcheck
- _(nightly)_ Remove nightly workflow
- Add caveman agent skills for GitHub Copilot
- Bump checkout and setup-go actions to Node 24 (v6)

## [0.1.11] - 2026-05-24

### Bug Fixes

- _(iso)_ Eliminate data race in drainServerMsgCh tests

### Miscellaneous Tasks

- _(release)_ Add dedicated test job before goreleaser

## [0.1.10] - 2026-05-24

### Bug Fixes

- _(ci)_ Lower coverage threshold to 99.5%
- _(ci)_ Remove Windows build targets

### Documentation

- Fix create_release.sh option documentation

### Testing

- _(iso)_ Cover drainServerMsgCh deadline timeout path

## [0.1.9] - 2026-05-24

### Bug Fixes

- _(ci)_ Lower coverage threshold to 99.5%
- _(ci)_ Remove Windows build targets

### Testing

- _(iso)_ Cover drainServerMsgCh deadline timeout path

## [0.1.8] - 2026-05-24

### Features

- _(builder)_ Replace find-vm and snapshot-disks with create-from-template workflow

### Bug Fixes

- _(builder)_ Work around Sylve NIC enable=false preventing DHCP lease
- _(builder)_ Fix VNC auth negotiation and view server memory leak
- _(builder)_ Disable SSH keep-alive to prevent x/crypto drain loop CPU spin

### Other

- Add windows/amd64 and windows/arm64 to GoReleaser build matrix

### Refactor

- Migrate coding rules from .cursor/rules to .github/instructions
- _(builder)_ Restructure into builder/sylve/{common,iso,vm,jail}

### Testing

- Fix slow tests and add coverage for NIC fix paths

### Miscellaneous Tasks

- Rename format_code.sh to format_files.sh and add YAML formatter

## [0.1.7] - 2026-05-23

### Features

- _(sylvevm)_ Add WinRM auto-tunnel and boot_wait support

## [0.1.6] - 2026-04-28

### Bug Fixes

- _(ci)_ Add --tag to git-cliff and use gh release edit for release body

## [0.1.5] - 2026-04-28

### Features

- _(build)_ Add freebsd/arm64, linux/amd64, linux/arm64, openbsd/amd64, openbsd/arm64 targets

### Bug Fixes

- _(release)_ Enable git-cliff changelog in goreleaser
- _(config)_ Remove emojis from cliff.toml and CHANGELOG.md

### Refactor

- _(scripts)_ Rename run_all.sh to run_all_quality_checks.sh
- _(scripts)_ Make push default in create_release.sh

## [0.1.4] - 2026-04-28

### Features

- _(wip)_ Fix VM running-state detection and add auto SSH bastion

### Bug Fixes

- _(build)_ Hardcode PLUGIN_FQN to fix bmake compatibility on FreeBSD

### Documentation

- Document GitHub Actions to GoReleaser pipeline in create_release.sh

## [0.1.3] - 2026-04-06

### Miscellaneous Tasks

- _(security)_ Tighten trivy scan and add patch release script

## [0.1.2] - 2026-04-06

### Build and documentation

- Add `bin/build_release_artifacts.sh` for manual darwin/arm64 and freebsd/amd64 zips plus SHA256SUMS (aligned with GoReleaser
  naming)
- Add `--version` to that script to rebuild artifacts for a past semver without editing `version/version.go`
- Add `bin/publish_github_release_artifacts.sh` to upload or create GitHub Releases via `gh`
- Document plugin `source` vs repository naming in README; clarify `PLUGIN_INSTALL_FQN` in Makefile; extend
  `docs/GITHUB_RELEASES.md` and branch protection notes

## [0.1.1] - 2026-04-06

### Patch release

- Same binary matrix as v0.1.0 (darwin/arm64, freebsd/amd64)

## [0.1.0] - 2026-04-06

### Features

- Add Sylve Packer plugin sources and tooling

### Miscellaneous Tasks

- Initial commit
