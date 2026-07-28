package metrics

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var meter = otel.Meter("gophprofile/server")

var TotalAvatarsUpload = newInt64Counter(
	"avatars_uploads_total",
	"Total number of avatar uploads",
)
var UploadDuration = newFloat64Histogram(
	"avatars_upload_duration_seconds",
	"Avatar upload duration",
)

func newFloat64Histogram(name, description string) metric.Float64Histogram {
	histogram, err := meter.Float64Histogram(name,
		metric.WithDescription(description),
		metric.WithExplicitBucketBoundaries(.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10),
	)
	if err != nil {
		otel.Handle(err)
	}
	return histogram
}
func newInt64Counter(name, description string) metric.Int64Counter {
	counter, err := meter.Int64Counter(name, metric.WithDescription(description))
	if err != nil {
		otel.Handle(err)
	}
	return counter
}
