package deckgen

import (
	"github.com/kong/go-database-reconciler/pkg/file"
)

type fConsumerByUsernameAndCustomID []file.FConsumer

func (f fConsumerByUsernameAndCustomID) Len() int      { _ = "STUB: not implemented"; return 0 }
func (f fConsumerByUsernameAndCustomID) Swap(i, j int) { _ = "STUB: not implemented"; return }
func (f fConsumerByUsernameAndCustomID) Less(i, j int) bool {
	_ = "STUB: not implemented"
	return false
}

// Both usernames are empty or equal, compare custom_id.

// NOTE: Here both username and custom_id are empty which is not expected to happen
// as we enforce either of those field being present in CRD CEL validation rules.
// Since this function is only concerned with sorting, we can return false here
// as there are no means to propagate the error otherwise (which should be handled
// elsewhere prior to this point).
