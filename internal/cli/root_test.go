package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/akira-toriyama/grove/internal/version"
)

func runCaptured(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var o, e bytes.Buffer
	oldOut, oldErr := out, errOut
	out, errOut = &o, &e
	t.Cleanup(func() { out, errOut = oldOut, oldErr })
	code = run(args)
	return code, o.String(), e.String()
}

func TestVersionFlag(t *testing.T) {
	code, stdout, stderr := runCaptured(t, "--version")
	if code != int(CodeOK) {
		t.Fatalf("grove --version: exit %d, want %d (stderr %q)", code, CodeOK, stderr)
	}
	if want := "grove " + version.Resolve().String() + "\n"; stdout != want {
		t.Errorf("grove --version: stdout %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("grove --version: stderr %q, want empty", stderr)
	}
}

func TestBadInvocationIsUsageError(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"unknown command", []string{"nope"}, `unknown command "nope"`},
		{"unknown flag", []string{"--nope"}, "unknown flag: --nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runCaptured(t, tc.args...)
			if code != int(CodeUsage) {
				t.Fatalf("grove %q: exit %d, want %d (stdout %q)", tc.args, code, CodeUsage, stdout)
			}
			if stdout != "" {
				t.Errorf("grove %q: stdout %q, want empty", tc.args, stdout)
			}
			if !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("grove %q: stderr %q, want it to contain %q", tc.args, stderr, tc.wantErr)
			}
		})
	}
}
