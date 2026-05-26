package diagnostics

import (
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/fallback"
)

// mapFallbackCacheMetadataIntoFallbackResponse maps the generated cache metadata into a FallbackResponse.
func mapFallbackCacheMetadataIntoFallbackResponse(m mo.Option[fallback.GeneratedCacheMetadata]) FallbackResponse {
	_ = "STUB: not implemented"
	return *new(FallbackResponse)
}
