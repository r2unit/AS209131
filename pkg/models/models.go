package models

import "time"

// Overview holds the high-level facts about the AS.
type Overview struct {
	ASN       string
	Holder    string
	Announced bool
}

// WhoisRecord is a single key/value line from a whois response.
type WhoisRecord struct {
	Key   string
	Value string
}

// WhoisData groups whois records into logical blocks as returned by the API.
type WhoisData struct {
	Records [][]WhoisRecord
}

// Prefix represents a single announced prefix.
type Prefix struct {
	Prefix string
}

// PrefixData separates announced prefixes by address family.
type PrefixData struct {
	IPv4 []Prefix
	IPv6 []Prefix
}

// Neighbour is a single ASN peer or upstream.
type Neighbour struct {
	ASN   int
	Label string
	// Type is one of "left" (upstream/transit), "right" (downstream), "uncertain".
	Type string
}

// NeighbourData holds all observed neighbours for the AS.
type NeighbourData struct {
	Neighbours []Neighbour
}

// Block wraps a fetched data value with the timestamp it was retrieved.
type Block[T any] struct {
	Data      T
	FetchedAt time.Time
}
