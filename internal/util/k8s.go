/*
Copyright 2015 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package util

import (
	"context"

	k8stypes "k8s.io/apimachinery/pkg/types"
	clientset "k8s.io/client-go/kubernetes"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/gatewayapi"
)

// ParseNameNS parses a string searching a namespace and name.
func ParseNameNS(input string) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// GetNodeIPOrName returns the IP address or the name of a node in the cluster.
func GetNodeIPOrName(ctx context.Context, kubeClient clientset.Interface, name string) string {
	_ = "STUB: not implemented"
	return ""
}

// Report the external IP address of the node

// GetPodNN returns NamespacedName of pod that this process is running in.
func GetPodNN() (k8stypes.NamespacedName, error) {
	_ = "STUB: not implemented"
	return *new(k8stypes.NamespacedName), nil
}

// PodInfo contains runtime information about the pod running the Ingres controller.
type PodInfo struct {
	Name      string
	Namespace string
	NodeIP    string
	// Labels selectors of the running pod
	// This is used to search for other Ingress controller pods
	Labels map[string]string
}

// GetPodDetails returns runtime information about the pod:
// name, namespace and IP of the node where it is running.
func GetPodDetails(ctx context.Context, kubeClient clientset.Interface) (*PodInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// map of all the supported Group/Kinds for the backend. At the moment, only
// core services are supported, but to provide support to other kinds, it is
// enough to add entries to this map.
var backendRefSupportedGroupKinds = map[string]struct{}{
	"core/Service": {},
}

// IsBackendRefGroupKindSupported checks if the GroupKind of the object used as
// BackendRef for the HTTPRoute is supported.
func IsBackendRefGroupKindSupported(gatewayAPIGroup *gatewayapi.Group, gatewayAPIKind *gatewayapi.Kind) bool {
	_ = "STUB: not implemented"
	return false
}

const (
	K8sNamespaceTagPrefix      = "k8s-namespace:"
	K8sNameTagPrefix           = "k8s-name:"
	K8sUIDTagPrefix            = "k8s-uid:"
	K8sKindTagPrefix           = "k8s-kind:"
	K8sGroupTagPrefix          = "k8s-group:"
	K8sVersionTagPrefix        = "k8s-version:"
	K8sNamedRouteRuleTagPrefix = "k8s-named-route-rule:"
)

type KongTag struct {
	Prefix string
	Value  string
}

func (kt KongTag) String() string { _ = "STUB: not implemented"; return "" }

// AdditionalTagsK8sNamedRouteRule returns a slice of KongTag with the given named route rules.
// It filters out empty strings.
func AdditionalTagsK8sNamedRouteRule(optionalNamedRouteRules ...string) []KongTag {
	_ = "STUB: not implemented"
	return nil
}

// GenerateTagsForObject returns a subset of an object's metadata as a slice of prefixed string pointers.
func GenerateTagsForObject(obj client.Object, additionalTags ...KongTag) []*string {
	_ = "STUB: not implemented"

	// this should never happen in practice, but it happen in some unit tests
	// in those cases, the nil object has no tags
	return nil
}
