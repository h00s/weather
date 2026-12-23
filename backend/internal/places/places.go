// Package places names points in Croatia after its settlements, from a GeoNames
// extract (CC BY 4.0) that cmd/genplaces writes and the binary embeds.
package places

import (
	"bufio"
	"cmp"
	_ "embed"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/h00s/weather/internal/geo"
)

//go:embed data/hr-places.tsv
var croatiaTSV string

// Place is a Croatian settlement.
type Place struct {
	Name string
	geo.Coordinates
	County     string // GeoNames admin1 code, a key of Counties
	Population int
}

// Croatia is every settlement in the embedded dataset.
func Croatia() ([]Place, error) {
	return Parse(strings.NewReader(croatiaTSV))
}

// Parse reads the tab-separated dataset cmd/genplaces writes: name, latitude,
// longitude, county code and population per line; # starts a comment.
func Parse(r io.Reader) ([]Place, error) {
	var places []Place
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			return nil, fmt.Errorf("line %d: %d fields, want 5", n, len(f))
		}
		lat, errLat := strconv.ParseFloat(f[1], 64)
		lon, errLon := strconv.ParseFloat(f[2], 64)
		population, errPop := strconv.Atoi(f[4])
		if err := cmp.Or(errLat, errLon, errPop); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		places = append(places, Place{Name: f[0], Coordinates: geo.Coordinates{Latitude: lat, Longitude: lon}, County: f[3], Population: population})
	}
	return places, scanner.Err()
}

// reachKm is how far a point may be from every settlement and still be named:
// farther, it is abroad or out at sea.
const reachKm = 15

// Nearest names the settlement a point is in. Larger places reach further:
// distance counts in units of a place's radius, max(1 km, 0.6 km·√(population/1000)),
// so a point in Maksimir is Zagreb (3 km from a city of 660,000) and not the
// village 1.5 km away, while a field near Daruvar is the hamlet beside it.
// ok is false when no settlement lies within reachKm.
func Nearest(places []Place, at geo.Coordinates) (place Place, ok bool) {
	best := math.Inf(1)
	for _, p := range places {
		// A cheap box first: 0.2° of latitude and 0.3° of longitude both exceed
		// 15 km across Croatia, so this only skips places out of reach.
		if math.Abs(p.Latitude-at.Latitude) > 0.2 || math.Abs(p.Longitude-at.Longitude) > 0.3 {
			continue
		}
		d := geo.DistanceKm(at, p.Coordinates)
		if d > reachKm {
			continue
		}
		if score := d / p.radiusKm(); score < best {
			place, best, ok = p, score, true
		}
	}
	return place, ok
}

func (p Place) radiusKm() float64 {
	return max(1, 0.6*math.Sqrt(float64(p.Population)/1000))
}
