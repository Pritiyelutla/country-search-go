package main

import "testing"

func TestServiceCacheHit(t *testing.T) {
	cache := NewCache()

	mockCountry := &Country{
		Name: "India",
	}

	cache.Set("India", mockCountry)

	service := &CountryService{
		cache: cache,
		fetchCountry: func(name string) (*Country, error) {
			t.Error("API should not be called on cache hit")
			return nil, nil
		},
	}

	result, _ := service.GetCountry("India")

	if result.Name != "India" {
		t.Error("Expected India from cache")
	}
}

func TestServiceCacheMiss(t *testing.T) {
	cache := NewCache()

	service := &CountryService{
		cache: cache,
		fetchCountry: func(name string) (*Country, error) {
			return &Country{Name: "India"}, nil
		},
	}

	result, _ := service.GetCountry("India")

	if result.Name != "India" {
		t.Error("Expected India from API")
	}

	// check if stored in cache
	_, found := cache.Get("India")
	if !found {
		t.Error("Expected data to be stored in cache")
	}
}