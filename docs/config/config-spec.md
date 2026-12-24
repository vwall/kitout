# Config Specification

## Format

Kitout uses YAML for the MVP.

A config must contain exactly one YAML document. Additional documents, including
empty documents, are rejected instead of silently ignored.

Default path:

```txt
~/.config/kitout/kitout.yaml
```

Repo-local path:

```txt
./kitout.yaml
```

Use `--config` to select a specific config file.

For commands that load config, explicit selection always wins:

```txt
--config PATH
```

Without `--config`, Kitout uses an implicit config only when the choice is
unambiguous:

- if only `./kitout.yaml` exists, use the repo-local config
- if only `~/.config/kitout/kitout.yaml` exists, use the home config
- if both exist, stop and ask the user to pass `--config`

When running from a private setup repo, `kitout status`, `kitout apply`,
`kitout upgrade`, and `kitout doctor` can use `./kitout.yaml` automatically if
no home config exists:

```sh
kitout status
kitout apply --dry-run
kitout upgrade --dry-run
```

If the home config also exists, select the setup repo explicitly:

```sh
kitout status --config ./kitout.yaml
kitout apply --config ./kitout.yaml --dry-run
kitout upgrade --config ./kitout.yaml --dry-run
```

This is intentionally boring: users should be able to tell which file is being
checked before Kitout reports or applies changes.

The loader and validator for this schema are implemented in `internal/config`.
`internal/resources.Build` converts validated config into ordered resources for
`kitout status`, `kitout apply --dry-run`, `kitout apply`, and Homebrew upgrade
planning.

## Version

All config files should include a version.

```yaml
version: 1
```

The Go representation lives in `internal/config`. The MVP schema version is
`config.CurrentVersion`, currently `1`.

Validation should reject a missing `version` field and any version other than
`config.CurrentVersion`.

Scalar resource lists remain scalar in Go:

- `directories` is `[]string`
- `brew.taps` is `[]string`
- `brew.packages` is `[]string`
- `brew.casks` is `[]string`

Resources with named fields use typed structs:

- `asdf.plugins`
- `asdf.tool_versions`
- `repos`
- `copies`
- `symlinks`
- `symlink_groups`
- `macos_defaults`
- `security`
- `system`
- `ssh.keys`
- `login_shell`
- `shell`

Current resource implementation coverage:

- implemented resource packages: `brew.taps`, `brew.packages`, `brew.casks`,
  `asdf.plugins`, `asdf.tool_versions`, `directories`, `repos`, `copies`,
  `symlinks`, `symlink_groups`, `macos_defaults`, `security.filevault`,
  `security.firewall`, `system.xcode_command_line_tools`, `system.rosetta`,
  `ssh.keys`, `login_shell`, and `shell`

## Compatibility

Homebrew casks must be configured under `brew.casks`. Top-level `casks` is no
longer supported; Kitout rejects it with migration guidance.

## Required fields

The root `version` field is required.

Scalar resource entries must not be empty:

- `brew.taps[]`
- `brew.packages[]`
- `brew.casks[]`
- `directories[]`

`brew.packages[]` entries may be simple formula names such as `git` or
fully-qualified tapped formula names such as `owner/repo/formula` when a tap
needs to be selected explicitly.

Named resources require the fields needed to identify and apply the resource:

- `asdf.plugins[].name`
- `asdf.plugins[].url`
- `asdf.plugins[].update_before_install` is optional
- `asdf.tool_versions[].path`
- `asdf.tool_versions[].tools`
- `repos[].path`
- `repos[].url`
- `copies[].source`
- `copies[].target`
- `copies[].replace` is optional
- `symlinks[].source`
- `symlinks[].target`
- `symlink_groups[].source_root`
- `symlink_groups[].target_root`
- `symlink_groups[].target_prefix` is optional and defaults to an empty string
- `symlink_groups[].paths`
- `macos_defaults[].domain`
- `macos_defaults[].key`
- `macos_defaults[].type`
- `macos_defaults[].value`
- `security.filevault.required` must be `true` when `filevault` is configured
- `security.firewall.enabled`
- `security.firewall.stealth_mode` is optional and requires
  `security.firewall.enabled: true`
