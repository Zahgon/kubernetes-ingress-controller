package e2e

import (
	"testing"

	"cloud.google.com/go/container/apiv1/containerpb"
	"github.com/kong/kubernetes-testing-framework/pkg/clusters"
)

const (
	gkeTestClusterLabel = "test-cluster"
	gkeLabelValueTrue   = "true"
)

// IsGKETestCluster tells if the GKE cluster has been created for test purposes.
func IsGKETestCluster(cluster *containerpb.Cluster) bool { _ = "STUB: not implemented"; return false }

func gkeTestClusterLabels() map[string]string { _ = "STUB: not implemented"; return nil }

func logClusterInfo(t *testing.T, cluster clusters.Cluster) { _ = "STUB: not implemented"; return }
