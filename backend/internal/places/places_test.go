package places

import (
	"strings"
	"testing"

	"github.com/h00s/weather/internal/geo"
)

func TestParse(t *testing.T) {
	places, err := Parse(strings.NewReader("# comment\nDaruvar\t45.59056\t17.225\t01\t7440\n\nZagreb\t45.81444\t15.97798\t21\t663592\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := Place{Name: "Daruvar", Coordinates: geo.Coordinates{Latitude: 45.59056, Longitude: 17.225}, County: "01", Population: 7440}
	if len(places) != 2 || places[0] != want || places[1].Name != "Zagreb" {
		t.Errorf("places = %+v", places)
	}

	for _, bad := range []string{"Daruvar\t45.59\n", "Daruvar\tx\t17.2\t01\t1\n", "Daruvar\t45.5\t17.2\t01\tmany\n"} {
		if _, err := Parse(strings.NewReader(bad)); err == nil {
			t.Errorf("Parse(%q) accepted a bad line", bad)
		}
	}
}

func TestNearestLetsLargerPlacesReachFurther(t *testing.T) {
	// One degree of longitude at 45°N is 78.7 km: the village sits 3.9 km east of the city.
	places := []Place{
		{Name: "City", Coordinates: geo.Coordinates{Latitude: 45.0, Longitude: 16.0}, County: "21", Population: 600_000}, // radius ≈ 14.7 km
		{Name: "Village", Coordinates: geo.Coordinates{Latitude: 45.0, Longitude: 16.05}, County: "20"},                  // radius 1 km
	}
	cases := []struct {
		at   geo.Coordinates
		want string // "" for no place
	}{
		{geo.Coordinates{Latitude: 45.0, Longitude: 16.04}, "City"},     // 0.8 km from the village, but well inside the city's reach
		{geo.Coordinates{Latitude: 45.0, Longitude: 16.049}, "Village"}, // right at the village
		{geo.Coordinates{Latitude: 45.0, Longitude: 16.2}, "Village"},   // the city is 15.7 km away, beyond reach; the village 11.8 km
		{geo.Coordinates{Latitude: 45.0, Longitude: 16.3}, ""},          // nothing within 15 km
		{geo.Coordinates{Latitude: 46.5, Longitude: 16.0}, ""},
	}
	for _, c := range cases {
		got, ok := Nearest(places, c.at)
		if c.want == "" && ok {
			t.Errorf("Nearest(%v) = %s, want none", c.at, got.Name)
		}
		if c.want != "" && (!ok || got.Name != c.want) {
			t.Errorf("Nearest(%v) = %s (%v), want %s", c.at, got.Name, ok, c.want)
		}
	}
}
