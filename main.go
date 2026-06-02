package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"

	"github.com/r2unit/AS209131/pkg/cache"
	"github.com/r2unit/AS209131/pkg/handlers"
	"github.com/r2unit/AS209131/pkg/ripestat"
)

const (
	asn          = "AS209131"
	canonicalHost = "as209131.net"
	userAgent    = "AS209131.net info page / noc@as209131.net"
	cacheTTL     = 10 * time.Minute
)

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	c := cache.New(cacheTTL)
	ripe := ripestat.New(asn, c, userAgent)

	home := handlers.NewHome(tmpl, ripe)

	r := mux.NewRouter()
	r.Handle("/", home).Methods(http.MethodGet)

	// port 80 redirects all http:// traffic to the canonical https:// URL
	go func() {
		log.Printf("http redirect listener on :80")
		if err := http.ListenAndServe(":80", http.HandlerFunc(redirectToHTTPS)); err != nil {
			log.Fatalf("http redirect server error: %v", err)
		}
	}()

	addr := listenAddr()
	log.Printf("app listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// redirectToHTTPS issues a permanent redirect for every incoming http:// request.
func redirectToHTTPS(w http.ResponseWriter, r *http.Request) {
	target := "https://" + canonicalHost + r.URL.RequestURI()
	http.Redirect(w, r, target, http.StatusMovedPermanently)
}

func listenAddr() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}
