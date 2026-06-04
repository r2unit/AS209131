package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/r2unit/AS209131/pkg/models"
)

const timeout = 5 * time.Second

// Lookup builds a DNSData from the org's NOC email and its announced prefixes.
// Forward records are resolved for the domain extracted from the email.
// Reverse NS delegations are resolved for each announced IPv4 and IPv6 prefix.
func Lookup(nocEmail string, prefixes *models.PrefixData) *models.DNSData {
	domain := domainFromEmail(nocEmail)
	out := &models.DNSData{Domain: domain}

	var wg sync.WaitGroup

	// forward DNS records
	wg.Add(1)
	go func() {
		defer wg.Done()
		out.Records = forwardRecords(domain)
	}()

	// reverse zone NS for every announced prefix, concurrently
	if prefixes != nil {
		all := append(prefixes.IPv4, prefixes.IPv6...)
		results := make([]models.ReverseZone, len(all))
		for i, p := range all {
			wg.Add(1)
			go func(idx int, prefix string) {
				defer wg.Done()
				results[idx] = reverseZone(prefix)
			}(i, p.Prefix)
		}
		wg.Wait()
		for _, z := range results {
			if z.Zone != "" {
				out.Reverse = append(out.Reverse, z)
			}
		}
	} else {
		wg.Wait()
	}

	return out
}

// forwardRecords returns A, AAAA, NS, and MX records for domain.
func forwardRecords(domain string) []models.DNSRecord {
	if domain == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var records []models.DNSRecord
	var mu sync.Mutex
	var wg sync.WaitGroup

	add := func(rtype, value string) {
		mu.Lock()
		records = append(records, models.DNSRecord{Type: rtype, Value: value})
		mu.Unlock()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		addrs, err := net.DefaultResolver.LookupHost(ctx, domain)
		if err != nil {
			return
		}
		for _, a := range addrs {
			if strings.Contains(a, ":") {
				add("AAAA", a)
			} else {
				add("A", a)
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		nss, err := net.DefaultResolver.LookupNS(ctx, domain)
		if err != nil {
			return
		}
		for _, ns := range nss {
			add("NS", strings.TrimSuffix(ns.Host, "."))
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		mxs, err := net.DefaultResolver.LookupMX(ctx, domain)
		if err != nil {
			return
		}
		for _, mx := range mxs {
			add("MX", fmt.Sprintf("%d %s", mx.Pref, strings.TrimSuffix(mx.Host, ".")))
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		txts, err := net.DefaultResolver.LookupTXT(ctx, domain)
		if err != nil {
			return
		}
		for _, t := range txts {
			add("TXT", t)
		}
	}()

	wg.Wait()
	return records
}

// reverseZone resolves the authoritative NS records for the reverse DNS zone
// of a given prefix (IPv4 or IPv6).
func reverseZone(prefix string) models.ReverseZone {
	zone, err := prefixToReverseZone(prefix)
	if err != nil {
		return models.ReverseZone{}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	nss, err := net.DefaultResolver.LookupNS(ctx, zone)
	if err != nil {
		return models.ReverseZone{Prefix: prefix, Zone: zone}
	}

	var servers []string
	for _, ns := range nss {
		servers = append(servers, strings.TrimSuffix(ns.Host, "."))
	}
	return models.ReverseZone{Prefix: prefix, Zone: zone, NS: servers}
}

// prefixToReverseZone converts a CIDR prefix into its reverse DNS zone name.
func prefixToReverseZone(prefix string) (string, error) {
	_, ipNet, err := net.ParseCIDR(prefix)
	if err != nil {
		return "", err
	}

	ip4 := ipNet.IP.To4()
	if ip4 != nil {
		return reverseZoneIPv4(ip4, ipNet), nil
	}
	return reverseZoneIPv6(ipNet), nil
}

func reverseZoneIPv4(ip net.IP, ipNet *net.IPNet) string {
	ones, _ := ipNet.Mask.Size()
	// use as many octets as the prefix length covers (max 3 for arpa zones)
	octets := ones / 8
	if octets > 3 {
		octets = 3
	}
	if octets == 0 {
		octets = 1
	}
	parts := make([]string, octets)
	for i := 0; i < octets; i++ {
		parts[octets-1-i] = fmt.Sprintf("%d", ip[i])
	}
	return strings.Join(parts, ".") + ".in-addr.arpa"
}

func reverseZoneIPv6(ipNet *net.IPNet) string {
	ones, _ := ipNet.Mask.Size()
	// round down to nibble boundary (4-bit groups)
	nibbles := ones / 4
	if nibbles == 0 {
		nibbles = 1
	}

	ip := ipNet.IP.To16()
	if ip == nil {
		return ""
	}

	// expand to hex nibbles
	var hex []string
	for _, b := range ip {
		hex = append(hex, fmt.Sprintf("%x", b>>4), fmt.Sprintf("%x", b&0xf))
	}

	// take the first nibbles, reversed
	var parts []string
	for i := nibbles - 1; i >= 0; i-- {
		parts = append(parts, hex[i])
	}
	return strings.Join(parts, ".") + ".ip6.arpa"
}

func domainFromEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 || parts[1] == "" {
		return ""
	}
	return parts[1]
}
