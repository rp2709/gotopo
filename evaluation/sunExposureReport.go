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

func summarizeSunExposureErrors(traces [][]float64) sunExposureErrorSummary {
	values := make([]float64, 0)
	total := 0
	for _, trace := range traces {
		for _, value := range trace {
			total++
			if !math.IsNaN(value) && !math.IsInf(value, 0) {
				values = append(values, value)
			}
		}
	}

	summary := sunExposureErrorSummary{matched: len(values), excluded: total - len(values)}
	if len(values) == 0 {
		return summary
	}

	sort.Float64s(values)
	summary.min = values[0]
	summary.firstQ = quantile(values, 0.25)
	summary.median = quantile(values, 0.5)
	summary.thirdQ = quantile(values, 0.75)
	summary.max = values[len(values)-1]
	return summary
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
	summary := summarizeSunExposureErrors(errors)
	chart := charts.NewBoxPlot()
	chart.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title:    title,
			Subtitle: fmt.Sprintf("Sensor − DSM binary exposure; finite pairs: %d; excluded: %d; DSM no-data is not flagged", summary.matched, summary.excluded),
		}),
		charts.WithYAxisOpts(opts.YAxis{Name: "Exposure error", Min: -1, Max: 1}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(false)}),
	)
	chart.SetXAxis([]string{"Sensor − DSM"})
	if summary.matched == 0 {
		return chart
	}
	chart.AddSeries("Error", []opts.BoxPlotData{{Value: []float64{
		summary.min,
		summary.firstQ,
		summary.median,
		summary.thirdQ,
		summary.max,
	}}})
	return chart
}
