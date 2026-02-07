package html

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/dnewcome/edgepipes/internal/auth"
)

type StitchRequest struct {
	Template  string            `json:"template"`
	Fragments map[string]string `json:"fragments"`
}

type Service struct {
	authMiddleware *auth.Middleware
}

func NewService() *Service {
	return &Service{
		authMiddleware: auth.NewMiddleware(),
	}
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("POST /stitch", s.authMiddleware.Wrap(http.HandlerFunc(s.handleStitch)))
	mux.HandleFunc("GET /template", s.handleTemplate)
	mux.HandleFunc("GET /user-widget", s.handleUserWidget)
	mux.HandleFunc("GET /recommendations", s.handleRecommendations)

	return mux
}

func (s *Service) handleStitch(w http.ResponseWriter, r *http.Request) {
	var req StitchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request body: %s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	result := req.Template
	for name, content := range req.Fragments {
		marker := fmt.Sprintf("<!-- slot:%s -->", name)
		result = strings.ReplaceAll(result, marker, content)
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(result))
}

func (s *Service) handleTemplate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(exampleTemplate))
}

func (s *Service) handleUserWidget(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(exampleUserWidget))
}

func (s *Service) handleRecommendations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(exampleRecommendations))
}

const exampleTemplate = `<!DOCTYPE html>
<html>
<head><title>Edgepipes Page</title></head>
<body>
  <header><h1>Welcome</h1></header>
  <main>
    <section id="user"><!-- slot:user --></section>
    <section id="recs"><!-- slot:recs --></section>
  </main>
  <footer><p>Assembled by Edgepipes</p></footer>
</body>
</html>`

const exampleUserWidget = `<div class="user-widget">
  <h2>Hello, User!</h2>
  <p>Account: Premium</p>
  <p>Last login: today</p>
</div>`

const exampleRecommendations = `<div class="recommendations">
  <h2>Recommended for you</h2>
  <ul>
    <li>Item A - Popular in your area</li>
    <li>Item B - Based on your history</li>
    <li>Item C - Trending now</li>
  </ul>
</div>`
