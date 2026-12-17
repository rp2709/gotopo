package evaluation

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSummarizeSunExposureErrors(t *testing.T) {
	summary := summarizeSunExposureErrors([][]float64{
		{-1, 0, 1},
		{2, 3, math.NaN(), math.Inf(1)},
	})
	if summary.matched != 5 || summary.excluded != 2 {
		t.Fatalf("matched/excluded = %d/%d, want 5/2", summary.matched, summary.excluded)
	}
	if summary.min != -1 || summary.firstQ != 0 || summary.median != 1 || summary.thirdQ != 2 || summary.max != 3 {
		t.Errorf("summary statistics = (%v, %v, %v, %v, %v), want (-1, 0, 1, 2, 3)", summary.min, summary.firstQ, summary.median, summary.thirdQ, summary.max)
	}
}

func TestSummarizeSunExposureErrorsEmpty(t *testing.T) {
	summary := summarizeSunExposureErrors([][]float64{{math.NaN(), math.Inf(-1)}})
	if summary.matched != 0 || summary.excluded != 2 {
		t.Errorf("matched/excluded = %d/%d, want 0/2", summary.matched, summary.excluded)
	}
}

func TestWriteSunExposureReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sun-exposure.html")
	err := writeSunExposureReport(path,
		[][]float64{{-0.8, -0.2, 0.1, math.NaN()}},
		[][]float64{{-0.5, 0.0, 0.4, math.Inf(1)}},
	)
	if err != nil {
		t.Fatalf("writeSunExposureReport() error = %v", err)
	}

	report, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	for _, expected := range []string{
		"Sensor vs DSM sun exposure error",
		"Original GPS positions",
		"Snapped-to-network positions",
		"finite pairs: 3; excluded: 1",
	} {
		if !strings.Contains(string(report), expected) {
			t.Errorf("report does not contain %q", expected)
		}
	}
}

func TestSunRayAngles(t *testing.T) {
	const tolerance = 1e-12
	tests := []struct {
		name              string
		azimuth, altitude float64
		wantAzimuth       float64
		wantZenith        float64
		wantAboveHorizon  bool
		wantValid         bool
	}{
		{name: "north above horizon", azimuth: 0, altitude: math.Pi / 4, wantAzimuth: math.Pi / 2, wantZenith: math.Pi / 4, wantAboveHorizon: true, wantValid: true},
		{name: "east above horizon", azimuth: math.Pi / 2, altitude: math.Pi / 6, wantAzimuth: 0, wantZenith: math.Pi / 3, wantAboveHorizon: true, wantValid: true},
		{name: "below horizon", azimuth: 1, altitude: -0.1, wantAzimuth: math.Pi/2 - 1, wantZenith: math.Pi/2 + 0.1, wantValid: true},
		{name: "invalid angles", azimuth: math.NaN(), altitude: 0, wantValid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			azimuth, zenith, aboveHorizon, valid := sunRayAngles(tt.azimuth, tt.altitude)
			if valid != tt.wantValid || aboveHorizon != tt.wantAboveHorizon {
				t.Fatalf("sunRayAngles() valid/aboveHorizon = %t/%t, want %t/%t", valid, aboveHorizon, tt.wantValid, tt.wantAboveHorizon)
			}
			if valid && (math.Abs(azimuth-tt.wantAzimuth) > tolerance || math.Abs(zenith-tt.wantZenith) > tolerance) {
				t.Errorf("ray angles = (%v, %v), want (%v, %v)", azimuth, zenith, tt.wantAzimuth, tt.wantZenith)
			}
		})
	}
}
