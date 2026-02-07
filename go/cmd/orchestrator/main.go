package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/dnewcome/edgepipes/internal/auth"
	"github.com/dnewcome/edgepipes/internal/pipeline"
)

func main() {
	addr := flag.String("addr", ":3000", "Listen address")
	flag.Parse()

	executor := pipeline.NewExecutor()
	authMw := auth.NewMiddleware()
	mux := http.NewServeMux()

	mux.Handle("POST /pipe", authMw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	mux.Handle("POST /execute", authMw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	log.Printf("Orchestrator listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
