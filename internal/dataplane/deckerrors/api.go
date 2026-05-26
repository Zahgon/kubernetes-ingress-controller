package deckerrors

import (
	"github.com/kong/go-database-reconciler/pkg/crud"
	"github.com/kong/go-kong/kong"
)

// ExtractAPIErrors tries to extract kong.APIErrors from the generic error.
// It might be used when inspection of the error details is needed, e.g. its status code.
func ExtractAPIErrors(err error) []*kong.APIError {
	_ = "STUB: not implemented"
	// It might be a single APIError.
	return nil
}

// It might be either a deckutils.ErrArray with APIErrors inside.

func ExtractCRUDActionErrors(err error) []*crud.ActionError {
	_ = "STUB: not implemented"
	// It might be a single crud.ActionError.
	return nil
}

// It might be either a deckutils.ErrArray with ActionErrors inside.

func castAsErr[T error](err error) (T, bool) { _ = "STUB: not implemented"; return *new(T), false }
