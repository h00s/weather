package geocoding

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
)

// Recorded from geocoding-api.open-meteo.com (?name=Daruvar&language=hr&countryCode=HR),
// plus a Bosnian and an abandoned place the filter must drop.
const daruvarSearch = `{"results":[
 {"id":3202184,"name":"Daruvar","latitude":45.59056,"longitude":17.225,"feature_code":"PPLA2","country_code":"HR","admin1":"Bjelovarsko-bilogorska županija","population":7440},
 {"id":11500092,"name":"Daruvar","latitude":45.58507,"longitude":17.2114,"feature_code":"AIRF","country_code":"HR","admin1":"Bjelovarsko-bilogorska županija"},
 {"id":12509853,"name":"Daruvarski Vinogradi","latitude":45.60251,"longitude":17.25084,"feature_code":"PPL","country_code":"HR","admin1":"Bjelovarsko-bilogorska županija","population":182},
 {"id":1,"name":"Daruvarac","latitude":44.5,"longitude":18.1,"feature_code":"PPL","country_code":"BA","admin1":"Federacija Bosne i Hercegovine"},
 {"id":2,"name":"Daruvarska Stara","latitude":45.6,"longitude":17.2,"feature_code":"PPLQ","country_code":"HR","admin1":"Bjelovarsko-bilogorska županija"}
],"generationtime_ms":0.31}`

// stub answers /search with body and records the last query it was sent.
func stub(t *testing.T, status int, body string) (*Client, *url.Values) {
	t.Helper()
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			http.NotFound(w, r)
			return
		}
		got = r.URL.Query()
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL + "/"), &got
}

func TestSearchSendsTheQueryAndDecodesResults(t *testing.T) {
	c, query := stub(t, http.StatusOK, daruvarSearch)

	results, err := c.Search(t.Context(), Query{Name: "Daruvar", Country: "HR", Language: "hr", Count: 20})

	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 5 || results[0] != (Result{Name: "Daruvar", Latitude: 45.59056, Longitude: 17.225, FeatureCode: "PPLA2", CountryCode: "HR", Admin1: "Bjelovarsko-bilogorska županija"}) {
		t.Errorf("results = %+v", results)
	}
	want := url.Values{"name": {"Daruvar"}, "countryCode": {"HR"}, "language": {"hr"}, "count": {"20"}, "format": {"json"}}
	for key := range want {
		if query.Get(key) != want.Get(key) {
			t.Errorf("query %s = %q, want %q", key, query.Get(key), want.Get(key))
		}
	}
}

func TestSearchWithNoMatchIsEmpty(t *testing.T) {
	c, _ := stub(t, http.StatusOK, `{"generationtime_ms":0.2}`)

	results, err := c.Search(t.Context(), Query{Name: "Xyzzy"})

	if err != nil || len(results) != 0 {
		t.Errorf("Search = %v, %v; want no results and no error", results, err)
	}
}

func TestSearchFailsOnAnUpstreamError(t *testing.T) {
	c, _ := stub(t, http.StatusServiceUnavailable, "")

	if _, err := c.Search(t.Context(), Query{Name: "Daruvar"}); err == nil {
		t.Error("want an error for a 503")
	}
}

func TestSettlementsKeepsACountrysSettlementsInOrder(t *testing.T) {
	c, _ := stub(t, http.StatusOK, daruvarSearch)
	results, err := c.Search(t.Context(), Query{Name: "Daruvar"})
	if err != nil {
		t.Fatal(err)
	}

	got := Settlements(results, "HR", 10)

	names := make([]string, len(got))
	for i, r := range got {
		names[i] = r.Name
	}
	if want := []string{"Daruvar", "Daruvarski Vinogradi"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
	if got := Settlements(results, "HR", 1); len(got) != 1 || got[0].Name != "Daruvar" {
		t.Errorf("limit 1: %+v", got)
	}
	if got := Settlements(nil, "HR", 10); got == nil || len(got) != 0 {
		t.Errorf("no results = %#v, want an empty, non-nil slice", got)
	}
}
