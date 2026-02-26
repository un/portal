package main

import (
	"log"
	"net/http"
	"os"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

func main() {
	addr := envOrDefault("RELAY_METRICS_ADDR", "127.0.0.1:9100")
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(controlbackend.PackageName))
	})

	log.Printf("relay bootstrap listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("relay server exited: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
