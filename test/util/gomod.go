package util

// DependencyModuleVersion returns the version of the dependency module based on the project's go.mod file.
func DependencyModuleVersion(dep string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// If there's a replace directive, use the replace version.

// Otherwise, use the require version.

// If the module is not found, return an error.

// DependencyModuleVersionGit returns the version of the dependency module based on the project's go.mod file
// and returns it in git compatible format, instead of go.mod one.
func DependencyModuleVersionGit(dep string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// NOTE: When we rely on a pseudo-version (e.g. `v1.1.1-0.20250217181409-44e5ddce290d`),
// we need to extract the commit hash from it to use it in the GitHub API.
// When version is set to a tag (e.g. `v1.1.1`), we could use it against the /commits
// endpoint as well but there's no need for that as we can use the tag directly.

// The same logic as in scripts/generate-crd-kustomize.sh:11:18

// If there are 2 or more hyphens, extract the part after the last hyphen as
// that's a git commit hash (e.g. `v1.1.1-0.20250217181409-44e5ddce290d`).

// GetHashFromPseudoVersion extracts the commit hash from a pseudo version string.
// It returns the hash and a boolean indicating whether the provided string
// is a valid pseudo version.
func GetHashFromPseudoVersion(pseudoVersion string) (string, bool) {
	_ = "STUB: not implemented"
	return "", false
}

// Remove leading 'v' if present

// The pseudo version is expected to be in the format:
// v1.1.1-0.20250217181409-44e5ddce290d
// We need to extract the last part after the last hyphen.
