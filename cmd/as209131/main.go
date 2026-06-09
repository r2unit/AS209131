package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"github.com/r2unit/AS209131/pkg/cache"
	"github.com/r2unit/AS209131/pkg/handlers"
	"github.com/r2unit/AS209131/pkg/ripestat"
)

const tmplPath = "templates/index.html"

func main() {
	asn := asnFromEnv()
	userAgent := fmt.Sprintf("%s info page / noc@as209131.net", asn)

	c := cache.New(cacheTTL())
	ripe := ripestat.New(asn, c, userAgent)

	home := handlers.NewHome(tmplPath, ripe)

	r := mux.NewRouter()
	r.Handle("/", home).Methods(http.MethodGet)

	addr := listenAddr()
	log.Printf("listening on %s for %s (cache TTL: %s)", addr, asn, cacheTTL())
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// asnFromEnv reads ASN from the environment, normalises the value to uppercase
// with the "AS" prefix, and defaults to AS209131 if unset.
func asnFromEnv() string {
	s := strings.TrimSpace(os.Getenv("ASN"))
	if s == "" {
		return "AS209131"
	}
	s = strings.ToUpper(s)
	if !strings.HasPrefix(s, "AS") {
		s = "AS" + s
	}
	return s
}

// cacheTTL reads CACHE_TTL from the environment as seconds.
// Defaults to 0 (no cache — every request fetches live data).
// Set CACHE_TTL=300 for a 5-minute cache.
func cacheTTL() time.Duration {
	s := os.Getenv("CACHE_TTL")
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

func listenAddr() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}
