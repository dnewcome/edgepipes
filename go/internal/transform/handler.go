package transform

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/dnewcome/edgepipes/internal/auth"
	"github.com/dnewcome/edgepipes/internal/wasm"
)

type Service struct {
	runtime    *wasm.Runtime
	authMiddleware *auth.Middleware
	transforms []string
}

func NewService(ctx context.Context, wasmDir string, rt *wasm.Runtime) (*Service, error) {
	s := &Service{
		runtime:    rt,
		authMiddleware: auth.NewMiddleware(),
	}

	entries, err := os.ReadDir(wasmDir)
	if err != nil {
		return nil, fmt.Errorf("reading transforms directory %q: %w", wasmDir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".wasm") {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".wasm")
		path := filepath.Join(wasmDir, entry.Name())

		wasmBytes, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading %q: %w", path, err)
		}

		if err := rt.LoadModule(ctx, name, wasmBytes, wasm.DefaultLimits); err != nil {
			return nil, fmt.Errorf("loading module %q: %w", name, err)
		}

		s.transforms = append(s.transforms, name)
		log.Printf("loaded transform: %s (%s)", name, path)
	}

	return s, nil
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()

	// Health check - no auth required
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// OpenAPI spec - no auth required
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		spec := BuildOpenAPISpec(s.transforms)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(spec)
	})

	// Register a handler for each loaded WASM transform
	for _, name := range s.transforms {
		transformName := name
		mux.Handle("POST /"+transformName, s.authMiddleware.Wrap(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer r.Body.Close()

				w.Header().Set("Content-Type", "text/plain")

				// Flush after writing so chunked encoding works
				if err := s.runtime.Execute(r.Context(), transformName, r.Body, w); err != nil {
					log.Printf("transform %s error: %v", transformName, err)
					// If we haven't written headers yet, send error
					http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
					return
				}

				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
			}),
		))
	}

	return mux
}
