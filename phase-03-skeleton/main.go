// Command warehouse boots the Warehouse BC service. For CP3 it only exposes a
// health endpoint: no persistence, no /articles handlers — those arrive in later
// lessons. Kept on the standard library so the domain stays the only thing that
// matters and the module builds with zero external dependencies.
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	addr := ":8081"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("warehouse: listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("warehouse: server error: %v", err)
	}
}
