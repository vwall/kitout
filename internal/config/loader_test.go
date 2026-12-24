package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestResolvePathRejectsEmptyPath(t *testing.T) {
	_, err := ResolvePath("")
	if err == nil {
		t.Fatal("ResolvePath returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "path is required") {
		t.Fatalf("error = %q, want path guidance", err.Error())
	}
}

func TestResolvePathExpandsHomePaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "home", path: "~", want: home},
		{name: "home child", path: "~/kitout.yaml", want: filepath.Join(home, "kitout.yaml")},
		{name: "env", path: "$HOME/kitout.yaml", want: filepath.Join(home, "kitout.yaml")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolvePath(tt.path)
			if err != nil {
				t.Fatalf("ResolvePath(%q) returned error: %v", tt.path, err)
			}
			if got != tt.want {
				t.Fatalf("ResolvePath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestSelectPathUsesExplicitConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "custom.yaml")

	got, err := SelectPath(configPath)
	if err != nil {
		t.Fatalf("SelectPath returned error: %v", err)
	}
	if got != configPath {
		t.Fatalf("SelectPath = %q, want explicit path %q", got, configPath)
	}
}

func TestSelectPathUsesExplicitConfigWhenLocalAndHomeBothExist(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", home)

	if err := os.WriteFile(filepath.Join(dir, "kitout.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatalf("write local config: %v", err)
	}
	homePath := filepath.Join(home, ".config", "kitout", "kitout.yaml")
	if err := os.MkdirAll(filepath.Dir(homePath), 0o755); err != nil {
		t.Fatalf("create home config dir: %v", err)
	}
	if err := os.WriteFile(homePath, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatalf("write home config: %v", err)
	}

	explicitPath := filepath.Join(dir, "custom.yaml")
	got, err := SelectPath(explicitPath)
	if err != nil {
		t.Fatalf("SelectPath returned error: %v", err)
	}
	if got != explicitPath {
		t.Fatalf("SelectPath = %q, want explicit path %q", got, explicitPath)
	}
}

func TestSelectPathUsesLocalConfigWhenHomeConfigIsMissing(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", home)
	localPath := filepath.Join(dir, "kitout.yaml")
	if err := os.WriteFile(localPath, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatalf("write local config: %v", err)
	}
	want, err := filepath.Abs("kitout.yaml")
	if err != nil {
		t.Fatalf("resolve absolute local path: %v", err)
	}

	got, err := SelectPath("")
	if err != nil {
		t.Fatalf("SelectPath returned error: %v", err)
	}
	if got != want {
		t.Fatalf("SelectPath = %q, want local path %q", got, want)
	}
}

func TestSelectPathRejectsImplicitConfigWhenLocalAndHomeBothExist(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", home)

	localPath := filepath.Join(dir, "kitout.yaml")
	if err := os.WriteFile(localPath, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatalf("write local config: %v", err)
	}
	homePath := filepath.Join(home, ".config", "kitout", "kitout.yaml")
	if err := os.MkdirAll(filepath.Dir(homePath), 0o755); err != nil {
		t.Fatalf("create home config dir: %v", err)
	}
	if err := os.WriteFile(homePath, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatalf("write home config: %v", err)
	}

	_, selectErr := SelectPath("")
	if selectErr == nil {
		t.Fatal("SelectPath returned nil error, want ambiguous config error")
	}

	var ambiguous AmbiguousConfigError
	if !errors.As(selectErr, &ambiguous) {
		t.Fatalf("SelectPath error = %T %[1]v, want AmbiguousConfigError", selectErr)
	}
	wantLocal, err := filepath.Abs("kitout.yaml")
	if err != nil {
		t.Fatalf("resolve absolute local path: %v", err)
	}
	if ambiguous.LocalPath != wantLocal || ambiguous.HomePath != homePath {
		t.Fatalf("AmbiguousConfigError = %+v, want local %q and home %q", ambiguous, wantLocal, homePath)
	}
	if !strings.Contains(selectErr.Error(), "pass --config to choose one") {
		t.Fatalf("error = %q, want --config guidance", selectErr.Error())
	}
}

func TestSelectPathFallsBackToHomeConfig(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	t.Chdir(cwd)
	t.Setenv("HOME", home)

	got, err := SelectPath("")
	if err != nil {
		t.Fatalf("SelectPath returned error: %v", err)
	}
	want := filepath.Join(home, ".config", "kitout", "kitout.yaml")
	if got != want {
		t.Fatalf("SelectPath = %q, want home config %q", got, want)
	}
}

func TestLoadFileParsesValidConfig(t *testing.T) {
	configPath := writeConfigFile(t, `version: 1

brew:
  packages:
    - git
  casks:
    - ghostty

repos:
  - path: ~/code/kitout
    url: git@github.com:vwall/kitout.git
    branch: main
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	if loaded.Path != configPath {
		t.Fatalf("loaded.Path = %q, want %q", loaded.Path, configPath)
	}
	if loaded.Config.Version != CurrentVersion {
		t.Fatalf("Version = %d, want %d", loaded.Config.Version, CurrentVersion)
	}
	if got := loaded.Config.Brew.Packages[0]; got != "git" {
		t.Fatalf("first brew package = %q, want git", got)
	}
	if got := loaded.Config.Brew.Casks[0]; got != "ghostty" {
		t.Fatalf("first brew cask = %q, want ghostty", got)
	}
	if got := loaded.Config.Repos[0].Branch; got != "main" {
		t.Fatalf("repo branch = %q, want main", got)
	}
	if len(loaded.Warnings) != 0 {
		t.Fatalf("warnings = %#v, want none for preferred schema", loaded.Warnings)
	}
}

func TestLoadFileRejectsTopLevelCasks(t *testing.T) {
	configPath := writeConfigFile(t, `version: 1

casks:
  - ghostty
`)

	_, err := LoadFile(configPath)

	assertValidationError(t, err, "casks", "is not supported; move entries under brew.casks")
}

func TestLoadFileRejectsPresentTopLevelCasks(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty list", body: "casks: []\n"},
		{name: "bare key", body: "casks:\n"},
		{name: "null", body: "casks: null\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := writeConfigFile(t, "version: 1\n\n"+tt.body)

			_, err := LoadFile(configPath)

			assertValidationError(t, err, "casks", "is not supported; move entries under brew.casks")
		})
	}
}

func TestLoadFileResolvesRelativeDirectoryEntriesFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	configPath := writeConfigFileInDir(t, configDir, `version: 1

directories:
  - cache
  - var/log
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	want := []string{
		filepath.Join(configDir, "cache"),
		filepath.Join(configDir, "var", "log"),
	}
	if got := loaded.Config.Directories; !slices.Equal(got, want) {
		t.Fatalf("directories = %#v, want %#v", got, want)
	}
}

func TestLoadFileResolvesRelativeASDFToolVersionsPathsFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	configPath := writeConfigFileInDir(t, configDir, `version: 1

asdf:
  tool_versions:
    - path: home/.tool-versions
      tools:
        ruby: 3.3.6
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	want := filepath.Join(configDir, "home", ".tool-versions")
	if got := loaded.Config.ASDF.ToolVersions[0].Path; got != want {
		t.Fatalf("asdf tool_versions path = %q, want %q", got, want)
	}
}

func TestLoadFileResolvesRelativeRepoPathsFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	configPath := writeConfigFileInDir(t, configDir, `version: 1

repos:
  - path: repos/kitout
    url: git@github.com:vwall/kitout.git
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	want := filepath.Join(configDir, "repos", "kitout")
	if got := loaded.Config.Repos[0].Path; got != want {
		t.Fatalf("repo path = %q, want %q", got, want)
	}
}

func TestLoadFileResolvesRelativeCopyPathsFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	configPath := writeConfigFileInDir(t, configDir, `version: 1

copies:
  - source: codex/skills/nuxt-practices
    target: home/.codex/skills/nuxt-practices
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	wantSource := filepath.Join(configDir, "codex", "skills", "nuxt-practices")
	if got := loaded.Config.Copies[0].Source; got != wantSource {
		t.Fatalf("copy source = %q, want %q", got, wantSource)
	}
	wantTarget := filepath.Join(configDir, "home", ".codex", "skills", "nuxt-practices")
	if got := loaded.Config.Copies[0].Target; got != wantTarget {
		t.Fatalf("copy target = %q, want %q", got, wantTarget)
	}
}

func TestLoadFileResolvesRelativeSymlinkPathsFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	configPath := writeConfigFileInDir(t, configDir, `version: 1

symlinks:
  - source: dotfiles/zshrc
    target: home/.zshrc
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	wantSource := filepath.Join(configDir, "dotfiles", "zshrc")
	if got := loaded.Config.Symlinks[0].Source; got != wantSource {
		t.Fatalf("symlink source = %q, want %q", got, wantSource)
	}
	wantTarget := filepath.Join(configDir, "home", ".zshrc")
	if got := loaded.Config.Symlinks[0].Target; got != wantTarget {
		t.Fatalf("symlink target = %q, want %q", got, wantTarget)
	}
}

func TestLoadFileResolvesRelativeSymlinkGroupRootsFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	t.Chdir(configDir)
	writeConfigFileInDir(t, configDir, `version: 1

symlink_groups:
  - source_root: dotfiles/home
    target_root: home
    target_prefix: "."
    replace: true
    paths:
      - ./zshrc
      - config/ghostty
`)

	loaded, err := LoadFile("./kitout.yaml")
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	group := loaded.Config.SymlinkGroups[0]
	wantSourceRoot := filepath.Join(configDir, "dotfiles", "home")
	if group.SourceRoot != wantSourceRoot {
		t.Fatalf("source_root = %q, want %q", group.SourceRoot, wantSourceRoot)
	}
	wantTargetRoot := filepath.Join(configDir, "home")
	if group.TargetRoot != wantTargetRoot {
		t.Fatalf("target_root = %q, want %q", group.TargetRoot, wantTargetRoot)
	}
	if group.TargetPrefix != "." {
		t.Fatalf("target_prefix = %q, want %q", group.TargetPrefix, ".")
	}
	wantPaths := []string{"zshrc", filepath.Join("config", "ghostty")}
	if !slices.Equal(group.Paths, wantPaths) {
		t.Fatalf("paths = %#v, want %#v", group.Paths, wantPaths)
	}
	wantSymlinks := []Symlink{
		{Source: filepath.Join(configDir, "dotfiles", "home", "zshrc"), Target: filepath.Join(configDir, "home", ".zshrc"), Replace: true},
		{Source: filepath.Join(configDir, "dotfiles", "home", "config", "ghostty"), Target: filepath.Join(configDir, "home", ".config", "ghostty"), Replace: true},
	}
	if got := loaded.Config.ExpandedSymlinks(); !slices.Equal(got, wantSymlinks) {
		t.Fatalf("ExpandedSymlinks() = %#v, want %#v", got, wantSymlinks)
	}
}

func TestLoadFileResolvesRelativeSSHKeyPathsFromConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	configPath := writeConfigFileInDir(t, configDir, `version: 1

ssh:
  keys:
    - path: home/.ssh/id_ed25519
      type: ed25519
`)

	loaded, err := LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	want := filepath.Join(configDir, "home", ".ssh", "id_ed25519")
	if got := loaded.Config.SSH.Keys[0].Path; got != want {
		t.Fatalf("ssh key path = %q, want %q", got, want)
	}
}

func TestLoadFileRejectsCanonicalPathDuplicateResources(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	configDir := t.TempDir()
	envTarget := filepath.Join(configDir, "env-target")
	t.Setenv("KITOUT_DUP_TARGET", envTarget)

	homeTarget := filepath.Join(home, "Library", "Kitout")
	absoluteTarget := filepath.Join(configDir, "absolute", "target")
	configRelativeTarget := filepath.Join(configDir, "var", "cache")

	tests := []struct {
		name     string
		contents string
		field    string
	}{
		{
			name: "environment expansion",
			contents: `version: 1

copies:
  - source: source-a
    target: $KITOUT_DUP_TARGET
  - source: source-b
    target: $KITOUT_DUP_TARGET/.
`,
			field: "copies[1].target",
		},
		{
			name: "home expansion",
			contents: fmt.Sprintf(`version: 1

directories:
  - ~/Library/Kitout
  - %s
`, homeTarget),
			field: "directories[1]",
		},
		{
			name: "absolute clean path",
			contents: fmt.Sprintf(`version: 1

directories:
  - %s
  - %s/.
`, absoluteTarget, absoluteTarget),
			field: "directories[1]",
		},
		{
			name: "relative clean path",
			contents: `version: 1

directories:
  - var/cache
  - var/./cache
`,
			field: "directories[1]",
		},
		{
			name: "config-relative path",
			contents: fmt.Sprintf(`version: 1

directories:
  - var/cache
  - %s
`, configRelativeTarget),
			field: "directories[1]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := writeConfigFileInDir(t, configDir, tt.contents)

			_, err := LoadFile(configPath)
			if err == nil {
				t.Fatal("LoadFile returned nil error, want duplicate resource validation error")
			}
			assertValidationErrorContains(t, err, tt.field, "duplicates")
		})
	}
}

func TestLoadFileWrapsMissingFileError(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "missing.yaml")

	_, err := LoadFile(configPath)
	if err == nil {
		t.Fatal("LoadFile returned nil error, want missing-file error")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("errors.Is(err, os.ErrNotExist) = false for %v", err)
	}
	if !strings.Contains(err.Error(), "read config "+configPath) {
		t.Fatalf("error = %q, want read config path", err.Error())
	}
}

