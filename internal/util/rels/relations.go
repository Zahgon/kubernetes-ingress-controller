package rels

import "sigs.k8s.io/controller-runtime/pkg/client"

// FR represents a foreign relation.
type FR struct {
	Identifier string
	// Referer represents K8s object that references a Plugin.
	Referer client.Object
}

func (fr FR) IsEmpty() bool { _ = "STUB: not implemented"; return false }

type ForeignRelations struct {
	Consumer, ConsumerGroup, Route, Service []FR
}

type Rel struct {
	Consumer, ConsumerGroup, Route, Service FR
}

// ToList returns a list of FRs of Consumer, ConsumerGroup, Route, Service as one list.
func (r Rel) ToList() [4]FR { _ = "STUB: not implemented"; return nil }

func (relations *ForeignRelations) GetCombinations() []Rel { _ = "STUB: not implemented"; return nil }

// gocritic I don't care that you think switch statements are the one true god of readability, the language offers
// multiple options for a reason. go away, gocritic.
//nolint:gocritic
