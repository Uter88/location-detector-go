package locationdetector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Default geocoder is OSM
var defaultGeocoder = GeocoderOSM()

// Detector of location information such as country code and timezone offset
type locationDetector struct {

	// Geocoder for searching coordinates by address
	geocoder Geocoder

	// Polygons with locations
	polygons         []polygon
	isPolygonsLoaded bool
}

// NewLocationDetector creates new locationDetector
func NewLocationDetector() locationDetector {
	return locationDetector{
		geocoder: defaultGeocoder,
	}
}

// SetGeocoder set Geocoder instance for searching coordinates by address
func (ld *locationDetector) SetGeocoder(geocoder Geocoder) {
	ld.geocoder = geocoder
}

// DetectByAddress detect location by address
func (ld *locationDetector) DetectByAddress(ctx context.Context, address string) (result location, err error) {
	lat, lng, err := ld.geocoder.Search(ctx, address)

	if err != nil {
		return result, fmt.Errorf("error resolve coordinates by address: %s", err.Error())
	}

	return ld.DetectByCoordinates(lng, lat)
}

// DetectByCoordinates detect location by coordinates
func (ld *locationDetector) DetectByCoordinates(lng, lat float64) (result location, err error) {
	if !ld.isPolygonsLoaded {
		if err = ld.LoadPolygons(); err != nil {
			return result, fmt.Errorf("error load polygons: %s", err.Error())
		}
	}

	for _, p := range ld.polygons {
		if p.contains(lng, lat) {
			p.location.initTimezone()

			return p.location, nil
		}
	}

	return result, errors.New("location not found")
}

// LoadPolygons unmarshall polygons from source file
func (ld *locationDetector) LoadPolygons() error {
	err := json.Unmarshal(polygonsData, &ld.polygons)
	ld.isPolygonsLoaded = err == nil

	return err
}
