package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Payment struct {
	ID      int     `json:"id"`
	OrderID int     `json:"order_id"`
	Amount  float64 `json:"amount"`
	Status  string  `json:"status"`
}

var payments []Payment
var nextID = 1

func paymentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(payments)
	case http.MethodPost:
		var p Payment
		json.NewDecoder(r.Body).Decode(&p)
		p.ID = nextID
		nextID++
		p.Status = "paid"
		payments = append(payments, p)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", paymentsHandler)
	fmt.Println("payment-service running on :9003")
	http.ListenAndServe(":9003", nil)
}
