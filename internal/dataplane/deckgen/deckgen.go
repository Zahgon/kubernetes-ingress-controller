package deckgen

import (
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/kong/go-kong/kong"
	"github.com/kong/go-kong/kong/custom"
)

// GenerateSHA generates a SHA256 checksum of targetContent, with the purpose
// of change detection.
func GenerateSHA(targetContent *file.Content, customEntities map[string][]custom.Object) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Calculate SHA including the custom entities.

// GetFCertificateFromKongCert converts a kong.Certificate to a file.FCertificate.
func GetFCertificateFromKongCert(kongCert kong.Certificate) file.FCertificate {
	_ = "STUB: not implemented"
	return *new(file.FCertificate)
}

func getCertsSNIs(kongCert kong.Certificate) []kong.SNI { _ = "STUB: not implemented"; return nil }

// PluginString returns a string representation of a FPlugin suitable as a sorting key.
//
// Deprecated. To be replaced by a predicate that compares two FPlugins.
func PluginString(plugin file.FPlugin) string { _ = "STUB: not implemented"; return "" }

// IsContentEmpty returns true if the content is considered empty.
// This ignores meta fields like FormatVersion and Info.
func IsContentEmpty(content *file.Content) bool { _ = "STUB: not implemented"; return false }
