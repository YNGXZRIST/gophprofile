package metrics

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var meter = otel.Meter("gophprofile/worker")

var TasksProcessed = newInt64Counter(
	"rabbitmq_tasks_processed_total",
	"Total number of processed RabbitMQ tasks",
)

func newInt64Counter(name, description string) metric.Int64Counter {
	counter, err := meter.Int64Counter(name, metric.WithDescription(description))
	if err != nil {
		otel.Handle(err)
	}
	return counter
}
