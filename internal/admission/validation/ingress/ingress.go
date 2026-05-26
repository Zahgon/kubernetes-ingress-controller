package ingress

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kong/go-kong/kong"
	netv1 "k8s.io/api/networking/v1"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/translator/subtranslator"
	"github.com/kong/kubernetes-ingress-controller/v3/internal/store"
)

type routeValidator interface {
	Validate(context.Context, *kong.Route) (bool, string, error)
}

func ValidateIngress(
	ctx context.Context,
	routesValidator routeValidator,
	translatorFeatures translator.FeatureFlags,
	ingress *netv1.Ingress,
	logger logr.Logger,
	storer store.Storer,
) (bool, string, error) {
	_ = "STUB: not implemented"
	//nolint:prealloc
	return false, "", nil
}

// Validate by using feature of Kong Gateway.

// Collect failures from the translation.

// ingressToKongRoutesForValidation converts Ingress to Kong Routes that can be validated by Kong Gateway,
// discards everything else that is not needed for validation.
func ingressToKongRoutesForValidation(
	translatorFeatures translator.FeatureFlags,
	ingress *netv1.Ingress,
	failuresCollector subtranslator.FailuresCollector,
	logger logr.Logger,
	storer store.Storer,
) []kong.Route {
	_ = "STUB: not implemented"
	return nil
}

// It's irrelevant for validation.
