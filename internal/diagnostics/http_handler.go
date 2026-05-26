package diagnostics

import (
	"net/http"

	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/fallback"
)

const (
	// diffHashQuery is the query parameter used to request a specific diff by hash from the /diff-report endpoint.
	diffHashQuery = "hash"
)

// Provider is an interface representing a provider of config diagnostics data (e.g. config dumps, diffs).
type Provider interface {
	LastSuccessfulConfigDump() (file.Content, string, bool)
	LastFailedConfigDump() (file.Content, string, bool)
	LastErrorBody() ([]byte, bool)

	CurrentFallbackCacheMetadata() mo.Option[fallback.GeneratedCacheMetadata]

	LastConfigDiffHash() string
	ConfigDiffByHash(string) (ConfigDiff, bool)
	AvailableConfigDiffsHashes() []DiffIndex
}

// HTTPHandler is a handler for the config diagnostics HTTP endpoints.
type HTTPHandler struct {
	diagnosticsProvider   Provider
	dumpsIncludeSensitive bool
	mux                   *http.ServeMux
}

func NewConfigDiagnosticsHTTPHandler(diagnosticsProvider Provider, dumpsIncludeSensitive bool) *HTTPHandler {
	_ = "STUB: not implemented"
	return nil
}

func (h *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *HTTPHandler) handleLastValidConfig(rw http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *HTTPHandler) handleLastFailedConfig(rw http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *HTTPHandler) handleCurrentFallback(rw http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *HTTPHandler) handleLastErrBody(rw http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *HTTPHandler) handleDiffReport(rw http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// GDR has no notion of sensitive data, so its raw diffs will include credentials and certificates when they
// change. We could make this fancier by walking through the entity types to exclude them if sensitive is not
// enabled, but would need to maintain a list of such types. Filter would probably happen on the producer (DB
// update strategy) side, since that'h where we currently filter for the dump.
