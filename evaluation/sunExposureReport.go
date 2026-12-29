package evaluation

import (
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

type sunExposureErrorSummary struct {
	min      float64
	firstQ   float64
	median   float64
	thirdQ   float64
	max      float64
	matched  int
	excluded int
}

func summarizeSunExposureErrors(traces [][]float64) []sunExposureErrorSummary {
	result := make([]sunExposureErrorSummary, len(traces))
	for i, trace := range traces {
		values := make([]float64, 0, len(trace))
		summary := sunExposureErrorSummary{excluded: len(trace)}
		for _, value := range trace {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				continue
			}
			values = append(values, value)
			summary.excluded--
		}
		summary.matched = len(values)
		if summary.matched > 0 {
			sort.Float64s(values)
			summary.min = values[0]
			summary.firstQ = quantile(values, 0.25)
			summary.median = quantile(values, 0.5)
			summary.thirdQ = quantile(values, 0.75)
			summary.max = values[len(values)-1]
		}
		result[i] = summary
	}
	return result
}

func quantile(sortedValues []float64, probability float64) float64 {
	position := probability * float64(len(sortedValues)-1)
	lower := int(math.Floor(position))
	upper := int(math.Ceil(position))
	weight := position - float64(lower)
	return sortedValues[lower]*(1-weight) + sortedValues[upper]*weight
}

func writeSunExposureReport(path string, originalPositionErrors, snappedPositionErrors [][]float64) error {
	original := sunExposureErrorChart("Original GPS positions", originalPositionErrors)
	snapped := sunExposureErrorChart("Snapped-to-network positions", snappedPositionErrors)
	page := components.NewPage().SetPageTitle("Sensor vs DSM sun exposure error")
	page.AddCharts(original, snapped)

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create sun exposure report: %w", err)
	}
	if err := page.Render(file); err != nil {
		_ = file.Close()
		return fmt.Errorf("render sun exposure report: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close sun exposure report: %w", err)
	}
	return nil
}

func sunExposureErrorChart(title string, errors [][]float64) *charts.BoxPlot {
	summaries := summarizeSunExposureErrors(errors)
	chart := charts.NewBoxPlot()
	categories := make([]string, len(summaries))
	data := make([]opts.BoxPlotData, len(summaries))
	finiteCount := 0
	excludedCount := 0
	for i, summary := range summaries {
		categories[i] = fmt.Sprintf("Trace %d", i+1)
		finiteCount += summary.matched
		excludedCount += summary.excluded
		if summary.matched > 0 {
			data[i] = opts.BoxPlotData{Name: categories[i], Value: []float64{
				summary.min,
				summary.firstQ,
				summary.median,
				summary.thirdQ,
				summary.max,
			}}
		} else {
			data[i] = opts.BoxPlotData{Name: categories[i]}
		}
	}
	chart.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title:    title,
			Subtitle: fmt.Sprintf("Sensor − DSM binary exposure; finite points: %d; excluded: %d;", finiteCount, excludedCount),
		}),
		charts.WithYAxisOpts(opts.YAxis{Name: "Exposure error", Min: -1, Max: 1}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(false)}),
	)
	chart.SetXAxis(categories)
	chart.AddSeries("Sensor − DSM", data)
	return chart
}
