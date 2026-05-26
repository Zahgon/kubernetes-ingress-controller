package containers

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

const (
	// postgresImage is the default image used for the Postgres container.
	postgresImage = "postgres:16-alpine"

	// postgresUser is the default user for the Postgres container.
	postgresUser = "postgres"

	// postgresPassword is the default password for the Postgres container.
	postgresPassword = "pass"

	// postgresDatabase is the default database for the Postgres container.
	postgresDatabase = "kong"

	// postgres is the default port for the Postgres container.
	postgresPort = 5432

	// postgresContainerNetworkAlias is the hostname alias for the Postgres container.
	postgresContainerNetworkAlias = "db"
)

type Postgres struct {
	container testcontainers.Container
}

func NewPostgres(ctx context.Context, t *testing.T, net *testcontainers.DockerNetwork) *Postgres {
	_ = "STUB: not implemented"
	return nil
}

//nolint:contextcheck
// If the container is already terminated, we don't need to terminate it again.

// runKongDBMigrations runs the Kong migrations bootstrap command in a container against a Postgres database container.
func runKongDBMigrations(ctx context.Context, t *testing.T, networkName string) {
	_ = "STUB: not implemented"
	// Run Kong migrations bootstrap command in a container.
	return
}

// Wait for migrations to finish successfully (status == "exited" and exit code == 0).
