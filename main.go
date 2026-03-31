package main

import (
	"fmt"
	"net/http"
)

func main() {

	// Step 1: initialize cache
	cache := NewCache()

	// Step 2: initialize service
	service := NewCountryService(cache)

	// Step 3: initialize handler
	handler := NewHandler(service)

	// Step 4: route
	http.HandleFunc("/api/countries/search", handler.SearchCountry)

	fmt.Println("Server running on port 8000")

	// Step 5: start server
	http.ListenAndServe(":8000", nil)
}