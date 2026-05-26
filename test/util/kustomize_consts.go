package util

import (
	"github.com/samber/lo"
)

const (
	kubernetesConfigurationModulePath = "github.com/kong/kubernetes-configuration"
)

var (
	kongRBACsKustomize        = initKongRBACsKustomizePath()
	kongGatewayRBACsKustomize = initKongGatewayRBACsKustomizePath()
	kongCRDsRBACsKustomize    = initKongCRDsRBACsKustomizePath()

	kubernetesConfigurationModuleVersion = lo.Must(DependencyModuleVersionGit(kubernetesConfigurationModulePath + "/v2"))
	kongCRDsKustomize                    = initKongConfigurationCRDs()
	kongIncubatorCRDsKustomize           = initKongIncubatorCRDsKustomizePath()
)

func initKongIncubatorCRDsKustomizePath() string { _ = "STUB: not implemented"; return "" }

func initKongRBACsKustomizePath() string { _ = "STUB: not implemented"; return "" }

func initKongGatewayRBACsKustomizePath() string { _ = "STUB: not implemented"; return "" }

func initKongCRDsRBACsKustomizePath() string { _ = "STUB: not implemented"; return "" }

func initKongConfigurationCRDs() string { _ = "STUB: not implemented"; return "" }

func ensureDirExists(dir string) { _ = "STUB: not implemented"; return }

func getRepoRoot() (string, error) { _ = "STUB: not implemented"; return "", nil }

// Number of ../ depends on the path of this file.