func TestLoadFileReportsInvalidYAML(t *testing.T) {
	configPath := writeConfigFile(t, "version: [\n")

	_, err := LoadFile(configPath)
	if err == nil {
		t.Fatal("LoadFile returned nil error, want parse error")
	}
	if !strings.Contains(err.Error(), "parse config "+configPath) {
		t.Fatalf("error = %q, want parse config path", err.Error())
	}
	var parseError ParseError
	if !errors.As(err, &parseError) {
		t.Fatalf("LoadFile error = %T %[1]v, want ParseError", err)
	}
}

func TestLoadFileRejectsUnknownTopLevelFields(t *testing.T) {
	configPath := writeConfigFile(t, `version: 1
unknown: true
`)

	_, err := LoadFile(configPath)
	if err == nil {
		t.Fatal("LoadFile returned nil error, want unknown-field error")
	}
	if !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("error = %q, want unknown field name", err.Error())
	}
}

func TestLoadFileRejectsUnknownNestedResourceFields(t *testing.T) {
	configPath := writeConfigFile(t, `version: 1

repos:
  - path: ~/code/kitout
    url: git@github.com:vwall/kitout.git
    remote: origin
`)

	_, err := LoadFile(configPath)
	if err == nil {
		t.Fatal("LoadFile returned nil error, want unknown-field error")
	}
	if !strings.Contains(err.Error(), "remote") {
		t.Fatalf("error = %q, want nested field name", err.Error())
	}
}

