// Package geocoding finds places by name with Open-Meteo's geocoding API
// (https://open-meteo.com/en/docs/geocoding-api).
package geocoding

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultURL is the API's root.
const DefaultURL = "https://geocoding-api.open-meteo.com/v1"

// Client asks one geocoding API.
type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a client for the API at baseURL, such as DefaultURL.
func New(baseURL string) *Client {
	return &Client{baseURL: strings.TrimSuffix(baseURL, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

// Query is a search by name.
type Query struct {
	Name     string
	Country  string // ISO 3166-1 alpha-2, such as "HR"; "" for anywhere
	Language string // for the names of places and their regions, such as "hr"
	Count    int    // the most results to return
}

// Result is one match, reduced to what search uses.
type Result struct {
	Name        string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	FeatureCode string  `json:"feature_code"` // GeoNames feature code: PPL… for settlements
	CountryCode string  `json:"country_code"`
	Admin1      string  `json:"admin1"` // the first-level region, such as a Croatian county
}

// Search returns the places matching q, the best match first: larger places
// before smaller ones of one name. Two letters match exactly, three or more
// fuzzily.
func (c *Client) Search(ctx context.Context, q Query) ([]Result, error) {
	params := url.Values{"name": {q.Name}, "format": {"json"}}
	if q.Count > 0 {
		params.Set("count", strconv.Itoa(q.Count))
	}
	if q.Language != "" {
		params.Set("language", q.Language)
	}
	if q.Country != "" {
		params.Set("countryCode", q.Country)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoding: unexpected status %d", resp.StatusCode)
	}
	// results is absent when nothing matches.
	var body struct {
		Results []Result `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("geocoding: %w", err)
	}
	return body.Results, nil
}

// gone are settlements that no longer exist: historical, abandoned, destroyed.
var gone = map[string]bool{"PPLH": true, "PPLQ": true, "PPLW": true, "PPLCH": true}

// Settlements keeps the results that are existing settlements in country, at
// most limit, in their order. It drops airfields, stations and other features
// a search by name also finds.
func Settlements(results []Result, country string, limit int) []Result {
	kept := make([]Result, 0, min(limit, len(results)))
	for _, r := range results {
		if len(kept) == limit {
			break
		}
		if r.CountryCode != country || !strings.HasPrefix(r.FeatureCode, "PPL") || gone[r.FeatureCode] {
			continue
		}
		kept = append(kept, r)
	}
	return kept
}
