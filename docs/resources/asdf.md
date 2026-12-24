# ASDF Resource

## Purpose

The asdf resources ensure developer runtime plugins, exact runtime versions, and
explicit `.tool-versions` entries are present.

The asdf resources do not install asdf itself. Install asdf with Homebrew first:

```yaml
brew:
  packages:
    - asdf
```

Because Kitout checks all resources before applying any of them, a first dry-run
on a fresh machine can report asdf plugin resources as failed until `asdf` is
available on `PATH`. Install or apply the prerequisite first, then rerun
`kitout status` or `kitout apply --dry-run`. If the full config contains failed
asdf plugin resources, `kitout apply` still applies other planned resources, but
the failed asdf plugin resources stay unapplied until the next run after `asdf`
is installed.

## Config

```yaml
asdf:
  plugins:
    - name: ruby
      url: https://github.com/asdf-vm/asdf-ruby.git
      update_before_install: true
      versions:
        - 3.3.6

  tool_versions:
    - path: ~/.tool-versions
      tools:
        ruby: 3.3.6
```

Plugin URLs are required so Kitout does not depend on the asdf short-name plugin
repository. Versions must be exact; `latest` is rejected.

Set `update_before_install: true` on a plugin when Kitout should update that
asdf plugin before installing missing configured versions. This is useful for
runtime plugins such as ruby, where a newly released version may not appear
until the plugin index is refreshed.

## Status check

Plugin status checks:

```sh
asdf --version
asdf plugin list --urls
asdf list <name>
```

Satisfied when the plugin URL matches the config and all configured versions
are installed.

Missing when the plugin or one of its configured versions is missing.

Changed when the plugin is installed from a different URL.

Failed when asdf is unavailable or an asdf command errors unexpectedly.

`.tool-versions` status checks read the configured file and compare only the
configured tool entries. The configured `.tool-versions` path and existing
ancestor directories must be regular filesystem entries, not symlinks.

## Apply

Plugin apply may run:

```sh
asdf plugin add <name> <url>
asdf plugin update <name>
asdf install <name> <version>
```

`asdf plugin update <name>` only runs when `update_before_install: true`, the
plugin is already installed, and at least one configured version is missing.
If `asdf install <name> <version>` reports that the version was not found,
Kitout surfaces the plugin and version and suggests either running
`asdf plugin update <name>` or setting `update_before_install: true`.
Other install failures include a compact stderr/stdout summary from the failed
`asdf install` command. For long Ruby build failures, rerun with `--verbose` to
stream the full compiler and ruby-build output.

Set one exact version per tool in `asdf.tool_versions[].tools`. Tool names and
versions cannot contain whitespace or `#`. Kitout updates the primary version
on the first matching line and preserves fallback versions, comments, and
other lines. Kitout refuses to write through a symlinked `.tool-versions`
path or symlinked ancestor directory.

The first implementation does not:

- install asdf directly
- remove plugins
- uninstall versions
- support `latest`

## Implementation status

Implemented as `resources.ASDFPluginResource` and
`resources.ASDFToolVersionsResource`. External commands use the shared command
runner interface so tests do not call a real asdf binary.
