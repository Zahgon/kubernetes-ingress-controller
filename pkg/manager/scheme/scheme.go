package scheme

import (
	"k8s.io/apimachinery/pkg/runtime"
)

var kicScheme *runtime.Scheme = initScheme()

func initScheme() *runtime.Scheme { _ = "STUB: not implemented"; return nil }

// Get returns a scheme aware of all types the manager can interact with.
func Get() *runtime.Scheme { _ = "STUB: not implemented"; return nil }
