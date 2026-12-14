package telemetry

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

// Gets a monotonic counter on the shared meter.
func Int64Counter(name, description string) (metric.Int64Counter, error) {
	return otel.Meter("").Int64Counter(
		name,
		metric.WithDescription(description),
	)
}

var DurationBuckets = []float64{
	5, 10, 20, 40,
	100, 250, 500,
	1000, 2500, 5000, 10000,
}

// Gets a bucketed histogram between; name should not include unit
// e.g., api_duration not api_duration_ms.
//
// Uses DurationBuckets as the buckets.
func DurationHistoMsec(name string) (metric.Int64Histogram, error) {
	return otel.Meter("").Int64Histogram(
		name,
		metric.WithExplicitBucketBoundaries(DurationBuckets...),
		metric.WithDescription("endpoint request duration, measured in milliseconds"),
		metric.WithUnit("ms"),
	)
}
