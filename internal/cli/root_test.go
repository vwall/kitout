package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelpFlags(t *testing.T) {
	for _, command := range []string{"", "apply", "context", "doctor", "explain", "init", "status", "upgrade", "version"} {
		for _, help := range []string{"-h", "--help"} {
			args := []string{help}
			want := "Commands:"
			if command != "" {
				args = []string{command, help}
				want = "Usage of " + command + ":"
			}
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				code := Run(args, nil, &stdout, &stderr)
				if code != exitOK || stderr.Len() != 0 || !strings.Contains(stdout.String(), want) {
					t.Fatalf("exit = %d, stdout = %q, stderr = %q, want successful help containing %q on stdout", code, stdout.String(), stderr.String(), want)
				}
			})
		}
	}
}

func TestInvalidFlags(t *testing.T) {
	for _, args := range [][]string{{"--unknown"}, {"status", "--unknown"}, {"apply", "--config"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(args, nil, &stdout, &stderr)
			if code != exitValidation || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want validation failure on stderr", code, stdout.String(), stderr.String())
			}
		})
	}
}
