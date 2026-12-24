# Changelog

## Unreleased

## 2.8.0 - Safer file handling and faster setup checks

### Changed

- Kitout reuses Homebrew and asdf checks during planning, streams file copies,
  and compares large files in bounded chunks.
- Failed commands that change your Mac retain the last 64 KiB of each output
  stream for diagnostics. Use `--verbose` to see the full output as it runs.
- Kitout rejects extra YAML documents, conflicting write targets, overlapping
  copy paths, and positional arguments to `apply`.
- Source builds now require Go 1.27.5 or later and use `go.yaml.in/yaml/v4`
  v4.0.0. The config format remains at `version: 1`.

### Fixed

- Resolved resource paths consistently when passing a relative `--config`
  path, including symlink sources and conflicting write targets.
- Prevented symlink replacement from removing its own source.
- Checked Git work tree roots and the stored types of macOS defaults when
  deciding whether resources match the config.
- Fixed Homebrew checks that could report packages as missing or up to date
  after a command failed. Kitout now queries tap-qualified casks by full name.
- Made `.tool-versions` updates preserve fallback versions and comments and
  match asdf's first entry for each tool. Kitout now rejects whitespace and
  `#` in tool names and versions under `asdf.tool_versions[].tools`.
- Made `-h` and `--help` print help to stdout and exit successfully.

### Documentation

