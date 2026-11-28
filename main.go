package main

import (
	"flag"
	"math"
)

func summarize(values []float64) map[string]float64 {
	if len(values) == 0 {
		return map[string]float64{}
	}
	sorted := sortedCopy(values)
	sd := math.Sqrt(variance(values))
	return map[string]float64{
		"count":    float64(len(values)),
		"mean":     round4(mean(values)),
		"median":   round4(quantile(sorted, 0.5)),
		"variance": round4(variance(values)),
		"stddev":   round4(sd),
		"min":      sorted[0],
		"max":      sorted[len(sorted)-1],
	}
}

func round4(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func main() {
	flagFile := flag.String("f", "", "input file")
	flag.Parse()
	outputJSON(summarize(inputNumbers(*flagFile)))
}
