package models

import (
	"slices"
	"testing"

	"github.com/h00s/weather/internal/geo"
	"github.com/h00s/weather/internal/geocoding"
	"github.com/h00s/weather/internal/places"
)

func TestNewPlaceResponseNamesTheCounty(t *testing.T) {
	got := NewPlaceResponse(places.Place{Name: "Daruvar", Coordinates: geo.Coordinates{Latitude: 45.59056, Longitude: 17.225}, County: "01"})
	want := PlaceResponse{Name: "Daruvar", County: "Bjelovarsko-bilogorska županija", Latitude: 45.59056, Longitude: 17.225}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewSearchResponsesKeepsOrderAndCounty(t *testing.T) {
	got := NewSearchResponses([]geocoding.Result{
		{Name: "Daruvar", Latitude: 45.59056, Longitude: 17.225, FeatureCode: "PPLA2", CountryCode: "HR", Admin1: "Bjelovarsko-bilogorska županija"},
		{Name: "Daruvarski Vinogradi", Latitude: 45.60251, Longitude: 17.25084, FeatureCode: "PPL", CountryCode: "HR", Admin1: "Bjelovarsko-bilogorska županija"},
	})
	want := []PlaceResponse{
		{Name: "Daruvar", County: "Bjelovarsko-bilogorska županija", Latitude: 45.59056, Longitude: 17.225},
		{Name: "Daruvarski Vinogradi", County: "Bjelovarsko-bilogorska županija", Latitude: 45.60251, Longitude: 17.25084},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if got := NewSearchResponses(nil); got == nil || len(got) != 0 {
		t.Errorf("no results = %#v, want an empty, non-nil slice", got)
	}
}
