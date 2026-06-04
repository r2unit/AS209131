package handlers

import (
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/r2unit/AS209131/pkg/dns"
	"github.com/r2unit/AS209131/pkg/models"
	"github.com/r2unit/AS209131/pkg/ripestat"
)

// pageData is the view model passed to the template.
type pageData struct {
	Overview   models.Block[*models.Overview]
	Whois      models.Block[*models.WhoisData]
	Prefixes   models.Block[*models.PrefixData]
	Neighbours models.Block[*models.NeighbourData]
	DNS        *models.DNSData
	Errors     []string
	Now        time.Time
}

// Home is the HTTP handler for the single-page ASN info view.
type Home struct {
	tmplPath string
	ripe     *ripestat.Client
}

func NewHome(tmplPath string, ripe *ripestat.Client) *Home {
	return &Home{tmplPath: tmplPath, ripe: ripe}
}

func (h *Home) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// re-parse the template on every request so edits are live without restart
	tmpl, err := template.ParseFiles(h.tmplPath)
	if err != nil {
		log.Printf("template parse: %v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	data := pageData{Now: time.Now().UTC()}
	var mu sync.Mutex
	var wg sync.WaitGroup

	run := func(name string, fn func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fn(); err != nil {
				log.Printf("%s: %v", name, err)
				mu.Lock()
				data.Errors = append(data.Errors, name+" data unavailable")
				mu.Unlock()
			}
		}()
	}

	run("overview", func() error {
		b, err := h.ripe.Overview()
		if err != nil {
			return err
		}
		mu.Lock()
		data.Overview = b
		mu.Unlock()
		return nil
	})

	run("whois", func() error {
		b, err := h.ripe.Whois()
		if err != nil {
			return err
		}
		mu.Lock()
		data.Whois = b
		mu.Unlock()
		return nil
	})

	run("prefixes", func() error {
		b, err := h.ripe.Prefixes()
		if err != nil {
			return err
		}
		mu.Lock()
		data.Prefixes = b
		mu.Unlock()
		return nil
	})

	run("neighbours", func() error {
		b, err := h.ripe.Neighbours()
		if err != nil {
			return err
		}
		mu.Lock()
		data.Neighbours = b
		mu.Unlock()
		return nil
	})

	// wait for phase 1 — we need the NOC email and prefix list before DNS
	wg.Wait()

	// phase 2: DNS lookups — domain from NOC email, reverse zones from prefixes
	var nocEmail string
	if data.Overview.Data != nil {
		nocEmail = data.Overview.Data.NOC
	}
	var prefixes *models.PrefixData
	if data.Prefixes.Data != nil {
		prefixes = data.Prefixes.Data
	}
	data.DNS = dns.Lookup(nocEmail, prefixes)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("template execute: %v", err)
	}
}
