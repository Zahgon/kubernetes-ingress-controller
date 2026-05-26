package atc

import (
	"errors"
)

type FieldType int

const (
	FieldTypeInt = iota
	FieldTypeString
	FieldTypeSingleIP
	FieldTypeIPCIDR
)

// LHS is the left hand side (the field) of a predicate expression.
type LHS interface {
	// FieldType returns the FieldType iota indicating the LHS type.
	FieldType() FieldType

	// String returns a string representation of the LHS.
	String() string
}

// BinaryOperator is an operator that accepts two arguments within a predicate expression.
type BinaryOperator string

const (
	OpEqual        BinaryOperator = "=="
	OpNotEqual     BinaryOperator = "!="
	OpRegexMatch   BinaryOperator = "~"
	OpPrefixMatch  BinaryOperator = "^="
	OpSuffixMatch  BinaryOperator = "=^"
	OpIn           BinaryOperator = "in"
	OpNotIn        BinaryOperator = "not in"
	OpContains     BinaryOperator = "contains"
	OpLessThan     BinaryOperator = "<"
	OpLessEqual    BinaryOperator = "<="
	OpGreaterThan  BinaryOperator = ">"
	OpGreaterEqual BinaryOperator = ">="
)

type LiteralType int

const (
	LiteralTypeInt LiteralType = iota
	LiteralTypeString
	// LiteralTypeIP is a type that represents a literal of a single IP address or an IP CIDR.
	//
	// TODO: define subtypes of IP literals(IPv4/IPv6;single IP/IP CIDR).
	LiteralTypeIP
)

// Literal is the right hand side (the value) of a predicate expression.
type Literal interface {
	// Type returns the LiteralType iota indicating the Literal type.
	Type() LiteralType

	// String returns a string representation of the Literal.
	String() string
}

var _ Literal = StringLiteral("")

// StringLiteral is a string Literal.
type StringLiteral string

func (l StringLiteral) Type() LiteralType { _ = "STUB: not implemented"; return *new(LiteralType) }

func (l StringLiteral) String() string {
	_ = "STUB: not implemented"

	// replace the escape characters: '\', '\n', '\t', '\r', '\"'
	return ""
}

var _ Literal = IntLiteral(0)

// IntLiteral is an integer Literal.
type IntLiteral int

func (l IntLiteral) Type() LiteralType { _ = "STUB: not implemented"; return *new(LiteralType) }

func (l IntLiteral) String() string { _ = "STUB: not implemented"; return "" }

// Predicate is an expression consisting of two arguments and a comparison operator. Kong's expression router evaluates
// these to true or false.
type Predicate struct {
	field LHS
	op    BinaryOperator
	value Literal
}

// Expression returns a string representation of a Predicate.
func (p Predicate) Expression() string { _ = "STUB: not implemented"; return "" }

// IsEmpty returns true if a Predicate has no value to compare against.
func (p Predicate) IsEmpty() bool { _ = "STUB: not implemented"; return false }

var (
	ErrTypeNotMatch    = errors.New("type does not match on sides of predicate")
	ErrOperatorInvalid = errors.New("operator is not valid for the types of sides of predicate")
)

// NewPredicate generates a single predicate.
func NewPredicate(lhs LHS, op BinaryOperator, rhs Literal) (Predicate, error) {
	_ = "STUB: not implemented"
	// Check for predicates on string fields.
	return *new(Predicate), nil
}

// Check for predicates on integer fields.

func NewPredicateNetProtocol(op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPPath(op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPrediacteHTTPHost(op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPMethod(op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPHeader(key string, op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateTLSSNI(op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPQuery(key string, op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPPathSingleSegment(index int, op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPPathSegmentInterval(start, end int, op BinaryOperator, value string) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}

func NewPredicateHTTPPathSegmentLength(op BinaryOperator, value int) Predicate {
	_ = "STUB: not implemented"
	return *new(Predicate)
}
