package helpers

import (
	"context"
	"testing"
	"time"

	"github.com/kong/kubernetes-testing-framework/pkg/clusters"
	appsv1 "k8s.io/api/apps/v1"
)

const (
	kongComponentRolloutTimeout = 7 * time.Minute
)

// WaitForDeploymentRollout waits for the deployment to roll out in the cluster. It fails the test if the deployment
// doesn't roll out in time.
func WaitForDeploymentRollout(ctx context.Context, t *testing.T, cluster clusters.Cluster, namespace, name string) {
	_ = "STUB: not implemented"
	return
}

// allUpdatedReplicasRolledOutAndReady ensures that all updated replicas are rolled out and ready. It is to make sure
// that the deployment rollout is finished and all the new replicas are ready to serve traffic before we proceed with
// the test. It returns an error with a reason if the deployment is not ready yet.
func allUpdatedReplicasRolledOutAndReady(d *appsv1.Deployment) error {
	_ = "STUB: not implemented"
	return nil
}
