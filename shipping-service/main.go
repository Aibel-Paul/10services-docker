package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Shipment struct {
	ID      int    `json:"id"`
	OrderID int    `json:"order_id"`
	Address string `json:"address"`
	Status  string `json:"status"`
}

var shipments []Shipment
var nextID = 1

func shippingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(shipments)
	case http.MethodPost:
		var s Shipment
		json.NewDecoder(r.Body).Decode(&s)
		s.ID = nextID
		nextID++
		shipments = append(shipments, s)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(s)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", shippingHandler)
	fmt.Println("shipping-service running on :9006")
	http.ListenAndServe(":9006", nil)
}
