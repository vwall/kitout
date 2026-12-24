package resources

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/vwall/kitout/internal/engine"
)

func TestSymlinkStatusSatisfiedWhenTargetPointsToSource(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	target := filepath.Join(t.TempDir(), "target")
	if err := os.Symlink(source, target); err != nil {
		t.Fatalf("Symlink returned error: %v", err)
	}
	resource := NewSymlink(source, target, false)

	result, err := resource.Status(context.Background())
	if err != nil {
		t.Fatalf("Status returned error: %v", err)
	}

	expectStatus(t, result, resource.ID(), symlinkType, engine.StateSatisfied, "symlink is correct")
}

func TestSymlinkStatusAcceptsEquivalentRelativeLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, ".zshrc")
	if err := os.Symlink("zshrc", target); err != nil {
		t.Fatal(err)
	}
	resource := NewSymlink(filepath.Join(dir, "zshrc"), target, false)
	result, err := resource.Status(t.Context())
	if err != nil || result.State != engine.StateSatisfied {
		t.Fatalf("expected the relative link to be satisfied, got %+v, %v", result, err)
	}
}

func TestSymlinkStatusChecksRelativeLinkBeforeCleaningParentTraversal(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "zshrc")
	if err := os.WriteFile(source, []byte("expected"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, ".zshrc")
	if err := os.Symlink("nested/../zshrc", target); err != nil {
		t.Fatal(err)
	}
	resource := NewSymlink(source, target, false)
	if result, err := resource.Status(t.Context()); err != nil || result.State != engine.StateChanged {
		t.Fatalf("expected broken link to need repair, got %+v, %v", result, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if result, err := resource.Status(t.Context()); err != nil || result.State != engine.StateSatisfied {
		t.Fatalf("expected working link to be satisfied, got %+v, %v", result, err)
	}
}

func TestSymlinkStatusMissingWhenTargetDoesNotExist(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	target := filepath.Join(t.TempDir(), "target")
	resource := NewSymlink(source, target, false)

	result, err := resource.Status(context.Background())
	if err != nil {
		t.Fatalf("Status returned error: %v", err)
	}

	expectStatus(t, result, resource.ID(), symlinkType, engine.StateMissing, "symlink is missing")
}

func TestSymlinkStatusChangedWhenTargetPointsElsewhere(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	other := filepath.Join(dir, "other")
	target := filepath.Join(dir, "target")
	if err := os.Symlink(other, target); err != nil {
		t.Fatalf("Symlink returned error: %v", err)
	}
	resource := NewSymlink(source, target, false)

	result, err := resource.Status(context.Background())
	if err != nil {
		t.Fatalf("Status returned error: %v", err)
	}

	expectStatus(t, result, resource.ID(), symlinkType, engine.StateChanged, "symlink points elsewhere")
}

func TestSymlinkStatusFailedWhenTargetIsFileAndReplaceFalse(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("existing"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
	resource := NewSymlink("source", target, false)

	result, err := resource.Status(context.Background())
	if err != nil {
		t.Fatalf("Status returned error: %v", err)
	}

	expectStatus(t, result, resource.ID(), symlinkType, engine.StateFailed, "target exists and replacement is not allowed")
}

func TestSymlinkApplyCreatesMissingTarget(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	target := filepath.Join(t.TempDir(), "target")
	resource := NewSymlink(source, target, false)

	result, err := resource.Apply(context.Background())
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	expectApply(t, result, resource.ID(), symlinkType, "create", true, "created symlink")
	link, err := os.Readlink(target)
	if err != nil {
		t.Fatalf("Readlink returned error: %v", err)
	}
	if link != source {
		t.Fatalf("Readlink = %q, want %q", link, source)
	}
}

func TestSymlinkApplyIsIdempotentWhenTargetIsCorrect(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	target := filepath.Join(t.TempDir(), "target")
	if err := os.Symlink(source, target); err != nil {
		t.Fatalf("Symlink returned error: %v", err)
	}
	resource := NewSymlink(source, target, false)

	result, err := resource.Apply(context.Background())
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	expectApply(t, result, resource.ID(), symlinkType, "noop", false, "symlink already correct")
}

func TestSymlinkApplyFailsWithoutReplace(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	other := filepath.Join(dir, "other")
	target := filepath.Join(dir, "target")
	if err := os.Symlink(other, target); err != nil {
		t.Fatalf("Symlink returned error: %v", err)
	}
	resource := NewSymlink(source, target, false)

	result, err := resource.Apply(context.Background())
	if !containsError(err, "replacement is not allowed") {
		t.Fatalf("Apply error = %v, want replacement guidance", err)
	}

	expectApply(t, result, resource.ID(), symlinkType, "fail", false, err.Error())
}

func TestSymlinkApplyReplacesTargetWhenAllowed(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	other := filepath.Join(dir, "other")
	target := filepath.Join(dir, "target")
	if err := os.Symlink(other, target); err != nil {
		t.Fatalf("Symlink returned error: %v", err)
	}
	resource := NewSymlink(source, target, true)

	result, err := resource.Apply(context.Background())
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	expectApply(t, result, resource.ID(), symlinkType, "replace", true, "replaced symlink")
	link, err := os.Readlink(target)
	if err != nil {
		t.Fatalf("Readlink returned error: %v", err)
	}
	if link != source {
		t.Fatalf("Readlink = %q, want %q", link, source)
	}
}

func TestSymlinkApplyNeverReplacesItsOwnSource(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	if err := os.WriteFile(source, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(dir, alias); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(source, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{source, filepath.Join(alias, "source"), link} {
		resource := NewSymlink(path, source, true)
		if status, _ := resource.Status(t.Context()); status.State != engine.StateFailed {
			t.Fatalf("expected failed status for %q, got %+v", path, status)
		}
		if result, err := resource.Apply(t.Context()); err == nil || result.Changed {
			t.Fatalf("expected replacement to fail for %q, got %+v, %v", path, result, err)
		}
		if data, err := os.ReadFile(source); err != nil || string(data) != "original" {
			t.Fatalf("source changed after apply: %q, %v", data, err)
		}
	}
}

func TestSymlinkDryRunPlanDoesNotCreateTarget(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	target := filepath.Join(t.TempDir(), "target")
	resource := NewSymlink(source, target, false)

	plan := engine.NewPlanner().Build(context.Background(), []engine.Resource{resource})

	if plan.Items[0].Action != engine.ActionApply {
		t.Fatalf("Action = %q, want %q", plan.Items[0].Action, engine.ActionApply)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("Lstat(%q) error = %v, want path to remain missing", target, err)
	}
}
