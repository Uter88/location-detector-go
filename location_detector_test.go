package locationdetector

import "testing"

func BenchmarkLocationDetector(t *testing.B) {
	detector := NewLocationDetector()

	detector.LoadPolygons()

	for t.Loop() {
		detector.DetectByCoordinates(32.84341, 45.59074)
	}
}
