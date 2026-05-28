package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":    1,
			"name":  "Alice",
			"email": "alice@example.com",
		})
	})

	log.Println("user backend listening on :9001")
	if err := http.ListenAndServe(":9001", mux); err != nil {
		log.Fatal(err)
	}
}
