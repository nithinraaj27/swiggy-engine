package dispatch

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	repo  *Repository
	queue chan Order
}

func NewHandler(repo *Repository, queue chan Order) *Handler {
	return &Handler{
		repo:  repo,
		queue: queue,
	}
}

func (h *Handler) CreateOrderHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var body DispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	newOrder, err := h.repo.saveOrder(body.Restaurant, body.Item)
	if err != nil {
		http.Error(w, "Failed to save order to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.queue <- newOrder

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(newOrder)
}

func (h *Handler) TrackOrderHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	orders, err := h.repo.fetchAll()
	if err != nil {
		http.Error(w, "Failed to fetch orders: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}