func TestLoadFileValidatesConfig(t *testing.T) {
	configPath := writeConfigFile(t, `version: 1

brew:
  packages:
    - git
    - git
`)

	_, err := LoadFile(configPath)
	if err == nil {
		t.Fatal("LoadFile returned nil error, want validation error")
	}

	var validationErrors ValidationErrors
	if !errors.As(err, &validationErrors) {
		t.Fatalf("LoadFile error = %T %[1]v, want ValidationErrors", err)
	}
	if !strings.Contains(err.Error(), "brew.packages[1] duplicates brew.packages[0] (git)") {
		t.Fatalf("error = %q, want duplicate brew package guidance", err.Error())
	}
}

func TestLoadFileRequiresSingleYAMLDocument(t *testing.T) {
	for _, suffix := range []string{"---\nversion: 1\n", "---\n", "---\nbroken: [\n"} {
		t.Run(suffix, func(t *testing.T) {
			_, err := LoadFile(writeConfigFile(t, "version: 1\n"+suffix))
			var parseError ParseError
			if !errors.As(err, &parseError) {
				t.Fatalf("LoadFile error = %v, want ParseError", err)
			}
		})
	}
	if _, err := LoadFile(writeConfigFile(t, "version: 1\n...\n# trailing comment\n")); err != nil {
		t.Fatalf("valid document terminator and comment rejected: %v", err)
	}
}

