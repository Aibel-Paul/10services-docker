package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Cart struct {
	ID     int      `json:"id"`
	UserID int      `json:"user_id"`
	Items  []string `json:"items"`
}

var carts []Cart
var nextID = 1

func cartHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(carts)
	case http.MethodPost:
		var c Cart
		json.NewDecoder(r.Body).Decode(&c)
		c.ID = nextID
		nextID++
		carts = append(carts, c)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", cartHandler)
	fmt.Println("cart-service running on :9005")
	http.ListenAndServe(":9005", nil)
}
