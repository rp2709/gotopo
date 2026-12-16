package evaluation

import (
	"math"
	"os"
	"testing"
	"time"
)

func TestLuxClusteringPoolsTracesAndEstimatesRelativeExposure(t *testing.T) {
	start := time.Date(2026, 8, 19, 10, 0, 0, 0, time.UTC)
	data := climatMeterData{
		makeLuxTrace(start, 100, 10),
		makeLuxTrace(start, 1000, 10),
	}
	clustering := fitLuxClusters(data)

	key := luxClusterKeyFor(start)
	cluster, ok := clustering.groups[key]
	if !ok {
		t.Fatal("no cluster group found for the sample interval")
	}
	if !cluster.accepted {
		t.Fatalf("cluster was rejected: %s", cluster.reason)
	}
	if cluster.lowCount != 10 || cluster.highCount != 10 {
		t.Errorf("cluster counts = (%d, %d), want (10, 10)", cluster.lowCount, cluster.highCount)
	}

	low := climatMeterDataPoint{Time: start, LuminosityTop: 100}
	high := climatMeterDataPoint{Time: start, LuminosityTop: 1000}
	lowScore := low.estimateSunExposureFromSensors(clustering)
	highScore := high.estimateSunExposureFromSensors(clustering)
	if lowScore > 0.01 {
		t.Errorf("low-cluster estimate = %v, want approximately 0", lowScore)
	}
	if highScore < 0.99 {
		t.Errorf("high-cluster estimate = %v, want approximately 1", highScore)
	}
}

func TestLuxClusteringUsesSeparateDateAndHalfHourGroups(t *testing.T) {
	firstInterval := time.Date(2026, 8, 19, 10, 0, 0, 0, time.UTC)
	secondInterval := firstInterval.Add(30 * time.Minute)
	nextDay := firstInterval.Add(24 * time.Hour)
	data := climatMeterData{
		makeLuxBimodalTrace(firstInterval, 100, 1000, 10),
		makeLuxBimodalTrace(secondInterval, 10, 100, 10),
		makeLuxBimodalTrace(nextDay, 500, 5000, 10),
	}
	clustering := fitLuxClusters(data)
	if got := len(clustering.groups); got != 3 {
		t.Fatalf("group count = %d, want 3", got)
	}
	for _, point := range []climatMeterDataPoint{
		{Time: firstInterval, LuminosityTop: 100},
		{Time: secondInterval, LuminosityTop: 10},
		{Time: nextDay, LuminosityTop: 500},
	} {
		if got := point.estimateSunExposureFromSensors(clustering); got > 0.01 {
			t.Errorf("low-cluster estimate at %v = %v, want approximately 0", point.Time, got)
		}
	}
}

func TestLuxClusteringUsesHalfHourBoundaries(t *testing.T) {
	day := time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC)
	starts := []time.Time{
		day.Add(9*time.Hour + 59*time.Minute + 59*time.Second),
		day.Add(10 * time.Hour),
		day.Add(10*time.Hour + 29*time.Minute + 59*time.Second),
		day.Add(10*time.Hour + 30*time.Minute),
	}
	trace := make(climatMeterTrace, 0, len(starts))
	for i, start := range starts {
		trace = append(trace, climatMeterDataPoint{Time: start, LuminosityTop: float64(i)})
	}
	clustering := fitLuxClusters(climatMeterData{trace})
	if got := len(clustering.groups); got != 3 {
		t.Fatalf("group count around half-hour boundaries = %d, want 3", got)
	}
	if luxClusterKeyFor(starts[1]) != luxClusterKeyFor(starts[2]) {
		t.Error("10:00 and 10:29:59 should share a half-hour group")
	}
	if luxClusterKeyFor(starts[0]) == luxClusterKeyFor(starts[1]) || luxClusterKeyFor(starts[2]) == luxClusterKeyFor(starts[3]) {
		t.Error("readings on opposite sides of a half-hour boundary shared a group")
	}
}

