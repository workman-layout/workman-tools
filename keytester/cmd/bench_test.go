package main

import (
	"io"
	"os"
	"testing"
)

// BenchmarkAnalyzeAll times every built-in layout on the combined corpus
// (see scripts/fetch-corpora.sh). Profile with -cpuprofile / -memprofile.
func BenchmarkAnalyzeAll(b *testing.B) {
	const corpus = "../corpora/combined.txt"
	if _, err := os.Stat(corpus); err != nil {
		b.Skip("corpus not fetched:", err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		runAnalyze([]string{"-layout", "all", "-text", corpus}, io.Discard, io.Discard)
	}
}
