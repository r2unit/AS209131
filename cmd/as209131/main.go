package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"github.com/r2unit/AS209131/pkg/cache"
	"github.com/r2unit/AS209131/pkg/handlers"
	"github.com/r2unit/AS209131/pkg/ripestat"
)

const (
	asn       = "AS209131"
	userAgent = "AS209131.net info page / noc@as209131.net"
	tmplPath  = "templates/index.html"
)

func main() {
	c := cache.New(cacheTTL())
	ripe := ripestat.New(asn, c, userAgent)

	home := handlers.NewHome(tmplPath, ripe)

	r := mux.NewRouter()
	r.Handle("/", home).Methods(http.MethodGet)

	addr := listenAddr()
	log.Printf("listening on %s (cache TTL: %s)", addr, cacheTTL())
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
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
