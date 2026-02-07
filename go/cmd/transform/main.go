package main

import (
	"context"
	"flag"
	"log"
	"net/http"

	"github.com/dnewcome/edgepipes/internal/transform"
	"github.com/dnewcome/edgepipes/internal/wasm"
)

func main() {
	addr := flag.String("addr", ":3001", "Listen address")
	wasmDir := flag.String("transforms", "transforms", "Directory containing .wasm transform modules")
	flag.Parse()

	ctx := context.Background()
	rt, err := wasm.NewRuntime(ctx)
	if err != nil {
		log.Fatalf("creating WASM runtime: %v", err)
	}
	defer rt.Close(ctx)

	svc, err := transform.NewService(ctx, *wasmDir, rt)
	if err != nil {
		log.Fatalf("creating transform service: %v", err)
	}

	log.Printf("Transform service listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, svc.Handler()))
}
