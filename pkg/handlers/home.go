package handlers

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/r2unit/AS209131/pkg/models"
	"github.com/r2unit/AS209131/pkg/ripestat"
)

// pageData is the view model passed to the template.
type pageData struct {
	Overview   models.Block[*models.Overview]
	Whois      models.Block[*models.WhoisData]
	Prefixes   models.Block[*models.PrefixData]
	Neighbours models.Block[*models.NeighbourData]
	Errors     []string
	Now        time.Time
}

// Home is the HTTP handler for the single-page ASN info view.
type Home struct {
	tmpl   *template.Template
	ripe   *ripestat.Client
}

func NewHome(tmpl *template.Template, ripe *ripestat.Client) *Home {
	return &Home{tmpl: tmpl, ripe: ripe}
}

func (h *Home) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data := pageData{Now: time.Now().UTC()}

	overview, err := h.ripe.Overview()
	if err != nil {
		log.Printf("overview: %v", err)
		data.Errors = append(data.Errors, "overview data unavailable")
	} else {
		data.Overview = overview
	}

	whois, err := h.ripe.Whois()
	if err != nil {
		log.Printf("whois: %v", err)
		data.Errors = append(data.Errors, "whois data unavailable")
	} else {
		data.Whois = whois
	}

	prefixes, err := h.ripe.Prefixes()
	if err != nil {
		log.Printf("prefixes: %v", err)
		data.Errors = append(data.Errors, "prefix data unavailable")
	} else {
		data.Prefixes = prefixes
	}

	neighbours, err := h.ripe.Neighbours()
	if err != nil {
		log.Printf("neighbours: %v", err)
		data.Errors = append(data.Errors, "neighbour data unavailable")
	} else {
		data.Neighbours = neighbours
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.Execute(w, data); err != nil {
		log.Printf("template: %v", err)
	}
}
