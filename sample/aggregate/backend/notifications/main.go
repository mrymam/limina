package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notifications", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]any{
			{"id": 1, "message": "Welcome!", "read": false},
			{"id": 2, "message": "Your order has shipped.", "read": true},
		})
	})

	log.Println("notifications backend listening on :9003")
	if err := http.ListenAndServe(":9003", mux); err != nil {
		log.Fatal(err)
	}
}
