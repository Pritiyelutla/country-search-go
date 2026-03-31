package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Mock service
type MockService struct{}

func (m *MockService) GetCountry(name string) (*Country, error) {
	return &Country{
		Name:       "India",
		Capital:    "New Delhi",
		Currency:   "₹",
		Population: 100,
	}, nil
}

func TestSearchCountrySuccess(t *testing.T) {
	handler := &Handler{
		service: &CountryService{
			cache: NewCache(),
			fetchCountry: func(name string) (*Country, error) {
				return &Country{
					Name:       "India",
					Capital:    "New Delhi",
					Currency:   "₹",
					Population: 100,
				}, nil
			},
		},
	}

	req := httptest.NewRequest("GET", "/api/countries/search?name=India", nil)
	w := httptest.NewRecorder()

	handler.SearchCountry(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestSearchCountryMissingParam(t *testing.T) {
	handler := &Handler{
		service: NewCountryService(NewCache()),
	}

	req := httptest.NewRequest("GET", "/api/countries/search", nil)
	w := httptest.NewRecorder()

	handler.SearchCountry(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", resp.StatusCode)
	}
}