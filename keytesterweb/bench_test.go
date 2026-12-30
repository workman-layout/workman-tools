package keytesterweb

import (
	"os"
	"testing"
)

// BenchmarkMetrics times Metrics on the combined corpus (see
// keytester/scripts/fetch-corpora.sh). Profile with -cpuprofile / -memprofile.
func BenchmarkMetrics(b *testing.B) {
	data, err := os.ReadFile("../keytester/corpora/combined.txt")
	if err != nil {
		b.Skip("corpus not fetched:", err)
	}
	req := MetricsRequest{Text: string(data), Layout: "workman"}
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Metrics(req); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkMetricsSmall times a typical pasted paragraph, where setup cost dominates.
func BenchmarkMetricsSmall(b *testing.B) {
	req := MetricsRequest{Text: "The quick brown fox jumps over the lazy dog. Pack my box with five dozen liquor jugs.\n", Layout: "workman"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Metrics(req); err != nil {
			b.Fatal(err)
		}
	}
}
