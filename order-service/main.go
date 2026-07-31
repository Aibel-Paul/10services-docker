package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Order struct {
	ID     int      `json:"id"`
	UserID int      `json:"user_id"`
	Items  []string `json:"items"`
	Total  float64  `json:"total"`
}

var orders []Order
var nextID = 1

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(orders)
	case http.MethodPost:
		var o Order
		json.NewDecoder(r.Body).Decode(&o)
		o.ID = nextID
		nextID++
		orders = append(orders, o)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(o)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", ordersHandler)
	fmt.Println("order-service running on :9002")
	http.ListenAndServe(":9002", nil)
}
