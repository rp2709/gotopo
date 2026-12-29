package evaluation

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSummarizeSunExposureErrorsPerTrace(t *testing.T) {
	traces := [][]float64{
		{1, -1, 0},
		{2, 3, math.NaN(), math.Inf(1)},
		{math.Inf(-1)},
	}
	summaries := summarizeSunExposureErrors(traces)
	if len(summaries) != len(traces) {
		t.Fatalf("got %d summaries, want %d", len(summaries), len(traces))
	}
	if summaries[0].matched != 3 || summaries[0].excluded != 0 {
		t.Errorf("trace 1 matched/excluded = %d/%d, want 3/0", summaries[0].matched, summaries[0].excluded)
	}
	if summaries[0].min != -1 || summaries[0].firstQ != -0.5 || summaries[0].median != 0 || summaries[0].thirdQ != 0.5 || summaries[0].max != 1 {
		t.Errorf("trace 1 statistics = (%v, %v, %v, %v, %v), want (-1, -0.5, 0, 0.5, 1)", summaries[0].min, summaries[0].firstQ, summaries[0].median, summaries[0].thirdQ, summaries[0].max)
	}
	if summaries[1].matched != 2 || summaries[1].excluded != 2 {
		t.Errorf("trace 2 matched/excluded = %d/%d, want 2/2", summaries[1].matched, summaries[1].excluded)
	}
	if summaries[1].min != 2 || summaries[1].firstQ != 2.25 || summaries[1].median != 2.5 || summaries[1].thirdQ != 2.75 || summaries[1].max != 3 {
		t.Errorf("trace 2 statistics = (%v, %v, %v, %v, %v), want (2, 2.25, 2.5, 2.75, 3)", summaries[1].min, summaries[1].firstQ, summaries[1].median, summaries[1].thirdQ, summaries[1].max)
	}
	if summaries[2].matched != 0 || summaries[2].excluded != 1 {
		t.Errorf("trace 3 matched/excluded = %d/%d, want 0/1", summaries[2].matched, summaries[2].excluded)
	}
	if traces[0][0] != 1 || traces[0][1] != -1 || traces[0][2] != 0 {
		t.Errorf("summary mutated input trace: %v", traces[0])
	}
}

func TestWriteSunExposureReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sun-exposure.html")
	err := writeSunExposureReport(path,
		[][]float64{
			{-0.8, -0.4, 0, 0.4, 0.8},
			{0.2, 0.4, math.NaN()},
			{math.Inf(1)},
		},
		[][]float64{{-0.5, 0.0, 0.5, math.Inf(1)}},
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
		"Trace 1",
		"Trace 2",
		"Trace 3",
		"finite points: 7; excluded: 2",
		`"name":"Trace 1","value":[-0.8,-0.4,0,0.4,0.8]`,
		`"name":"Trace 2","value":[0.2,0.25,0.30000000000000004,0.35000000000000003,0.4]`,
		`"name":"Trace 3"}`,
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
