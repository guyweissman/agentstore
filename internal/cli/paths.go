package cli

import (
	"fmt"
	"strings"
)

// Paths a user works with belong to one of two namespaces, and the CLI phrases
// each differently. These functions are the single render/parse boundary between
// the canonical form and what a human sees and types — so changing how a
// namespace is phrased is a change here, not a hunt across every command.
//
//   - Working-tree paths name files in the local checkout (add, rm, checkout,
//     and the output of status/log/show/diff). Shown git-style: repo-relative,
//     no leading slash (strategy/icp.md).
//   - Store paths name addresses in the repo's canonical namespace (grant,
//     revoke, permissions, watch). Shown /-rooted (/strategy/*).
//
// Canonical store paths are /-rooted everywhere internally — the DB and the wire
// protocol — regardless of how the CLI phrases them. A future store-namespace
// classifier (e.g. "store:/strategy") would be a one-line change in storeDisplay
// and parseStorePath, with no change to storage or the protocol.

// worktreeDisplay renders a canonical store path as a working-tree path:
// repo-root-relative with the leading slash removed.
func worktreeDisplay(canonical string) string {
	return strings.TrimPrefix(canonical, "/")
}

// storeDisplay renders a canonical store path for the store namespace. It is
// /-rooted today; a future classifier would be applied here.
func storeDisplay(canonical string) string {
	return canonical
}

// parseStorePath normalizes user input that names a store-namespace path or
// pattern (grant, revoke, permissions, watch) to its canonical /-rooted form.
// Store paths are /-rooted; a future classifier would be accepted and stripped
// here. Pattern validation (wildcards, etc.) remains the server's job.
func parseStorePath(input string) (string, error) {
	if !strings.HasPrefix(input, "/") {
		return "", fmt.Errorf("%q is not a store path — store paths are /-rooted (e.g. /strategy)", input)
	}
	return input, nil
}
