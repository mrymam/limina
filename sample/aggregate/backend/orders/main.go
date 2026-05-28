package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]any{
			{"id": 101, "item": "Book", "price": 1200},
			{"id": 102, "item": "Pen", "price": 300},
		})
	})

	log.Println("orders backend listening on :9002")
	if err := http.ListenAndServe(":9002", mux); err != nil {
		log.Fatal(err)
	}
}
