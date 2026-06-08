package main

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	addr := env("FINSETTLE_DASHBOARD_ADDR", ":8090")
	indexerURL := env("FINSETTLE_INDEXER_URL", "http://localhost:8081")
	settlementURL := env("FINSETTLE_SETTLEMENT_URL", "http://localhost:8080")

	staticRoot, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/dashboard/health", healthHandler(indexerURL, settlementURL))
	mux.HandleFunc("/favicon.ico", faviconHandler)
	mux.Handle("/api/indexer/", proxyHandler(indexerURL, "/api/indexer"))
	mux.Handle("/api/settlement/", proxyHandler(settlementURL, "/api/settlement"))
	mux.Handle("/", http.FileServer(http.FS(staticRoot)))

	log.Printf("dashboard listening on %s", addr)
	log.Printf("indexer upstream: %s", indexerURL)
	log.Printf("settlement upstream: %s", settlementURL)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func proxyHandler(target string, prefix string) http.Handler {
	targetURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("invalid upstream url %s: %v", target, err)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.URL.Path = strings.TrimPrefix(req.URL.Path, prefix)
		if req.URL.Path == "" {
			req.URL.Path = "/"
		}
		req.Host = targetURL.Host
	}
	return proxy
}

func healthHandler(indexerURL string, settlementURL string) http.HandlerFunc {
	client := &http.Client{Timeout: 2 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"indexer":    upstreamHealth(r.Context(), client, indexerURL+"/healthz"),
			"settlement": upstreamHealth(r.Context(), client, settlementURL+"/healthz"),
		})
	}
}

func upstreamHealth(ctx context.Context, client *http.Client, endpoint string) map[string]any {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return map[string]any{"online": false, "error": err.Error()}
	}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]any{"online": false, "error": err.Error()}
	}
	defer resp.Body.Close()

	result := map[string]any{"online": resp.StatusCode >= 200 && resp.StatusCode < 300}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		result["error"] = resp.Status
	}
	return result
}

func faviconHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func env(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
