package sendconfig

import (
	"github.com/samber/mo"

	"github.com/kong/kubernetes-ingress-controller/v3/internal/dataplane/failures"
)

// UpdateError wraps several pieces of error information relevant to a failed Kong update attempt.
type UpdateError struct {
	rawResponseBody  []byte
	configSize       mo.Option[int]
	resourceFailures []failures.ResourceFailure
	err              error
}

func NewUpdateErrorWithoutResponseBody(resourceFailures []failures.ResourceFailure, err error) UpdateError {
	_ = "STUB: not implemented"
	return *new(UpdateError)
}

func NewUpdateErrorWithResponseBody(
	rawResponseBody []byte, configSize mo.Option[int], resourceFailures []failures.ResourceFailure, err error,
) UpdateError {
	_ = "STUB: not implemented"
	return *new(UpdateError)
}

// Error implements the Error interface. It returns the string value of the err field.
func (e UpdateError) Error() string { _ = "STUB: not implemented"; return "" }

// RawResponseBody returns the raw HTTP response body from Kong for the failed update if it was captured.
func (e UpdateError) RawResponseBody() []byte { _ = "STUB: not implemented"; return nil }

// ResourceFailures returns per-resource failures from a Kong configuration update attempt.
func (e UpdateError) ResourceFailures() []failures.ResourceFailure {
	_ = "STUB: not implemented"
	return nil

	// ConfigSize returns the size of the configuration that was attempted to be sent to Kong.
	// When it's not applicable, returned option type contains mo.None.
}

func (e UpdateError) ConfigSize() mo.Option[int] { _ = "STUB: not implemented"; return nil }

func (e UpdateError) Unwrap() error {
	_ = "STUB: not implemented"

	// ResponseParsingError is an error type that is returned when the response from Kong is not in the expected format.
	return nil
}

type ResponseParsingError struct {
	responseBody []byte
}

func NewResponseParsingError(responseBody []byte) ResponseParsingError {
	_ = "STUB: not implemented"
	return *new(ResponseParsingError)
}

// Error implements the Error interface.
func (e ResponseParsingError) Error() string { _ = "STUB: not implemented"; return "" }

// ResponseBody returns the raw HTTP response body from Kong that could not be parsed.
func (e ResponseParsingError) ResponseBody() []byte { _ = "STUB: not implemented"; return nil }
