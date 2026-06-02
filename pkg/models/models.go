package models

import "time"

// Overview holds the high-level facts about the AS, all sourced from the API.
type Overview struct {
	ASN       string // e.g. "AS209131"
	ASNNum    string // numeric only, e.g. "209131"
	ASName    string
	Holder    string
	Country   string
	RIR       string
	Created   string
	Announced bool
	NOC       string
	Abuse     string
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
