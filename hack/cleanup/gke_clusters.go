package main

import (
	"context"
	"time"

	container "cloud.google.com/go/container/apiv1"
	"github.com/go-logr/logr"
)

const timeUntilClusterOrphaned = time.Hour

func cleanupGKEClusters(ctx context.Context, log logr.Logger) error {
	_ = "STUB: not implemented"
	return nil
}

func deleteCluster(ctx context.Context, mgrc *container.ClusterManagerClient, project, location, name string) error {
	_ = "STUB: not implemented"
	return nil
}

func findOrphanedClusters(ctx context.Context, log logr.Logger, mgrc *container.ClusterManagerClient) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
