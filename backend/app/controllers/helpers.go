package controllers

import (
	"github.com/go-raptor/raptor/v4"
	"github.com/go-raptor/raptor/v4/errs"
	"github.com/h00s/weather/internal/geo"
)

// coordinates reads the lat and lon query parameters, rounded to the ~1 km cell
// that every upstream request and cache key uses. A missing or invalid one is a 400.
func coordinates(ctx *raptor.Context) (geo.Coordinates, error) {
	at, err := geo.Parse(ctx.QueryParam("lat"), ctx.QueryParam("lon"))
	if err != nil {
		return geo.Coordinates{}, errs.NewErrorBadRequest(err.Error())
	}
	return at.Rounded(), nil
}
