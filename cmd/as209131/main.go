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
	asn       = "AS209131"
	userAgent = "AS209131.net info page / noc@as209131.net"
	cacheTTL  = 10 * time.Minute
)

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	c := cache.New(cacheTTL)
	ripe := ripestat.New(asn, c, userAgent)

	home := handlers.NewHome(tmpl, ripe)

	r := mux.NewRouter()
	r.Handle("/", home).Methods(http.MethodGet)

	addr := listenAddr()
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func listenAddr() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}
