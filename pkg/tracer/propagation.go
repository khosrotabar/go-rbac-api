package tracer

import (
	"go.opentelemetry.io/contrib/propagators/b3"
	"go.opentelemetry.io/otel/propagation"
)

func newPropagator(enableB3 bool) propagation.TextMapPropagator {
	propagators := []propagation.TextMapPropagator{
		propagation.TraceContext{},
		propagation.Baggage{},
	}

	if enableB3 {
		propagators = append(propagators, b3.New())
	}

	return propagation.NewCompositeTextMapPropagator(propagators...)
}
