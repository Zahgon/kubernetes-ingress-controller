package helpers

import (
	"sync"
	"testing"
)

var freePortLock = sync.Mutex{}

// GetFreePort asks the kernel for a free open port that is ready to use.
// On top of that, it also makes sure that the port hasn't been used in the current test run yet to reduce
// chances of a race condition in parallel tests.
func GetFreePort(t *testing.T) int { _ = "STUB: not implemented"; return 0 }

// Get a random free port, but do not use it yet...

// ... First, check if the port has been used in this test run already to reduce chances of a race condition.

// The port hasn't been used in this test run - we can use it. It was stored in usedPorts, so it will not be
// used again during this test run.

// Otherwise, the port was used in this test run. We need to get another one.

// userPorts keeps track of ports that were used in the current test run.
var usedPorts sync.Map
