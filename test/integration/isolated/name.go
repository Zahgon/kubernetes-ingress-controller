//go:build integration_tests

package isolated

import (
	"testing"
)

// NameFromT returns a name suitable for use in Kubernetes resources for a given test.
// This is used e.g. when setting kong addon's name.
func NameFromT(t *testing.T) string { _ = "STUB: not implemented"; return "" }
