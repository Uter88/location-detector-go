package locationdetector

import (
	_ "embed"
)

//go:embed polygons.json
var polygonsData []byte

// Polygon with location and coordinates
type polygon struct {
	location

	// Multipolygon coordinates
	Coordinates coordinates `json:"coordinates"`
}

// coordinates of polygon
type coordinates [][][2]float64

// contains checking that coordinates are in polygons by Ray Casting alogorythm
func (p *polygon) contains(lng, lat float64) bool {
	for _, ring := range p.Coordinates {
		if pointInRing(lng, lat, ring) {
			return true
		}
	}

	return false
}

// pointInRing check for point in coordinates ring
func pointInRing(lng, lat float64, ring [][2]float64) (inside bool) {
	if len(ring) < 3 {
		return
	}

	n := len(ring)

	for i, j := 0, n-1; i < n; i++ {
		xi, yi := ring[i][0], ring[i][1]
		xj, yj := ring[j][0], ring[j][1]

		if (lat == yi && lng == xi) || (lat == yj && lng == xj) {
			return true
		}

		intersect := ((yi > lat) != (yj > lat)) &&
			(lng < (xj-xi)*(lat-yi)/(yj-yi)+xi)

		if intersect {
			inside = !inside
		}

		j = i
	}

	return
}
