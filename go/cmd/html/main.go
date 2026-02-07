package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/dnewcome/edgepipes/internal/html"
)

func main() {
	addr := flag.String("addr", ":3002", "Listen address")
	flag.Parse()

	svc := html.NewService()

	log.Printf("HTML service listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, svc.Handler()))
}
