package models

import (
	"time"

	"github.com/h00s/weather/internal/meteoalarm"
)

type WarningResponse struct {
	Level       string    `json:"level"` // yellow, orange, red
	Type        string    `json:"type"`  // wind, snow-ice, thunderstorm, fog, high-temperature, …
	Event       string    `json:"event"` // Croatian headline, e.g. "Žuto upozorenje za vjetar"
	Description string    `json:"description"`
	Onset       time.Time `json:"onset"`
	Expires     time.Time `json:"expires"`
}

// NewWarningResponses maps DHMZ's warnings, keeping their order (most severe first).
func NewWarningResponses(warnings []meteoalarm.Warning) []WarningResponse {
	res := make([]WarningResponse, len(warnings))
	for i, w := range warnings {
		res[i] = WarningResponse{
			Level:       w.Level,
			Type:        w.Type,
			Event:       w.Event,
			Description: w.Description,
			Onset:       w.Onset,
			Expires:     w.Expires,
		}
	}
	return res
}
