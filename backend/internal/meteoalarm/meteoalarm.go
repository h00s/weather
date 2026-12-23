// Package meteoalarm reads weather warnings from Meteoalarm's country feeds
// (https://feeds.meteoalarm.org) and picks out the ones that concern an area.
package meteoalarm

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DefaultURL is the feeds' host.
const DefaultURL = "https://feeds.meteoalarm.org"

// Client reads one Meteoalarm host.
type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a client for the feeds at baseURL, such as DefaultURL.
func New(baseURL string) *Client {
	return &Client{baseURL: strings.TrimSuffix(baseURL, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

// Alerts returns every alert in a country's feed, such as "croatia" for DHMZ's.
func (c *Client) Alerts(ctx context.Context, country string) ([]Alert, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/warnings/feeds-"+country, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("meteoalarm: unexpected status %d", resp.StatusCode)
	}
	alerts, err := parseFeed(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("meteoalarm: %w", err)
	}
	return alerts, nil
}

// parseFeed reads a country feed's alerts.
func parseFeed(r io.Reader) ([]Alert, error) {
	var feed struct {
		Warnings []struct {
			Alert Alert `json:"alert"`
		} `json:"warnings"`
	}
	if err := json.NewDecoder(r).Decode(&feed); err != nil {
		return nil, err
	}
	alerts := make([]Alert, len(feed.Warnings))
	for i, w := range feed.Warnings {
		alerts[i] = w.Alert
	}
	return alerts, nil
}

// Alert is a CAP alert, reduced to the fields Active reads.
type Alert struct {
	Identifier string `json:"identifier"`
	MsgType    string `json:"msgType"`    // Alert, Update or Cancel
	References string `json:"references"` // "sender,identifier,sent" triplets it replaces
	Info       []Info `json:"info"`       // one per language
}

type Info struct {
	Language     string    `json:"language"`
	Event        string    `json:"event"`
	Description  string    `json:"description"`
	Onset        time.Time `json:"onset"`
	Expires      time.Time `json:"expires"`
	ResponseType []string  `json:"responseType"`
	Parameter    []struct {
		ValueName string `json:"valueName"`
		Value     string `json:"value"`
	} `json:"parameter"`
	Area []struct {
		AreaDesc string `json:"areaDesc"`
		Geocode  []struct {
			ValueName string `json:"valueName"` // EMMA_ID or NUTS3
			Value     string `json:"value"`
		} `json:"geocode"`
	} `json:"area"`
}

// Warning is a yellow, orange or red warning, in the feed's Croatian text when
// it has one.
type Warning struct {
	Level       string // yellow, orange, red
	Type        string // wind, snow-ice, thunderstorm, fog, high-temperature, …
	Event       string // headline, e.g. "Žuto upozorenje za vjetar"
	Description string
	Onset       time.Time
	Expires     time.Time
}

// Meteoalarm awareness types by number.
var warningTypes = map[int]string{
	1: "wind", 2: "snow-ice", 3: "thunderstorm", 4: "fog", 5: "high-temperature",
	6: "low-temperature", 7: "coastal-event", 8: "forest-fire", 9: "avalanche",
	10: "rain", 12: "flooding", 13: "rain-flood",
}

var warningLevels = map[int]string{2: "yellow", 3: "orange", 4: "red"}

// Active returns the yellow, orange and red warnings for any of areas (an
// areaDesc or a NUTS3 code) that are in force at some point from from to
// until, most severe first. Cancelled alerts and alerts a later update
// replaced are dropped.
func Active(alerts []Alert, areas []string, from, until time.Time) []Warning {
	replaced := map[string]bool{}
	for _, a := range alerts {
		for ref := range strings.FieldsSeq(a.References) {
			if parts := strings.Split(ref, ","); len(parts) == 3 {
				replaced[parts[1]] = true
			}
		}
	}

	type ranked struct {
		Warning
		severity int
	}
	var found []ranked
	seen := map[Warning]bool{}
	for _, a := range alerts {
		if a.MsgType == "Cancel" || replaced[a.Identifier] {
			continue
		}
		info := croatian(a.Info)
		if info == nil || !info.covers(areas) || slices.Contains(info.ResponseType, "AllClear") {
			continue
		}
		if !info.Expires.After(from) || info.Onset.After(until) {
			continue
		}
		severity := info.number("awareness_level")
		level, ok := warningLevels[severity]
		if !ok {
			continue // green: no warning
		}
		w := Warning{
			Level:       level,
			Type:        warningTypes[info.number("awareness_type")],
			Event:       info.Event,
			Description: info.Description,
			Onset:       info.Onset,
			Expires:     info.Expires,
		}
		if seen[w] {
			continue
		}
		seen[w] = true
		found = append(found, ranked{w, severity})
	}

	slices.SortStableFunc(found, func(a, b ranked) int {
		return cmp.Or(cmp.Compare(b.severity, a.severity), a.Onset.Compare(b.Onset))
	})
	out := make([]Warning, len(found))
	for i, f := range found {
		out[i] = f.Warning
	}
	return out
}

// croatian picks the hr-HR info block, else the first.
func croatian(infos []Info) *Info {
	for i := range infos {
		if infos[i].Language == "hr-HR" {
			return &infos[i]
		}
	}
	if len(infos) > 0 {
		return &infos[0]
	}
	return nil
}

// covers reports whether the info's area is one of areas, by its areaDesc or its
// NUTS3 code. EMMA_IDs are ignored: they share the HR0xx space with NUTS3 codes
// (Splitsko-dalmatinska's EMMA_ID HR027 is Karlovačka's NUTS3), so matching them
// put coastal warnings on inland counties.
func (info *Info) covers(areas []string) bool {
	for _, a := range info.Area {
		for _, area := range areas {
			if strings.EqualFold(a.AreaDesc, area) {
				return true
			}
			for _, g := range a.Geocode {
				if g.ValueName == "NUTS3" && strings.EqualFold(g.Value, area) {
					return true
				}
			}
		}
	}
	return false
}

// number reads the leading number of a parameter such as "2; yellow; Moderate".
func (info *Info) number(name string) int {
	for _, p := range info.Parameter {
		if p.ValueName == name {
			first, _, _ := strings.Cut(p.Value, ";")
			n, _ := strconv.Atoi(strings.TrimSpace(first))
			return n
		}
	}
	return 0
}
