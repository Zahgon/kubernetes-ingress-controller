package atc

// This file defines the field types, field transforms, and field constants used in Kong's expression router.
// https://docs.konghq.com/gateway/latest/reference/router-expressions-language/ is the upstream reference that
// describes these fields.

// TransformLower instructs Kong to transform a field (for example, http.path) to lowercase before comparing it to
// a value in a predicate expression. It can only be applied to the left side of a predicate expression.
type TransformLower struct {
	inner LHS
}

func (t TransformLower) FieldType() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (t TransformLower) String() string { _ = "STUB: not implemented"; return "" }

func NewTransformerLower(inner LHS) TransformLower {
	_ = "STUB: not implemented"
	return *new(TransformLower)
}

// StringField is defined for fields with constant name and having string type.
// The inner string value is the name of the field.
type StringField string

func (f StringField) FieldType() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (f StringField) String() string {
	_ = "STUB: not implemented"

	// https://docs.konghq.com/gateway/latest/reference/router-expressions-language/#available-fields
	return ""
}

const (
	FieldNetProtocol StringField = "net.protocol"
	FieldTLSSNI      StringField = "tls.sni"
	FieldHTTPMethod  StringField = "http.method"
	FieldHTTPHost    StringField = "http.host"
	FieldHTTPPath    StringField = "http.path"
)

// IntField is defined for fields with constant name and having integer type.
// The inner string value is the name of the field.
type IntField string

func (f IntField) FieldType() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (f IntField) String() string {
	_ = "STUB: not implemented"

	// https://docs.konghq.com/gateway/latest/reference/router-expressions-language/#available-fields
	return ""
}

const (
	FieldNetDstPort          IntField = "net.dst.port"
	FieldHTTPPathSegmentsLen IntField = "http.path.segments.len"
)

// HTTPHeaderField extracts the value of an HTTP header from the request.
type HTTPHeaderField struct {
	HeaderName string
}

func (f HTTPHeaderField) FieldType() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (f HTTPHeaderField) String() string { _ = "STUB: not implemented"; return "" }

// HTTPQueryField extracts the value of an HTTP query parameter from the query string of the request.
type HTTPQueryField struct {
	QueryParamName string
}

func (f HTTPQueryField) FieldType() FieldType { _ = "STUB: not implemented"; return *new(FieldType) }

func (f HTTPQueryField) String() string { _ = "STUB: not implemented"; return "" }

// HTTPPathSingleSegmentField represensts a single segment of HTTP path with 0 based index.
type HTTPPathSingleSegmentField struct {
	Index int
}

func (f HTTPPathSingleSegmentField) FieldType() FieldType {
	_ = "STUB: not implemented"
	return *new(FieldType)
}

func (f HTTPPathSingleSegmentField) String() string { _ = "STUB: not implemented"; return "" }

// HTTPPathSegmentIntervalField represents a closed interval of segments in HTTP path.
type HTTPPathSegmentIntervalField struct {
	Start int
	End   int
}

func (f HTTPPathSegmentIntervalField) FieldType() FieldType {
	_ = "STUB: not implemented"
	return *new(FieldType)
}

func (f HTTPPathSegmentIntervalField) String() string { _ = "STUB: not implemented"; return "" }
