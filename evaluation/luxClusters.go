package evaluation

import (
	"log/slog"
	"math"
	"sort"
	"time"
)

const (
	luxClusterMinSamples           = 20
	luxClusterMinFraction          = 0.1
	luxClusterMinSeparation        = 2.0
	luxClusterMinLuxRatio          = 1.5
	luxClusterMinExplainedVariance = 0.35
)

type luxClusterKey struct {
	date     string
	halfHour int
}

type luxCluster struct {
	sampleCount int
	lowCount    int
	highCount   int
	maxLux      float64
	maxLuxCount int
	lowCenter   float64
	highCenter  float64
	explained   float64
	separation  float64
	accepted    bool
	reason      string
}

type luxClustering struct {
	groups map[luxClusterKey]luxCluster
}

func luxClusterKeyFor(timestamp time.Time) luxClusterKey {
	return luxClusterKey{
		date:     timestamp.Format("2006-01-02"),
		halfHour: timestamp.Hour()*2 + timestamp.Minute()/30,
	}
}

func fitLuxClusters(data climatMeterData) luxClustering {
	valuesByInterval := make(map[luxClusterKey][]float64)
	for _, trace := range data {
		for _, point := range trace {
			if point.Time.IsZero() || point.LuminosityTop < 0 || math.IsNaN(point.LuminosityTop) || math.IsInf(point.LuminosityTop, 0) {
				continue
			}
			key := luxClusterKeyFor(point.Time)
			valuesByInterval[key] = append(valuesByInterval[key], math.Log1p(point.LuminosityTop))
		}
	}

	clustering := luxClustering{groups: make(map[luxClusterKey]luxCluster, len(valuesByInterval))}
	for key, values := range valuesByInterval {
		clustering.groups[key] = fitLuxCluster(values)
	}
	return clustering
}

func fitLuxCluster(values []float64) luxCluster {
	cluster := luxCluster{sampleCount: len(values)}
	if len(values) == 0 {
		cluster.reason = "insufficient samples"
		return cluster
	}

	values = append([]float64(nil), values...)
	sort.Float64s(values)
	maxLogLux := values[len(values)-1]
	cluster.maxLux = math.Expm1(maxLogLux)
	for i := len(values) - 1; i >= 0 && values[i] == maxLogLux; i-- {
		cluster.maxLuxCount++
	}
	if len(values) < luxClusterMinSamples {
		cluster.reason = "insufficient samples"
		return cluster
	}

	minClusterSize := int(math.Ceil(float64(len(values)) * luxClusterMinFraction))
	if minClusterSize < 3 {
		minClusterSize = 3
	}

	prefixSums := make([]float64, len(values)+1)
	prefixSquares := make([]float64, len(values)+1)
	for i, value := range values {
		prefixSums[i+1] = prefixSums[i] + value
		prefixSquares[i+1] = prefixSquares[i] + value*value
	}
	totalSum := prefixSums[len(values)]
	totalWithin := nonNegativeSSE(prefixSquares[len(values)] - totalSum*totalSum/float64(len(values)))
	if totalWithin == 0 {
		cluster.reason = "no lux variation"
		return cluster
	}

	bestWithin := math.Inf(1)
	bestSplit := -1
	for split := minClusterSize; split <= len(values)-minClusterSize; split++ {
		lowSum := prefixSums[split]
		highSum := totalSum - lowSum
		lowSSE := nonNegativeSSE(prefixSquares[split] - lowSum*lowSum/float64(split))
		highCount := len(values) - split
		highSSE := nonNegativeSSE(prefixSquares[len(values)] - prefixSquares[split] - highSum*highSum/float64(highCount))
		within := lowSSE + highSSE
		if within < bestWithin {
			bestWithin = within
			bestSplit = split
		}
	}
	if bestSplit < 0 {
		cluster.reason = "no valid two-cluster split"
		return cluster
	}

	cluster.lowCount = bestSplit
	cluster.highCount = len(values) - bestSplit
	cluster.lowCenter = prefixSums[bestSplit] / float64(bestSplit)
	cluster.highCenter = (totalSum - prefixSums[bestSplit]) / float64(len(values)-bestSplit)
	cluster.explained = 1 - bestWithin/totalWithin
	if cluster.explained < 0 {
		cluster.explained = 0
	}
	centerGap := cluster.highCenter - cluster.lowCenter
	withinStdDev := math.Sqrt(bestWithin / float64(len(values)))
	if withinStdDev == 0 {
		cluster.separation = math.Inf(1)
	} else {
		cluster.separation = centerGap / withinStdDev
	}

	switch {
	case cluster.explained < luxClusterMinExplainedVariance:
		cluster.reason = "weak two-cluster fit"
	case centerGap < math.Log(luxClusterMinLuxRatio):
		cluster.reason = "cluster centers too close"
	case cluster.separation < luxClusterMinSeparation:
		cluster.reason = "clusters insufficiently separated"
	default:
		cluster.accepted = true
		cluster.reason = "accepted"
	}
	return cluster
}

func nonNegativeSSE(value float64) float64 {
	if value < 0 {
		return 0
	}
	return value
}

func (clustering luxClustering) logDiagnostics() {
	keys := make([]luxClusterKey, 0, len(clustering.groups))
	for key := range clustering.groups {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].date != keys[j].date {
			return keys[i].date < keys[j].date
		}
		return keys[i].halfHour < keys[j].halfHour
	})
	for _, key := range keys {
		cluster := clustering.groups[key]
		slog.Info("Top-lux cluster fit",
			"date", key.date,
			"start_hour", key.halfHour/2,
			"start_minute", key.halfHour%2*30,
			"samples", cluster.sampleCount,
			"max_lux", cluster.maxLux,
			"max_lux_count", cluster.maxLuxCount,
			"low_count", cluster.lowCount,
			"high_count", cluster.highCount,
			"low_center_lux", math.Expm1(cluster.lowCenter),
			"high_center_lux", math.Expm1(cluster.highCenter),
			"explained_variance", cluster.explained,
			"separation", cluster.separation,
			"accepted", cluster.accepted,
			"reason", cluster.reason,
		)
	}
}
