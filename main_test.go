package main

import (
	"testing"
)

func TestSummarize(t *testing.T) {
	result := summarize([]float64{1, 2, 3, 4, 5})
	if result["count"] != 5 || result["mean"] != 3 || result["median"] != 3 {
		t.Fatalf("unexpected summary: %v", result)
	}
	if result["min"] != 1 || result["max"] != 5 {
		t.Fatalf("unexpected range: %v", result)
	}
	if result["stddev"] < 1.5 || result["stddev"] > 1.7 {
		t.Fatalf("unexpected stddev: %v", result["stddev"])
	}
}

func TestSummarizeEmpty(t *testing.T) {
	if len(summarize(nil)) != 0 {
		t.Fatal("empty input should produce an empty summary")
	}
}
