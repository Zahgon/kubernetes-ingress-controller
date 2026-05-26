package mocks

import (
	"sync"
	"testing"
	"time"

	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/sendconfig"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/diagnostics"
)

const mockUpdateReturnedConfigSize = 22

// UpdateStrategyResolver is a mock implementation of sendconfig.UpdateStrategyResolver.
type UpdateStrategyResolver struct {
	updateCalledForURLs       []string
	lastUpdatedContentForURLs map[string]sendconfig.ContentWithHash
	errorsToReturnOnUpdate    map[string][]error
	lock                      sync.RWMutex
}

func NewUpdateStrategyResolver() *UpdateStrategyResolver { _ = "STUB: not implemented"; return nil }

// ResolveUpdateStrategy returns a mocked UpdateStrategy that will track which URLs were called.
func (f *UpdateStrategyResolver) ResolveUpdateStrategy(c sendconfig.UpdateClient, _ *diagnostics.Client) sendconfig.UpdateStrategy {
	_ = "STUB: not implemented"
	return *new(sendconfig.UpdateStrategy)
}

// ReturnErrorOnUpdate will cause the mockUpdateStrategy with a given Admin API URL to return an error on Update().
// Errors will be returned following FIFO order. Each call to this function adds a new error to the queue.
func (f *UpdateStrategyResolver) ReturnErrorOnUpdate(url string) { _ = "STUB: not implemented"; return }

// ReturnSpecificErrorOnUpdate will cause the mockUpdateStrategy with a given Admin API URL to return a specific error
// on Update() call. Errors will be returned following FIFO order. Each call to this function adds a new error to the queue.
func (f *UpdateStrategyResolver) ReturnSpecificErrorOnUpdate(url string, err error) {
	_ = "STUB: not implemented"
	return
}

// GetUpdateCalledForURLs returns the called URLs.
func (f *UpdateStrategyResolver) GetUpdateCalledForURLs() []string {
	_ = "STUB: not implemented"
	return nil
}

// LastUpdatedContentForURL returns the last updated content for the given URL.
func (f *UpdateStrategyResolver) LastUpdatedContentForURL(url string) (sendconfig.ContentWithHash, bool) {
	_ = "STUB: not implemented"
	return *new(sendconfig.ContentWithHash), false
}

// AssertUpdateCalledForURLs asserts that the mockUpdateStrategy was called for the given URLs.
func (f *UpdateStrategyResolver) AssertUpdateCalledForURLs(t *testing.T, urls []string, msgAndArgs ...any) {
	_ = "STUB: not implemented"
	return
}

// AssertUpdateCalledForURLsWithGivenCount asserts that Update was called for the given URLs with the given count.
func (f *UpdateStrategyResolver) AssertUpdateCalledForURLsWithGivenCount(t *testing.T, urlToCount map[string]int, msgAndArgs ...any) {
	_ = "STUB: not implemented"
	return
}

// AssertNoUpdateCalled asserts that no Update was not called.
func (f *UpdateStrategyResolver) AssertNoUpdateCalled(t *testing.T) {
	_ = "STUB: not implemented"
	return
}

// EventuallyGetLastUpdatedContentForURL waits for the given URL to be called and returns the last updated content.
func (f *UpdateStrategyResolver) EventuallyGetLastUpdatedContentForURL(
	t *testing.T, url string, waitTime, waitTick time.Duration, msgAndArgs ...any,
) sendconfig.ContentWithHash {
	_ = "STUB: not implemented"
	return *new(sendconfig.ContentWithHash)
}

// updateCalledForURLCallback returns a function that will be called when the mockUpdateStrategy is called.
// That enables us to track which URLs were called.
func (f *UpdateStrategyResolver) updateCalledForURLCallback(url string) func(sendconfig.ContentWithHash) (mo.Option[int], error) {
	_ = "STUB: not implemented"
	return nil
}
