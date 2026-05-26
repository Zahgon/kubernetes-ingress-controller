package admission

import (
	admissionv1 "k8s.io/api/admission/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
)

type ResponseBuilder struct {
	uid      k8stypes.UID
	message  string
	allowed  bool
	warnings []string
}

func NewResponseBuilder(uid k8stypes.UID) *ResponseBuilder { _ = "STUB: not implemented"; return nil }

func (r *ResponseBuilder) Allowed(allowed bool) *ResponseBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (r *ResponseBuilder) WithMessage(msg string) *ResponseBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (r *ResponseBuilder) WithWarning(warning string) *ResponseBuilder {
	_ = "STUB: not implemented"
	return nil
}

func (r *ResponseBuilder) Build() *admissionv1.AdmissionResponse {
	_ = "STUB: not implemented"
	return nil
}