- `system.xcode_command_line_tools.required` must be `true` when configured
- `system.rosetta.required` must be `true` when configured
- `ssh.keys[].path`
- `ssh.keys[].type`
- `ssh.keys[].comment` is optional
- `login_shell.path`
- `shell[].name`
- `shell[].command`

`macos_defaults[].type` must be one of:

```txt
bool
int
float
string
```

`asdf.plugins[].versions[]` and `asdf.tool_versions[].tools` values must be
exact versions. `latest` is rejected because it makes status mutable over time.
In `asdf.tool_versions[].tools`, each tool name and its single version must
exclude whitespace and `#`. Kitout preserves fallback versions and comments
already in the file.

`ssh.keys[].type` must be `ed25519` in the first implementation. Kitout
generates missing SSH keys with an empty passphrase so `apply` stays
non-interactive. Do not store private key material or passphrases in Kitout
config.

`login_shell.path` must be either an absolute path or a `homebrew:<binary>`
resolver. `homebrew:fish` resolves to `$(brew --prefix)/bin/fish` during
resource status and apply checks. Control characters and arbitrary shell
interpolation are rejected.

`shell[].when` is optional. When omitted, the shell command resource treats the
command as always needed. Supported conditions are:

```txt
always
missing-command:NAME
exists:PATH
missing:PATH
```

## Complete example

```yaml
version: 1

brew:
  taps:
    - vwall/kitout
  packages:
    - git
    - asdf
    - pnpm
    - gh
  casks:
    - ghostty
    - visual-studio-code
    - rectangle

asdf:
  plugins:
    - name: ruby
      url: https://github.com/asdf-vm/asdf-ruby.git
      update_before_install: true
      versions:
        - 3.3.6
    - name: nodejs
      url: https://github.com/asdf-vm/asdf-nodejs.git
      versions:
        - 22.12.0
  tool_versions:
    - path: ~/.tool-versions
      tools:
        ruby: 3.3.6
        nodejs: 22.12.0

directories:
  - ~/code
  - ~/.config
  - ~/.codex/skills

repos:
  - path: ~/code/example-project
    url: git@github.com:example/example-project.git
    branch: main

copies:
  - source: ./codex/skills/nuxt-practices
    target: ~/.codex/skills/nuxt-practices
    replace: false

symlinks:
  - source: ./home/zshrc
    target: ~/.zshrc
    replace: false

symlink_groups:
  - source_root: ./home
    target_root: "~"
    target_prefix: "."
    replace: false
    paths:
      - zshrc
      - gitconfig
      - config/ghostty

macos_defaults:
  - domain: NSGlobalDomain
    key: AppleShowAllExtensions
    type: bool
    value: true

security:
  filevault:
    required: true
  firewall:
    enabled: true
    stealth_mode: true

system:
  xcode_command_line_tools:
    required: true
  rosetta:
    required: true

ssh:
  keys:
    - path: ~/.ssh/id_ed25519
      type: ed25519
      comment: user@example.com

login_shell:
  path: homebrew:fish
  add_to_etc_shells: true

shell:
  - name: Enable Corepack
    command: corepack enable
    when: missing-command:pnpm
```

## Path expansion

The config path passed to `--config` supports:

```txt
~
$HOME
absolute paths
```

Path-bearing resource fields support:

```txt
~
$HOME and other environment variables
relative paths from the config file directory
absolute paths
```

This matters for dotfile repos. If the selected config is
`~/code/setup/kitout.yaml`, then `./home/.zshrc` resolves to
`~/code/setup/home/.zshrc`, not the process working directory.

## Agent and dotfiles guidance

Kitout configs should stay useful to both humans and coding agents. No special
`agents:` schema is required for the first pass; the ordinary resource schema is
the source of truth.

When a user works from a private dotfiles repo:

- pass `--config ./kitout.yaml` so the selected config is explicit
- use relative source paths such as `./home/zshrc` so managed source files stay
  inside the repo
- edit source paths, not symlink or copy targets in `$HOME`
- run `kitout context`, `kitout status --json`, and
  `kitout apply --dry-run --json` before applying changes
- run `kitout upgrade --dry-run --json` before upgrading managed Homebrew
  packages or casks
- run `kitout explain <resource-id>` when the question is about one resource
- avoid secrets in config and managed dotfiles
- keep `shell` resources explicit, idempotent, and rare because they run
  configured commands during apply and require confirmation

