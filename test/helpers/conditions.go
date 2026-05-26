package helpers

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// TODO: for now this can stay here but ideally we'd use a common package for this
// and github.com/kong/kubernetes-ingress-controller/v3/test/interla/helpers.
// At the moment we can't use the test/internal package in e.g. internal/controllers
// package because of how the internal packages work.
// This might require a separate PR that will reorder code and put it in a top
// level internal package instead of test/internal.

// HTTPRouteEventuallyContainsConditions returns a predicate function that can be
// used with assert.Eventually or require.Eventually in order to check - via the
// provided client - that the HTTPRoute with the NamespacedName as provided in
// the arguments, does indeed contain the provied conditions in the status.
func HTTPRouteEventuallyContainsConditions(ctx context.Context, t *testing.T, client ctrlclient.Client, nn k8stypes.NamespacedName, conds ...metav1.Condition) func() bool {
	_ = "STUB: not implemented"
	return nil
}

// No point in continuing if connection is down.

func HTTPRouteEventuallyNotContainsConditions(ctx context.Context, t *testing.T, client ctrlclient.Client, nn k8stypes.NamespacedName, conds ...metav1.Condition) func() bool {
	_ = "STUB: not implemented"
	return nil
}

// No point in continuing if connection is down.
