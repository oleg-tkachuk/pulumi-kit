package ci

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// npmManifest pins the release tooling; npmLock is what `npm ci` in
	// release.yml installs from.
	npmManifest = "package.json"
	npmLock     = "package-lock.json"

	// lockRootPackage is the key the lock records the manifest's own
	// dependencies under, and lockInstallPrefix the one before each installed
	// package's name. Both are npm's lockfile v3 layout.
	lockRootPackage   = ""
	lockInstallPrefix = "node_modules/"
)

// TestNpmLock_MatchesTheManifest holds package-lock.json to package.json.
//
// `npm ci` refuses a lock that disagrees with the manifest, and it runs only
// in the release workflow, after the merge. A pull request that moves a pin
// without its lock is therefore green, and the first sign is a release that
// was never cut.
func TestNpmLock_MatchesTheManifest(t *testing.T) {
	t.Parallel()

	var manifest struct {
		DevDependencies map[string]string `json:"devDependencies"`
	}
	readJSON(t, npmManifest, &manifest)
	require.NotEmpty(t, manifest.DevDependencies, "%s pins no release tooling", npmManifest)

	var lock struct {
		Packages map[string]struct {
			Version         string            `json:"version"`
			DevDependencies map[string]string `json:"devDependencies"`
		} `json:"packages"`
	}
	readJSON(t, npmLock, &lock)

	assert.Equal(t, manifest.DevDependencies, lock.Packages[lockRootPackage].DevDependencies,
		"%s records other dependencies than %s declares", npmLock, npmManifest)

	// The manifest pins exact versions, so the installed one must equal it.
	for name, pinned := range manifest.DevDependencies {
		installed, ok := lock.Packages[lockInstallPrefix+name]
		if assert.True(t, ok, "%s does not install %s", npmLock, name) {
			assert.Equal(t, pinned, installed.Version, "%s installs another %s than %s pins", npmLock, name, npmManifest)
		}
	}
}

// readJSON decodes a file at the repository root.
func readJSON(t *testing.T, name string, into any) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("..", "..", name))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, into), name)
}
