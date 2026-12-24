# Brew Resources

## Purpose

The brew tap resource ensures a Homebrew tap is available. The brew package
resource ensures a Homebrew formula is installed. The cask resource ensures a
Homebrew cask application is installed.

## Config

```yaml
brew:
  taps:
    - vwall/kitout
  packages:
    - git
    - vwall/kitout/kitout
    - ruby
    - node
  casks:
    - ghostty
    - visual-studio-code
```

Future expanded form:

```yaml
brew:
  taps:
    - name: vwall/kitout
  packages:
    - name: git
    - name: ruby
      version: latest
```

## Tap status check

Use:

```sh
brew tap
```

Satisfied when the tap appears in Homebrew's tapped repository list.

Missing when Homebrew is available but the tap is not listed.

Failed when Homebrew is unavailable or the command errors unexpectedly.

Kitout batches tap list checks for resources built from the same config, so
`kitout status` and `kitout apply --dry-run` inspect the tap list once instead
of running one `brew tap` command per tap. During real apply execution, Kitout
uses fresh uncached resource checks before mutating so planning state cannot go
stale.

## Package status check

Use:

```sh
brew list --formula --quiet
brew outdated --formula --quiet
```

Satisfied when the formula is installed.

Missing when Homebrew is available but the formula is not installed.

Still satisfied when the formula is installed and Homebrew reports that it is
outdated. Kitout reports an advisory such as `formula update available for git`
with a `kitout upgrade brew:git` or manual `brew upgrade git` fix, but it does
not treat the resource as drift from config.

Kitout checks each formula list once per plan. It queries tap-qualified names
such as `owner/repo/formula` individually because the lists can omit the tap
prefix. Kitout checks each formula again before installing or upgrading it.

If the installed list fails, Kitout marks the affected checks as failed and
skips installation. If the update list fails, installed formulae stay satisfied
with a warning in `status`, and `upgrade` reports the failed check.

## Apply

Use:

```sh
brew tap <name>
brew install <name>
```

Missing taps are added before formulae are installed.

Missing formulae are installed. Outdated formulae are reported as advisories
and are not upgraded by `kitout apply`.

Use fully-qualified formula names such as `owner/repo/formula` when a tapped
formula needs to be selected explicitly.

Human `kitout apply` output prints a progress line before starting each tap
addition or install, for example `Adding Homebrew tap vwall/kitout...` or
`Installing formula go...`, because Homebrew can be slow or quiet while it is
working.

## Upgrade

Use:

```sh
kitout upgrade --dry-run
kitout upgrade
kitout upgrade brew:git
kitout upgrade --only brew
```

`kitout upgrade` checks the same managed `brew.packages` list, selects installed
formulae with Homebrew outdated advisories, and runs:

```sh
brew upgrade <name>
```

Missing formulae are skipped with guidance to run `kitout apply` first. Formulae
that are already current are reported unchanged. `kitout upgrade --dry-run`
shows the formulae that would be upgraded without running `brew upgrade`. Pass a
configured resource ID such as `brew:git` to upgrade only that formula.

## Notes

Do not run `brew update` automatically in the MVP. That can be slow and surprising.

Use `kitout doctor` to check Homebrew metadata freshness and run `brew update`
manually when you decide to refresh Homebrew and taps.

## Implementation status

Implemented as `resources.BrewTapResource` and `resources.BrewPackageResource`.
Status and apply both use the shared command runner interface so tests do not
call real Homebrew.

## Shared expectations

Every resource must support:

- status check
- apply
- dry-run plan
- readable result messages
- unit tests

Status must never change the system.

Apply must be idempotent.