Example dotfiles layout:

```txt
kitout.yaml
home/
  zshrc
  gitconfig
codex/
  skills/
    nuxt-practices/
```

Example config:

```yaml
version: 1

directories:
  - ~/.codex/skills

copies:
  - source: ./codex/skills/nuxt-practices
    target: ~/.codex/skills/nuxt-practices
    replace: false

symlink_groups:
  - source_root: ./home
    target_root: "~"
    target_prefix: "."
    replace: false
    paths:
      - zshrc
      - gitconfig
```

The implemented path-bearing resource fields are:

- `directories[]`
- `asdf.tool_versions[].path`
- `repos[].path`
- `copies[].source`
- `copies[].target`
- `symlinks[].source`
- `symlinks[].target`
- `symlink_groups[].source_root`
- `symlink_groups[].target_root`
- `ssh.keys[].path`

`login_shell.path` is intentionally stricter. It accepts only absolute paths
and `homebrew:<binary>` resolvers so Kitout can resolve the path without
evaluating arbitrary shell text from YAML. Control characters are rejected in
both the configured path and the resolved shell path.

`symlink_groups[].paths[]` entries are relative path fragments below their
group roots. They are cleaned internally, but they do not resolve relative to
the config file directory on their own.

`symlink_groups[].target_prefix` is concatenated once to the complete relative
target path before that path is joined to `target_root`. It does not affect the
source path. The default is an empty string, which preserves the same relative
path below both roots. For example, `target_prefix: "."` maps `gitconfig` to
`.gitconfig` and `config/ghostty` to `.config/ghostty`, not
`.config/.ghostty`. Kitout rejects a prefix if the resulting target path is
absolute or escapes `target_root`.

Example setup repo layout:

```txt
setup/
  kitout.yaml
  home/
    zshrc
    gitconfig
```

Config:

```yaml
symlink_groups:
  - source_root: ./home
    target_root: "~"
    target_prefix: "."
    paths:
      - zshrc
      - gitconfig
```

Expanded targets:

```txt
~/code/setup/home/zshrc     -> ~/.zshrc
~/code/setup/home/gitconfig -> ~/.gitconfig
```

Behavior:

- normalize paths internally
- display paths in user-friendly form when possible
- preserve exact config values in validation messages

## Environment variables

Support simple environment expansion for path fields.

Example:

```yaml
directories:
  - $HOME/code
```

Kitout does not support complex shell evaluation in config fields. Shell command
strings are explicit commands and are not expanded by the config loader.

## Duplicate detection

The validator should reject duplicate resources.

Examples:

- same brew tap twice
- same brew package twice
- same asdf plugin name twice
- same asdf version twice within a plugin
- same asdf tool-versions path twice
- same cask twice
- same directory twice
- same copy target twice
- same target symlink twice
- same expanded symlink target twice, including conflicts between `symlinks`
  and `symlink_groups`
- same repository path twice
- same macOS default domain/key twice
- more than one login shell is not supported because `login_shell` is a single
  object
- same shell command name twice

Exclusive writers also cannot claim the same normalized target across resource
types: repositories, copies, symlinks (including expanded groups), SSH private
and generated public keys, and
asdf tool-version files. Errors identify both conflicting config fields.
Directory prerequisites and parent/child targets remain allowed; this check
detects exact target collisions, not overlapping directory contents.

## Unknown fields

Unknown top-level fields fail validation.

Unknown resource fields fail validation.

This keeps config mistakes visible.

## Comments

YAML comments are allowed.

Kitout does not need to preserve comments when reading config unless a future `kitout fmt` command is added.

## Private config

Users may keep a private override file outside Git.

Recommended future path:

```txt
~/.config/kitout/private.yaml
```

Do not implement merging in the MVP unless needed.

## Secrets

Do not put secrets in Kitout config.

Allowed:

```yaml
shell:
  - name: Check 1Password CLI
    command: op --version
```

Not allowed:

```yaml
secrets:
  github_token: ghp_example
```

## Validation errors

Validation errors should be specific.

Bad:

```txt
invalid config
```

Good:

```txt
Invalid config: symlinks[0].target is required
```

## Schema stability

The first stable public version should use:

```yaml
version: 1
```

Breaking schema changes should require a new version.
