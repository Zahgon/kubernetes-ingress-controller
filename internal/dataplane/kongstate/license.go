package kongstate

import (
	"github.com/kong/go-kong/kong"
)

// License represents the license object in Kong.
type License struct {
	kong.License
}

// SanitizedCopy returns a shallow copy with sensitive values redacted best-effort.
func (l License) SanitizedCopy() License { _ = "STUB: not implemented"; return *new(License) }