func TestLoadFileRejectsConflictingNormalizedTargetOwners(t *testing.T) {
	writers := []struct{ field, yaml string }{
		{"repos[0].path", "repos:\n  - path: ./target\n    url: https://example.com/repo.git\n"},
		{"copies[0].target", "copies:\n  - source: ./source\n    target: ./nested/../target\n"},
		{"symlinks[0].target", "symlinks:\n  - source: ./source\n    target: ./target\n"},
		{"ssh.keys[0].path", "ssh:\n  keys:\n    - path: ./target\n      type: ed25519\n"},
		{"asdf.tool_versions[0].path", "asdf:\n  tool_versions:\n    - path: ./target\n      tools:\n        nodejs: '22.0.0'\n"},
	}
	for i, first := range writers {
		for _, second := range writers[i+1:] {
			t.Run(first.field+"/"+second.field, func(t *testing.T) {
				_, err := LoadFile(writeConfigFile(t, "version: 1\n"+first.yaml+second.yaml))
				if err == nil || !strings.Contains(err.Error(), "conflicts with") || !strings.Contains(err.Error(), first.field) || !strings.Contains(err.Error(), second.field) {
					t.Fatalf("LoadFile error = %v, want both conflicting fields", err)
				}
			})
		}
	}
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)
	writeConfigFileInDir(t, dir, "version: 1\n"+writers[1].yaml+`symlink_groups:
  - source_root: ./source
    target_root: "~"
    paths: [target]
`)
	_, err := LoadFile("./kitout.yaml")
	if err == nil || !strings.Contains(err.Error(), "symlink_groups[0].paths[0] conflicts with copies[0].target") {
		t.Fatalf("LoadFile error = %v, want expanded group target conflict", err)
	}
}

