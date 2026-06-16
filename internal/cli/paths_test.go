package cli

import (
	"path/filepath"
	"testing"

	"github.com/guyweissman/agentstore/internal/workspace"
)

func TestWorktreeDisplay(t *testing.T) {
	cases := map[string]string{
		"/strategy/icp.md": "strategy/icp.md",
		"/a.md":            "a.md",
		"/deep/nested/x":   "deep/nested/x",
		"/":                "",
	}
	for in, want := range cases {
		if got := worktreeDisplay(in); got != want {
			t.Errorf("worktreeDisplay(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStoreDisplay(t *testing.T) {
	// Store paths are shown /-rooted, unchanged from canonical.
	for _, p := range []string{"/strategy", "/strategy/*", "/"} {
		if got := storeDisplay(p); got != p {
			t.Errorf("storeDisplay(%q) = %q, want %q", p, got, p)
		}
	}
}

func TestParseStorePath(t *testing.T) {
	ok := []string{"/strategy", "/strategy/*", "/customers/sanitized", "/"}
	for _, p := range ok {
		if got, err := parseStorePath(p); err != nil || got != p {
			t.Errorf("parseStorePath(%q) = (%q, %v), want (%q, nil)", p, got, err, p)
		}
	}
	bad := []string{"strategy", "./strategy", "", "strategy/*"}
	for _, p := range bad {
		if _, err := parseStorePath(p); err == nil {
			t.Errorf("parseStorePath(%q) = nil error, want rejection", p)
		}
	}
}

// TestWorktreeDisplayRoundTrip proves the actual fix: what `log`/`status`/`show`
// print (a worktree-display path) is a valid working-tree path that resolves
// back to the same canonical store path when fed to add/rm/checkout. Without
// this, pasting log output into a write command is the bug we set out to fix.
func TestWorktreeDisplayRoundTrip(t *testing.T) {
	root := t.TempDir()
	for _, canonical := range []string{"/strategy/icp.md", "/a.md", "/deep/nested/x.md"} {
		disp := worktreeDisplay(canonical)
		// Simulate the user pasting the displayed path into a command run at the
		// repo root: join under root, then convert back through the input path.
		got, err := workspace.StorePath(root, filepath.Join(root, disp))
		if err != nil {
			t.Fatalf("StorePath(%q) errored: %v", disp, err)
		}
		if got != canonical {
			t.Errorf("round-trip of %q: displayed %q, resolved back to %q", canonical, disp, got)
		}
	}
}
