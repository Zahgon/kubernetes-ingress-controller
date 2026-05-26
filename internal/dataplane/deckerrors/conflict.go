package deckerrors

// ConfigConflictError is an error used to wrap deck config conflict errors
// returned from deck functions transforming KongRawState to KongState
// (e.g. state.Get, dump.Get).
type ConfigConflictError struct {
	Err error
}

func (e ConfigConflictError) Error() string { _ = "STUB: not implemented"; return "" }

func (e ConfigConflictError) Is(err error) bool { _ = "STUB: not implemented"; return false }

func (e ConfigConflictError) Unwrap() error { _ = "STUB: not implemented"; return nil }

func IsConflictErr(err error) bool { _ = "STUB: not implemented"; return false }
