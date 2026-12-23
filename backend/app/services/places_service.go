package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-raptor/raptor/v4"
	"github.com/h00s/weather/internal/cache"
	"github.com/h00s/weather/internal/geo"
	"github.com/h00s/weather/internal/geocoding"
	"github.com/h00s/weather/internal/places"
)

const (
	searchTTL         = 24 * time.Hour // place names don't move
	maxCachedSearches = 2000
	searchLimit       = 10
	// searchCount is asked of the API: the filter drops airfields, stations and
	// other features, so ask for more than searchLimit.
	searchCount = 20
)

// PlacesService names locations after Croatian settlements and finds them by
// name through Open-Meteo's geocoding API. APP_GEOCODING_URL overrides its root
// (tests).
type PlacesService struct {
	raptor.Service

	Upstream *UpstreamService

	settlements []places.Place
	geocoder    *geocoding.Client
	searches    *cache.Keyed[string, []geocoding.Result]
}

func (s *PlacesService) Setup() error {
	settlements, err := places.Croatia()
	if err != nil {
		return fmt.Errorf("places dataset: %w", err)
	}
	s.settlements = settlements
	s.geocoder = geocoding.New(s.Config.AppString("geocoding_url", geocoding.DefaultURL))
	s.searches = cache.NewKeyed[string, []geocoding.Result](searchTTL, maxCachedSearches)
	return nil
}

// Nearest is the settlement at at; ok is false abroad or out at sea.
func (s *PlacesService) Nearest(at geo.Coordinates) (places.Place, bool) {
	return places.Nearest(s.settlements, at)
}

// Search finds Croatian settlements by name, the best match first. When the
// geocoding API fails it returns the last answer to the same query, or the
// error when there is none.
func (s *PlacesService) Search(ctx context.Context, query string) ([]geocoding.Result, error) {
	results, _, err := s.searches.Get(ctx, strings.ToLower(query), func(ctx context.Context) ([]geocoding.Result, error) {
		results, err := s.geocode(ctx, query)
		if err != nil {
			s.Log.Warn("Open-Meteo geocoding request failed", "error", err)
		}
		return results, err
	})
	return results, err
}

func (s *PlacesService) geocode(ctx context.Context, query string) ([]geocoding.Result, error) {
	if err := s.Upstream.Take(); err != nil {
		return nil, err
	}
	results, err := s.geocoder.Search(ctx, geocoding.Query{Name: query, Country: "HR", Language: "hr", Count: searchCount})
	if err != nil {
		return nil, err
	}
	return geocoding.Settlements(results, "HR", searchLimit), nil
}
