package services

import (
	"context"
	"time"

	"github.com/go-raptor/raptor/v4"
	"github.com/h00s/weather/internal/cache"
	"github.com/h00s/weather/internal/meteoalarm"
)

const (
	meteoalarmFeed = "croatia" // DHMZ's warnings
	warningsTTL    = 15 * time.Minute
	// warningLookahead is how far ahead an upcoming warning is already shown:
	// today and tomorrow.
	warningLookahead = 48 * time.Hour
)

// WarningsService reads DHMZ's weather warnings from Meteoalarm's Croatian
// feed: one feed for the whole country, cached once. APP_METEOALARM_URL
// overrides the feed host (tests).
type WarningsService struct {
	raptor.Service

	feed  *meteoalarm.Client
	cache *cache.Stale[[]meteoalarm.Alert]
}

func (s *WarningsService) Setup() error {
	s.feed = meteoalarm.New(s.Config.AppString("meteoalarm_url", meteoalarm.DefaultURL))
	s.cache = cache.NewStale[[]meteoalarm.Alert](warningsTTL)
	return nil
}

// Active returns the warnings for any of areas (see places.County) in force now
// or starting within warningLookahead, most severe first. When Meteoalarm fails
// it works from the last alerts it has; it errors only when it has none.
func (s *WarningsService) Active(ctx context.Context, areas []string) ([]meteoalarm.Warning, error) {
	alerts, _, err := s.cache.Get(ctx, s.fetch)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return meteoalarm.Active(alerts, areas, now, now.Add(warningLookahead)), nil
}

func (s *WarningsService) fetch(ctx context.Context) ([]meteoalarm.Alert, error) {
	alerts, err := s.feed.Alerts(ctx, meteoalarmFeed)
	if err != nil {
		s.Log.Warn("Meteoalarm request failed", "error", err)
	}
	return alerts, err
}
