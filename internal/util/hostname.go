package util

import (
	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// HostnamesIntersect checks if the hostnameA and hostnameB have an intersection.
// To perform this check, the function HostnamesMatch is called twice swapping the
// parameters and using first hostnameA as a mask, then hostnameB.
// If there is at least one match, the hostnames intersect.
func HostnamesIntersect[H1, H2 gatewayapi.HostnameT](hostnameA H1, hostnameB H2) bool {
	_ = "STUB: not implemented"
	return false
}

// HostnamesMatch checks that the hostnameB matches the hostnameA. HostnameA is treated as mask
// to be checked against the hostnameB.
func HostnamesMatch(hostnameA, hostnameB string) bool {
	_ = "STUB: not implemented"
	// the hostnames are in the form of "foo.bar.com"; split them
	// in a slice of substrings
	return false
}

// iterate over the parts of both the hostnames

// if the current part of B is a wildcard, we need to find the first
// A part that matches with the following B part

// if no match was found, the hostnames don't match

// check if at least on of the current parts are a wildcard; if so, continue

// reset the wildcard  variables

// if the current a part is different from the b part, the hostnames are incompatible
