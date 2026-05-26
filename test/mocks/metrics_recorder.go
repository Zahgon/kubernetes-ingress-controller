package mocks

import (
	"time"

	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/metrics"
)

// MetricsRecorder is a mock implementation of metrics.Recorder.
type MetricsRecorder struct{}

func (m MetricsRecorder) RecordPushFailure(metrics.Protocol, time.Duration, mo.Option[int], string, int, error) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordPushSuccess(metrics.Protocol, time.Duration, mo.Option[int], string) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordFallbackPushSuccess(metrics.Protocol, time.Duration, mo.Option[int], string) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordFallbackPushFailure(metrics.Protocol, time.Duration, mo.Option[int], string, int, error) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordProcessedConfigSnapshotCacheHit() { _ = "STUB: not implemented"; return }

func (m MetricsRecorder) RecordProcessedConfigSnapshotCacheMiss() {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordTranslationFailure(time.Duration) { _ = "STUB: not implemented"; return }

func (m MetricsRecorder) RecordTranslationBrokenResources(int) { _ = "STUB: not implemented"; return }

func (m MetricsRecorder) RecordTranslationSuccess(time.Duration) { _ = "STUB: not implemented"; return }

func (m MetricsRecorder) RecordFallbackTranslationBrokenResources(int) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordFallbackTranslationFailure(time.Duration) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordFallbackTranslationSuccess(time.Duration) {
	_ = "STUB: not implemented"
	return
}

func (m MetricsRecorder) RecordFallbackCacheGenerationDuration(time.Duration, error) {
	_ = "STUB: not implemented"
	return
}
