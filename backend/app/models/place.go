package models

import (
	"github.com/h00s/weather/internal/geocoding"
	"github.com/h00s/weather/internal/places"
)

// PlaceResponse is a named place to show weather for.
type PlaceResponse struct {
	Name      string  `json:"name"`
	County    string  `json:"county"` // e.g. "Bjelovarsko-bilogorska županija"; "" when unknown
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// NewPlaceResponse maps a settlement from the embedded dataset, naming its county.
func NewPlaceResponse(p places.Place) PlaceResponse {
	return PlaceResponse{Name: p.Name, County: places.Counties[p.County].Name, Latitude: p.Latitude, Longitude: p.Longitude}
}

// NewSearchResponses maps geocoding results, whose Admin1 is already the county's
// Croatian name.
func NewSearchResponses(results []geocoding.Result) []PlaceResponse {
	res := make([]PlaceResponse, len(results))
	for i, r := range results {
		res[i] = PlaceResponse{Name: r.Name, County: r.Admin1, Latitude: r.Latitude, Longitude: r.Longitude}
	}
	return res
}
