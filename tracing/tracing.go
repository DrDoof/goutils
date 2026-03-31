// Package tracing provides OpenTelemetry initialization helpers.
package tracing

import "context"

// Init sets up OpenTelemetry tracing with the given service name and endpoint.
// Returns a shutdown function.
func Init(serviceName, otlpEndpoint string) func(context.Context) {
	// Simplified stub — in production this would set up OTLP exporter
	return func(ctx context.Context) {}
}
