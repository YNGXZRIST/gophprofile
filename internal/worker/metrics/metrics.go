// Package metrics defines the OpenTelemetry instruments reported by the
// worker. Instruments are created at package initialization and are safe to
// use before a meter provider is configured — measurements are simply dropped.
package metrics

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var meter = otel.Meter("gophprofile/worker")

// TasksProcessed counts the RabbitMQ tasks the worker has handled. Increment
// it with the "queue" and "status" attributes to distinguish successful
// deliveries from failed ones.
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
