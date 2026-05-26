package main

import (
	"github.com/samber/lo"
)

type cacheStoreSupportedType struct {
	// Type is the name of the type that the store supports (e.g. Ingress, Service, etc.).
	Type string

	// Package is the package name of the type (e.g. gatewayapi, netv1, etc.).
	Package string

	// KeyFunc is a function to be used as the type's store's KeyFunc.
	// Defaults to `namespacedKeyFunc` if not provided.
	KeyFunc string

	// StoreField is the name of the field in the CacheStores struct that holds the cache store.
	// Optional: if not provided, the field name will be the same as the type name.
	StoreField string
}

const (
	clusterWideKeyFunc string = "clusterWideKeyFunc"
)

func main() {
	lo.Must0(renderTemplate(cacheStoresTemplate, cacheStoresOutputFile))
	lo.Must0(renderTemplate(cacheStoresTestTemplate, cacheStoresTestOutputFile))
}

func renderTemplate(templateContent string, outputFile string) error {
	_ = "STUB: not implemented"
	return nil
}
