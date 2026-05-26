// Package rootcmd implements the cobra.Command that manages the controller manager lifecycle.
package rootcmd

import (
	"github.com/spf13/cobra"
)

// Execute is the entry point to the controller manager.
func Execute() { _ = "STUB: not implemented"; return }

func GetRootCmd() *cobra.Command { _ = "STUB: not implemented"; return nil }

// We can silence the errors because cobra.CheckErr below will print
// the returned error and set the exit code to 1.

func GetVersionCmd() *cobra.Command { _ = "STUB: not implemented"; return nil }
