package atc

// Matcher is a sub-expression within a Kong router expression. It can be a single predicate expression, a
// group of predicates joined by logical operators, or a recursive combination of either of the previous components.
type Matcher interface {
	// Expression returns a string representation of the Matcher that could be a valid Kong route expression.
	Expression() string

	// IsEmpty() returns a boolean indicating if the Matcher is empty. It is true if the Matcher is an empty struct,
	// if the Matcher has zero subMatchers, or if a single-predicate Matcher has no value.
	IsEmpty() bool
}

var (
	_ Matcher = &OrMatcher{}
	_ Matcher = &AndMatcher{}
	_ Matcher = &NotMatcher{}
)

// OrMatcher is a group of Matchers joined by logical ORs.
type OrMatcher struct {
	subMatchers []Matcher
}

func (m *OrMatcher) IsEmpty() bool { _ = "STUB: not implemented"; return false }

func (m *OrMatcher) Expression() string { _ = "STUB: not implemented"; return "" }

// Or appends an additional Matcher to an existing OrMatcher. If the given Matcher is empty, it returns the original
// OrMatcher.
func (m *OrMatcher) Or(matcher Matcher) *OrMatcher { _ = "STUB: not implemented"; return nil }

// Or constructs an OrMatcher from a list of Matchers. If any of the given Matchers is empty, Or skips adding it.
func Or(matchers ...Matcher) *OrMatcher { _ = "STUB: not implemented"; return nil }

type AndMatcher struct {
	subMatchers []Matcher
}

func (m *AndMatcher) IsEmpty() bool { _ = "STUB: not implemented"; return false }

func (m *AndMatcher) Expression() string { _ = "STUB: not implemented"; return "" }

// And appends an additional Matcher to an existing AndMatcher. If the given Matcher is empty, it returns the original
// AndMatcher.
func (m *AndMatcher) And(matcher Matcher) *AndMatcher { _ = "STUB: not implemented"; return nil }

// And constructs an AndMatcher from a list of Matchers. If any of the given Matchers is empty, And skips adding it.
func And(matchers ...Matcher) *AndMatcher { _ = "STUB: not implemented"; return nil }

// NotMatcher is a matcher which negates the internal submatcher.
type NotMatcher struct {
	subMatcher Matcher
}

// Not returns a matcher that negates the matcher in the parameter.
func Not(m Matcher) Matcher { _ = "STUB: not implemented"; return *new(Matcher) }

func (m *NotMatcher) IsEmpty() bool { _ = "STUB: not implemented"; return false }

func (m *NotMatcher) Expression() string { _ = "STUB: not implemented"; return "" }