- Added [interactive examples](https://vwall.github.io/kitout/) with editable
  scenarios and recorded dry runs.

## 2.7.0 - Grouped symlink target prefixes

Kitout 2.7.0 adds optional target prefixes for grouped symlinks, making it
possible to keep source trees free of leading dots while still installing
dotfiles and dot-directories under the target root.

### Added

- Added `symlink_groups[].target_prefix` to prepend one string to each grouped
  symlink target path without changing its source path.
- Validated prefixed targets so they remain relative paths below
  `target_root`.

### Documentation

- Updated the starter config, examples, config reference, symlink guide, and
  first-run documentation with `target_prefix: "."` examples.

### Compatibility

- Kept the stable `version: 1` config schema; existing `2.6.0` configs require
  no changes.
- Preserved the existing grouped-symlink behavior when `target_prefix` is
  omitted.

### Distribution

- Updated the Homebrew formula template for `v2.7.0` macOS arm64 and amd64
  artifacts.

## 2.6.0 - Reliable interruption handling

Kitout 2.6.0 makes CLI interruption predictable across planning, execution,
interactive prompts, and external command process trees, while keeping the
stable `version: 1` config schema from earlier 2.x releases.

### Changed

- Made Control-C, `SIGQUIT`, and `SIGTERM` cancel status checks, planning,
  execution, interactive prompts, and external commands consistently.
- Reported interrupted planning and execution as runtime exit code `3`, with an
  explicit execution error in human-readable and JSON output.
- Preserved terminal access for interactive Git, `chsh`, `sudo`, and configured
  shell commands, including correct foreground ownership after suspend/resume.
- Supervised Unix command process groups so cancellation cleans up descendants
  and bounds waits on inherited stdout and stderr pipes.
- Made resource implementations the canonical source of plan and apply item
  identity.

### Fixed

- Prevented `status`, `apply`, `upgrade`, `doctor`, and `init` from dispatching
  additional work after cancellation.
- Prevented interrupted doctor checks from being reported as missing
  prerequisites.
- Preserved execution-level cancellation errors when a plan or apply report has
  no resource items.

### Documentation

- Reworked the homepage around the install, inspect, preview, and apply workflow.
- Clarified config consequences and config-relative path resolution.
- Improved accessibility and added an asdf Node.js setup example.
- Corrected the README starter config to contain one `brew.taps` key.

### Compatibility

- Kept the stable `version: 1` config schema; existing `2.5.0` configs require
  no changes.
- Kept resource-specific apply failures at exit code `4`; only interruption is
  classified as runtime exit code `3`.

### Distribution

- Published macOS arm64 and amd64 archives with checksums.
- Updated the Homebrew formula template and official tap for `v2.6.0`.

## 2.5.0 - Targeted Homebrew upgrades

Kitout 2.5.0 adds resource ID targets for managed Homebrew upgrades, while
keeping the stable `version: 1` config schema from earlier 2.x releases.

### Added

- Added resource ID targets for `kitout upgrade`, such as
  `kitout upgrade brew:git` or `kitout upgrade cask:ghostty`.

### Documentation

- Updated release, install, and CLI examples for the targeted upgrade command.

## 2.4.0 - Managed Homebrew upgrades

Kitout 2.4.0 adds an explicit upgrade workflow for managed Homebrew formulae
and casks, while keeping install/apply behavior conservative.

### Added

- Added `kitout upgrade` for explicitly upgrading outdated managed Homebrew
  formulae and casks, with `--dry-run`, `--only brew`, `--only cask`, and JSON
  output support.

### Documentation

- Refreshed the documentation site layout, navigation, resource pages, and
  command examples for the current CLI surface.

### Distribution

- Updated the Homebrew formula template for `v2.4.0` macOS arm64 and amd64
  artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing `2.3.0` configs do
  not need to change.

## 2.3.0 - Local-first init

Kitout 2.3.0 makes setup-repo workflows the default by creating
`./kitout.yaml` from plain `kitout init`, while keeping a shortcut for users who
want the home config path.

### Added

- Added `kitout init --no-agents-warning` to record a repo-local opt-out for
  the missing `AGENTS.md` doctor advisory.
- Added `kitout init --home` as a shortcut for creating
  `~/.config/kitout/kitout.yaml`.

### Changed

- Changed `kitout init` to use `./kitout.yaml` in the current directory by
  default when `--config` is omitted.

### Documentation

- Updated README, agent workflow docs, and the CLI spec for local-first init,
  `--home`, and missing `AGENTS.md` warning opt-outs.

### Distribution

- Updated the Homebrew formula template for `v2.3.0` macOS arm64 and amd64
  artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing `2.2.0` configs do
  not need to change.

## 2.2.0 - Repo-local agent guidance

Kitout 2.2.0 makes private setup repos easier for coding agents to work with
safely by generating compact repo-local `AGENTS.md` guidance and warning when
that guidance is missing.

### Added

- Added `kitout init --agents` to create or update `AGENTS.md` with safe
  Kitout workflow guidance for coding agents.
- Added a `doctor` advisory for missing repo-local `AGENTS.md` when the
  selected config lives inside a Git repo.

### Documentation

- Updated agent workflow docs, README guidance, and the CLI spec for generated
  `AGENTS.md` support.

### Distribution

- Updated the Homebrew formula template for `v2.2.0` macOS arm64 and amd64
  artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing `2.1.0` configs do
  not need to change.

## 2.1.0 - Agent context and resource explain commands

Kitout 2.1.0 adds agent-friendly inspection commands that make it easier to
understand configured resources, safe next steps, and the risk profile of an
individual planned change without mutating the machine.

### Added

- Added `kitout context` for listing declared resources, safe status and
  dry-run commands, approval-required actions, and setup guidance.
- Added `kitout explain <resource-id>` for checking one configured resource,
  reporting its planned action, and showing related commands.
- Added JSON output for the new context and explain reports.

### Documentation

- Added agent context documentation and expanded the CLI and config specs for
  the new commands.
- Updated examples and first-run guidance for the current agent-facing command
  surface.

### Distribution

- Updated the Homebrew formula template for `v2.1.0` macOS arm64 and amd64
  artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing `2.0.0` configs do
  not need to change.

## 2.0.0 - Security and config hardening

Kitout 2.0.0 is a major release that removes the deprecated top-level cask
config while adding the security, system prerequisite, SSH key, and path
hardening work needed for safer fresh-Mac runs.

### Breaking

- Removed support for top-level `casks`; Homebrew cask apps must now be listed
  under `brew.casks`.

### Added

- Added macOS security resources for FileVault and the application firewall.
- Added system prerequisite resources for Xcode Command Line Tools and Rosetta.
- Added SSH key management for missing Ed25519 keys.
- Added early duplicate resource ID validation.
- Added Homebrew freshness advisories so outdated formulae and casks can be
  reported without treating them as config drift.

### Changed

- Hardened shell command execution and implicit dependency checks against
  ambient `PATH` changes.
- Hardened symlink handling for copy targets, `.tool-versions` files, and SSH
  public key paths.
- Rejected control characters in login shell paths.
- Updated docs, examples, and CLI output for the current resource set.

### Distribution

- Updated release validation, release workflow tests, and smoke coverage for
  safer release tagging.
- Updated the Homebrew formula template for `v2.0.0` macOS arm64 and amd64
  artifacts.

### Notes

- This is a breaking CLI release because previously accepted top-level `casks`
  config is now rejected with migration guidance.
- Supported config files still use `version: 1`; move cask entries under
  `brew.casks` before upgrading.

## 1.3.0 - Preferred Homebrew cask config

### Added

- Added `brew.casks` as the preferred config location for Homebrew cask apps.

### Deprecated

- Deprecated top-level `casks`; it still works in config version 1 but now
  reports a warning and should be moved under `brew.casks`.

### Documentation

- Updated cask and config docs for the `brew.casks` migration path.
- Updated the Homebrew formula template for `v1.3.0` macOS arm64 and amd64
  artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing configs that use
  top-level `casks` continue to load with a deprecation warning.

## 1.2.0 - Homebrew tap resources

Kitout 1.2.0 adds first-class Homebrew tap management while keeping the stable
`version: 1` config schema.

### Added

- Added `brew.taps` resources for checking and adding Homebrew taps before
  dependent formulae are installed.

### Changed

- Failed external commands now include a compact stderr/stdout summary in human
  and JSON reports, so failures such as `asdf install ruby ...` show the
  underlying build error instead of only `exit status 1`.
- Homebrew package checks now handle fully-qualified formula names such as
  `owner/repo/formula`, making tapped formula configs more explicit.
- Refreshed the docs workflow UI and examples for the current resource set.

### Documentation

- Updated brew resource docs, config docs, CLI examples, and the Homebrew
  formula template for `v1.2.0` macOS arm64 and amd64 artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing `1.1.x` configs do
  not need to change.

## 1.1.2 - Fresh-machine apply continuation

Kitout 1.1.2 is a patch release that makes `kitout apply` more useful during
fresh-machine bootstrap runs.

### Fixed

- `kitout apply` now continues applying independent missing or changed resources
  even when another resource cannot be planned because a prerequisite is not
  available yet.
- Failed or unknown plan items are still reported in the final apply results and
  cause exit code `4`, but they no longer prevent unrelated safe resources from
  installing.

### Documentation

- Updated first-run and asdf guidance to explain the new partial-apply behavior.
- Updated the Homebrew formula template for `v1.1.2` macOS arm64 and amd64
  artifacts.

### Notes

- This is a patch release with no config schema changes.

## 1.1.1 - Release polish and smoke coverage

Kitout 1.1.1 is a patch release that tightens the 1.1.x distribution path and
improves feedback during Homebrew status checks.

### Changed

- `kitout status` now shows one batched progress line for Homebrew package list
  fetching and one for cask list fetching by default.
- `kitout init` now keeps `~/.codex/skills` active in the starter config and
  includes commented examples for copy and login-shell resources.
- Updated release docs and the Homebrew formula template for `v1.1.1` macOS
  arm64 and amd64 artifacts.

### Testing

- Expanded the macOS distribution smoke test to cover temporary directory copy
  apply behavior and safe login-shell status/dry-run planning.

### Notes

- This is a patch release with no config schema changes.

## 1.1.0 - Copy and login shell resources

Kitout 1.1.0 adds optional resource support for file/directory copies and the
current user's macOS login shell.

### Added

- Added `copies` config support for managing physical file and directory copies.
- Added `login_shell` config support for managing the current user's macOS login
  shell.
- Added dedicated resource documentation for copies and login shell management.
- Added CLI rendering, dry-run messages, doctor write-target checks, and tests
  for the new resource types.

### Safety

- Copy replacements require `replace: true` and are confirmation-gated unless
  `--yes` is passed.
- Login-shell changes are confirmation-gated unless `--yes` is passed.
- Copy sources reject symlinks and unsupported file types.

### Distribution

- Prepared the GitHub release, install docs, and Homebrew formula template for
  `v1.1.0` macOS arm64 and amd64 artifacts.

### Notes

- This is an additive `version: 1` schema release. Existing 1.0.0 configs do
  not need to change.

## 1.0.0 - Stable Mac setup CLI

Kitout 1.0.0 is the first stable public release for declarative macOS setup.

### Added

- Stable YAML config schema, `version: 1`.
- Homebrew tap distribution target.
- Release-note preparation tooling and tests.
- GitHub Pages documentation site assets and publishing workflow.

### Changed

- `kitout status`, `kitout apply`, and `kitout doctor` now require `--config` when both `./kitout.yaml` and `~/.config/kitout/kitout.yaml` exist.
- `./kitout.yaml` is still used automatically when it is the only implicit config file.
- Added `--color` and `--no-color` output controls.

### Fixed

- Normalized `TMPDIR` handling in the distribution smoke test.

### Notes

- This release includes the prepared but unpublished `0.1.2` changes.
- Config schema `version: 1` is now considered stable.

## 0.1.1 - Local config discovery

### Changed

- `kitout status`, `kitout apply`, and `kitout doctor` now select `./kitout.yaml` before `~/.config/kitout/kitout.yaml` when `--config` is not passed.

## 0.1.0 - Initial MVP

Kitout 0.1.0 is the first public release candidate for the macOS setup CLI.

### Added

- `kitout init` for creating a starter YAML config.
- `kitout status` for checking configured resources without changing the system.
- `kitout apply --dry-run` for previewing intended changes.
- `kitout apply` for applying missing or changed resources with confirmation for risky actions.
- `kitout doctor` for checking macOS prerequisites, Homebrew, Git, shell environment, config validity, and path permissions.
- `kitout version` with embedded build metadata for release artifacts.
- YAML config support for Homebrew packages, casks, asdf plugins and tool versions, directories, symlinks, symlink groups, Git repositories, macOS defaults, and explicit shell commands.
- Human-readable and JSON output for status, apply planning, and doctor checks.
- macOS release automation for Apple Silicon and Intel binaries with checksums.

### Notes

- The first release is macOS-focused.
- Homebrew installation is checked but never installed automatically.
- Shell commands run only when explicitly listed in config and confirmed, unless `--yes` is passed.
- Config includes, templates, secrets, plugins, Linux support, and Windows support are outside the 0.1.0 scope.
