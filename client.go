package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// API response structure (only required fields)
type CountryAPIResponse []struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`

	Capital    []string `json:"capital"`
	Population int      `json:"population"`

	Currencies map[string]struct {
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
	} `json:"currencies"`
}

// Final response structure
type Country struct {
	Name       string `json:"name"`
	Capital    string `json:"capital"`
	Currency   string `json:"currency"`
	Population int    `json:"population"`
}

// FetchCountry calls external API and returns formatted result
func FetchCountry(name string) (*Country, error) {

	// Step 1: context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	url := "https://restcountries.com/v3.1/name/" + name

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Step 2: decode response
	var apiResponse CountryAPIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	if err != nil {
		return nil, err
	}

	if len(apiResponse) == 0 {
		return nil, fmt.Errorf("no country found")
	}

	// Step 3: find exact match (IMPORTANT FIX)
	var data = apiResponse[0] // fallback

	for _, country := range apiResponse {
		if strings.EqualFold(country.Name.Common, name) {
			data = country
			break
		}
	}

	// Step 4: extract currency symbol
	var currency string
	for _, c := range data.Currencies {
		currency = c.Symbol
		break
	}

	// Step 5: handle capital safely
	capital := ""
	if len(data.Capital) > 0 {
		capital = data.Capital[0]
	}

	// Step 6: final response
	result := &Country{
		Name:       data.Name.Common,
		Capital:    capital,
		Currency:   currency,
		Population: data.Population,
	}

	return result, nil
}