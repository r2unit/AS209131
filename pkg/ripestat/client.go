package ripestat

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/r2unit/AS209131/pkg/cache"
	"github.com/r2unit/AS209131/pkg/models"
)

const baseURL = "https://stat.ripe.net/data"

// Client calls the RIPEstat Data API.
// All responses are cached using the injected cache.Cache.
type Client struct {
	asn        string
	httpClient *http.Client
	cache      *cache.Cache
	userAgent  string
}

func New(asn string, c *cache.Cache, userAgent string) *Client {
	return &Client{
		asn:        asn,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		cache:      c,
		userAgent:  userAgent,
	}
}

// Overview returns high-level AS facts, enriched with fields extracted from whois.
func (c *Client) Overview() (models.Block[*models.Overview], error) {
	return fetchCached(c, "overview", func() (*models.Overview, error) {
		var resp struct {
			Data struct {
				Resource  string `json:"resource"`
				Holder    string `json:"holder"`
				Announced bool   `json:"announced"`
			} `json:"data"`
		}
		if err := c.get("/as-overview/data.json?resource="+c.asn, &resp); err != nil {
			return nil, err
		}

		out := &models.Overview{
			ASN:       resp.Data.Resource,
			ASNNum:    strings.TrimPrefix(resp.Data.Resource, "AS"),
			Holder:    resp.Data.Holder,
			Announced: resp.Data.Announced,
		}

		// enrich with fields only available in the whois object
		whois, _, err := c.fetchWhoisRecords()
		if err == nil && whois != nil {
			out.ASName  = whoisField(whois.Records, "as-name")
			out.Country = whoisField(whois.Records, "country")
			out.RIR     = rirName(whoisField(whois.Records, "source"))
			out.Created = whoisField(whois.Records, "created")
			out.NOC     = whoisField(whois.Records, "e-mail")
			out.Abuse   = whoisField(whois.Records, "abuse-mailbox")
		}

		return out, nil
	})
}

// Whois returns the raw whois records for display.
// It reuses the shared whois fetch so no extra HTTP call is made when
// Overview() has already populated the cache.
func (c *Client) Whois() (models.Block[*models.WhoisData], error) {
	data, at, err := c.fetchWhoisRecords()
	if err != nil {
		return models.Block[*models.WhoisData]{}, err
	}
	return models.Block[*models.WhoisData]{Data: data, FetchedAt: at}, nil
}

// Prefixes returns announced IPv4 and IPv6 prefixes.
func (c *Client) Prefixes() (models.Block[*models.PrefixData], error) {
	return fetchCached(c, "prefixes", func() (*models.PrefixData, error) {
		var resp struct {
			Data struct {
				Prefixes []struct {
					Prefix string `json:"prefix"`
				} `json:"prefixes"`
			} `json:"data"`
		}
		if err := c.get("/announced-prefixes/data.json?resource="+c.asn, &resp); err != nil {
			return nil, err
		}
		out := &models.PrefixData{}
		for _, p := range resp.Data.Prefixes {
			prefix := models.Prefix{Prefix: p.Prefix}
			if strings.Contains(p.Prefix, ":") {
				out.IPv6 = append(out.IPv6, prefix)
			} else {
				out.IPv4 = append(out.IPv4, prefix)
			}
		}
		return out, nil
	})
}

// Neighbours returns observed ASN peers and upstreams.
func (c *Client) Neighbours() (models.Block[*models.NeighbourData], error) {
	return fetchCached(c, "neighbours", func() (*models.NeighbourData, error) {
		var resp struct {
			Data struct {
				Neighbours []struct {
					ASN  int    `json:"asn"`
					Type string `json:"type"`
				} `json:"neighbours"`
			} `json:"data"`
		}
		if err := c.get("/asn-neighbours/data.json?resource="+c.asn, &resp); err != nil {
			return nil, err
		}
		out := &models.NeighbourData{}
		for _, n := range resp.Data.Neighbours {
			out.Neighbours = append(out.Neighbours, models.Neighbour{
				ASN:   n.ASN,
				Label: c.resolveHolder(n.ASN),
				Type:  n.Type,
			})
		}
		return out, nil
	})
}

// fetchWhoisRecords is the single source of truth for whois data.
// It manages the "whois" cache slot and is shared by Overview() and Whois().
func (c *Client) fetchWhoisRecords() (*models.WhoisData, time.Time, error) {
	if v, at, ok := c.cache.Get("whois"); ok {
		return v.(*models.WhoisData), at, nil
	}

	var resp struct {
		Data struct {
			Records [][]struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"records"`
		} `json:"data"`
	}
	if err := c.get("/whois/data.json?resource="+c.asn, &resp); err != nil {
		if v, at, ok := c.cache.GetStale("whois"); ok {
			return v.(*models.WhoisData), at, nil
		}
		return nil, time.Time{}, err
	}

	out := &models.WhoisData{}
	for _, block := range resp.Data.Records {
		var records []models.WhoisRecord
		for _, r := range block {
			records = append(records, models.WhoisRecord{Key: r.Key, Value: r.Value})
		}
		out.Records = append(out.Records, records)
	}

	at := c.cache.Set("whois", out)
	return out, at, nil
}

// resolveHolder fetches the holder name for a given ASN.
func (c *Client) resolveHolder(asNum int) string {
	var resp struct {
		Data struct {
			Holder string `json:"holder"`
		} `json:"data"`
	}
	url := fmt.Sprintf("/as-overview/data.json?resource=AS%d", asNum)
	if err := c.get(url, &resp); err != nil || resp.Data.Holder == "" {
		return fmt.Sprintf("AS%d", asNum)
	}
	return resp.Data.Holder
}

// whoisField returns the first value matching key across all whois record blocks.
func whoisField(records [][]models.WhoisRecord, key string) string {
	for _, block := range records {
		for _, r := range block {
			if strings.EqualFold(r.Key, key) {
				return strings.TrimSpace(r.Value)
			}
		}
	}
	return ""
}

// rirName maps the RIPE database source tag to a human-readable RIR name.
func rirName(source string) string {
	switch strings.ToUpper(strings.TrimSpace(source)) {
	case "RIPE":
		return "RIPE NCC"
	case "ARIN":
		return "ARIN"
	case "APNIC":
		return "APNIC"
	case "LACNIC":
		return "LACNIC"
	case "AFRINIC":
		return "AFRINIC"
	default:
		return source
	}
}

// get performs an HTTP GET against the RIPEstat API and decodes JSON into dst.
func (c *Client) get(path string, dst any) error {
	req, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ripestat: unexpected status %d for %s", resp.StatusCode, path)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

// fetchCached wraps a fetch function with cache get/set and stale fallback.
func fetchCached[T any](c *Client, key string, fn func() (T, error)) (models.Block[T], error) {
	if v, at, ok := c.cache.Get(key); ok {
		return models.Block[T]{Data: v.(T), FetchedAt: at}, nil
	}

	data, err := fn()
	if err != nil {
		if v, at, ok := c.cache.GetStale(key); ok {
			return models.Block[T]{Data: v.(T), FetchedAt: at}, nil
		}
		var zero T
		return models.Block[T]{Data: zero}, err
	}

	at := c.cache.Set(key, data)
	return models.Block[T]{Data: data, FetchedAt: at}, nil
}
