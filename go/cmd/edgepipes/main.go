package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/dnewcome/edgepipes/internal/auth"
	"github.com/dnewcome/edgepipes/internal/html"
	"github.com/dnewcome/edgepipes/internal/pipeline"
	"github.com/dnewcome/edgepipes/internal/transform"
	"github.com/dnewcome/edgepipes/internal/wasm"
)

func main() {
	tokenFlag := flag.Bool("token", false, "Print a test JWT token and exit")
	wasmDir := flag.String("transforms", "transforms", "Directory containing .wasm transform modules")
	orchAddr := flag.String("orchestrator-addr", ":3000", "Orchestrator listen address")
	transformAddr := flag.String("transform-addr", ":3001", "Transform service listen address")
	htmlAddr := flag.String("html-addr", ":3002", "HTML service listen address")
	flag.Parse()

	if *tokenFlag {
		tok, err := auth.GenerateTestToken()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tok)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize WASM runtime
	rt, err := wasm.NewRuntime(ctx)
	if err != nil {
		log.Fatalf("creating WASM runtime: %v", err)
	}
	defer rt.Close(ctx)

	// Start transform service
	transformSvc, err := transform.NewService(ctx, *wasmDir, rt)
	if err != nil {
		log.Fatalf("creating transform service: %v", err)
	}

	go func() {
		log.Printf("Transform service listening on %s", *transformAddr)
		if err := http.ListenAndServe(*transformAddr, transformSvc.Handler()); err != nil {
			log.Fatalf("transform service: %v", err)
		}
	}()

	// Start HTML service
	htmlSvc := html.NewService()
	go func() {
		log.Printf("HTML service listening on %s", *htmlAddr)
		if err := http.ListenAndServe(*htmlAddr, htmlSvc.Handler()); err != nil {
			log.Fatalf("html service: %v", err)
		}
	}()

	// Start orchestrator service
	executor := pipeline.NewExecutor()
	authMw := auth.NewMiddleware()
	orchMux := http.NewServeMux()

	orchMux.Handle("POST /pipe", authMw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req pipeline.ChainRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"invalid request: %s"}`, err.Error()), http.StatusBadRequest)
			return
		}

		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		result, err := executor.ExecuteChain(req, token)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadGateway)
			return
		}
		defer result.Close()

		w.Header().Set("Content-Type", "text/plain")
		io.Copy(w, result)
	})))

	orchMux.Handle("POST /execute", authMw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p pipeline.Pipeline
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"invalid pipeline: %s"}`, err.Error()), http.StatusBadRequest)
			return
		}

		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		result, err := executor.ExecutePipeline(p, token)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadGateway)
			return
		}
		defer result.Close()

		io.Copy(w, result)
	})))

	go func() {
		log.Printf("Orchestrator listening on %s", *orchAddr)
		if err := http.ListenAndServe(*orchAddr, orchMux); err != nil {
			log.Fatalf("orchestrator: %v", err)
		}
	}()

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("Shutting down...")
}
