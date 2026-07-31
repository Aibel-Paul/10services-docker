package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Item struct {
	ID        int    `json:"id"`
	ProductID int    `json:"product_id"`
	Qty       int    `json:"qty"`
}

var items []Item
var nextID = 1

func inventoryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		var i Item
		json.NewDecoder(r.Body).Decode(&i)
		i.ID = nextID
		nextID++
		items = append(items, i)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(i)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", inventoryHandler)
	fmt.Println("inventory-service running on :9004")
	http.ListenAndServe(":9004", nil)
}
