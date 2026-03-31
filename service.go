package main

import (
	"fmt"
)

// Service struct
type CountryService struct {
	cache       Cache
	fetchCountry func(string) (*Country, error)
}

// Constructor
func NewCountryService(cache Cache) *CountryService {
	return &CountryService{
		cache: cache,
		fetchCountry: FetchCountry,
	}
}

// Main function (core logic)
func (s *CountryService) GetCountry(name string) (*Country, error) {

	// Step 1: Check cache
	if data, found := s.cache.Get(name); found {
		fmt.Println("Cache HIT")
		return data.(*Country), nil
	}

	fmt.Println("Cache MISS")

	// Step 2: Call external API
	country, err := s.fetchCountry(name)
	if err != nil {
		return nil, err
	}

	// Step 3: Store in cache
	s.cache.Set(name, country)

	// Step 4: Return response
	return country, nil
}