func TestLoadFileRejectsSSHGeneratedPublicKeyTargetConflicts(t *testing.T) {
	for _, other := range []string{
		"copies:\n  - source: ./source\n    target: ./id.pub\n",
		"asdf:\n  tool_versions:\n    - path: ./id.pub\n      tools:\n        nodejs: '22.0.0'\n",
	} {
		_, err := LoadFile(writeConfigFile(t, "version: 1\nssh:\n  keys:\n    - path: ./id\n      type: ed25519\n"+other))
		if err == nil || !strings.Contains(err.Error(), "conflicts with") || !strings.Contains(err.Error(), "ssh.keys[0].path (public key)") {
			t.Fatalf("LoadFile error = %v, want generated public-key conflict", err)
		}
	}
	_, err := LoadFile(writeConfigFile(t, "version: 1\nssh:\n  keys:\n    - path: ./id\n      type: ed25519\n    - path: ./id.pub\n      type: ed25519\n"))
	if err == nil || !strings.Contains(err.Error(), "ssh.keys[0].path (public key) conflicts with ssh.keys[1].path") {
		t.Fatalf("LoadFile error = %v, want private/public key collision", err)
	}
}

func TestLoadFileAllowsDirectoriesAndNestedManagedTargets(t *testing.T) {
	_, err := LoadFile(writeConfigFile(t, `version: 1
directories: [./workspace, ./workspace/repo, ./copied]
repos:
  - path: ./workspace/repo
    url: https://example.com/repo.git
copies:
  - source: ./source
    target: ./copied
symlinks:
  - source: ./source
    target: ./workspace/repo/config
`))
	if err != nil {
		t.Fatalf("compatible directory declarations and nested targets rejected: %v", err)
	}
}

func writeConfigFile(t *testing.T, contents string) string {
	t.Helper()

	return writeConfigFileInDir(t, t.TempDir(), contents)
}

func writeConfigFileInDir(t *testing.T, dir, contents string) string {
	t.Helper()

	configPath := filepath.Join(dir, "kitout.yaml")
	if err := os.WriteFile(configPath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	return configPath
}
