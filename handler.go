package main

import (
	"encoding/json"
	"net/http"
)

// Handler struct
type Handler struct {
	service *CountryService
}

// Constructor
func NewHandler(service *CountryService) *Handler {
	return &Handler{
		service: service,
	}
}

// API Handler function
func (h *Handler) SearchCountry(w http.ResponseWriter, r *http.Request) {

	// Step 1: get query param
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Missing 'name' parameter", http.StatusBadRequest)
		return
	}

	// Step 2: call service
	country, err := h.service.GetCountry(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Step 3: return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(country)
}