func TestLuxClusteringRejectsInvalidSparseUnimodalAndOutlierData(t *testing.T) {
	start := time.Date(2026, 8, 19, 10, 0, 0, 0, time.UTC)
	t.Run("invalid", func(t *testing.T) {
		data := climatMeterData{{
			{Time: start, LuminosityTop: -1},
			{Time: start.Add(time.Second), LuminosityTop: math.NaN()},
			{Time: start.Add(2 * time.Second), LuminosityTop: math.Inf(1)},
		}}
		clustering := fitLuxClusters(data)
		if len(clustering.groups) != 0 {
			t.Fatalf("invalid readings produced %d groups, want none", len(clustering.groups))
		}
		if got := (climatMeterDataPoint{Time: start, LuminosityTop: 100}).estimateSunExposureFromSensors(clustering); !math.IsNaN(got) {
			t.Errorf("estimate without a model = %v, want NaN", got)
		}
	})

	t.Run("sparse", func(t *testing.T) {
		clustering := fitLuxClusters(climatMeterData{makeLuxBimodalTrace(start, 100, 1000, 9)})
		if clustering.groups[luxClusterKeyFor(start)].accepted {
			t.Error("sparse group was accepted")
		}
	})

	t.Run("unimodal", func(t *testing.T) {
		trace := make(climatMeterTrace, 40)
		for i := range trace {
			trace[i] = climatMeterDataPoint{
				Time:          start.Add(time.Duration(i) * time.Second),
				LuminosityTop: 100 + float64(i),
			}
		}
		clustering := fitLuxClusters(climatMeterData{trace})
		if clustering.groups[luxClusterKeyFor(start)].accepted {
			t.Error("gradual unimodal distribution was accepted as two clusters")
		}
	})

	t.Run("single outlier", func(t *testing.T) {
		trace := make(climatMeterTrace, 40)
		for i := range trace {
			lux := 100.0
			if i == len(trace)-1 {
				lux = 100000
			}
			trace[i] = climatMeterDataPoint{
				Time:          start.Add(time.Duration(i) * time.Second),
				LuminosityTop: lux,
			}
		}
		clustering := fitLuxClusters(climatMeterData{trace})
		if clustering.groups[luxClusterKeyFor(start)].accepted {
			t.Error("a single outlier was accepted as a cluster")
		}
	})
}

func TestReplaceAltitudeWithSunExposureMarksUnknown(t *testing.T) {
	point := climatMeterDataPoint{
		Time:          time.Date(2026, 8, 19, 10, 0, 0, 0, time.UTC),
		LuminosityTop: 100,
		Altitude:      500,
	}
	if err := replaceAltitudeWithSunExposure(&point, fitLuxClusters(nil)); err != nil {
		t.Fatalf("replaceAltitudeWithSunExposure() error = %v", err)
	}
	if point.Altitude != -1 {
		t.Errorf("altitude for unknown exposure = %v, want -1", point.Altitude)
	}
}

func TestLuxClusteringDatasetDiagnostics(t *testing.T) {
	path := os.Getenv("CLIMAT_METER_DATA")
	if path == "" {
		t.Skip("set CLIMAT_METER_DATA to inspect a sensor dataset")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open dataset: %v", err)
	}
	defer file.Close()

	data, err := parseClimatMeterData(file)
	if err != nil {
		t.Fatalf("parse dataset: %v", err)
	}
	clustering := fitLuxClusters(data)
	if len(clustering.groups) == 0 {
		t.Fatal("dataset produced no valid top-lux groups")
	}

	accepted := 0
	for _, cluster := range clustering.groups {
		if cluster.accepted {
			accepted++
		}
	}
	t.Logf("traces=%d intervals=%d accepted=%d", len(data), len(clustering.groups), accepted)
	for key, cluster := range clustering.groups {
		t.Logf("date=%s interval=%02d:%02d samples=%d max_lux=%.1f(max_count=%d) counts=(%d,%d) centers_lux=(%.1f,%.1f) accepted=%t reason=%s",
			key.date, key.halfHour/2, key.halfHour%2*30, cluster.sampleCount, cluster.maxLux, cluster.maxLuxCount, cluster.lowCount, cluster.highCount,
			math.Expm1(cluster.lowCenter), math.Expm1(cluster.highCenter), cluster.accepted, cluster.reason)
	}
}

func makeLuxTrace(start time.Time, lux float64, count int) climatMeterTrace {
	trace := make(climatMeterTrace, count)
	for i := range trace {
		trace[i] = climatMeterDataPoint{
			Time:          start.Add(time.Duration(i) * time.Second),
			LuminosityTop: lux,
		}
	}
	return trace
}

func makeLuxBimodalTrace(start time.Time, low, high float64, countPerCluster int) climatMeterTrace {
	trace := makeLuxTrace(start, low, countPerCluster)
	trace = append(trace, makeLuxTrace(start.Add(time.Duration(countPerCluster)*time.Second), high, countPerCluster)...)
	return trace
}
