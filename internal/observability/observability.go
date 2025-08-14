package observability

import (
	"context"
	"fmt"
	"net/http"

	"github.com/abhaysharma3021/go-template/internal/config"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
)

type Observability struct {
	cfg      *config.Config
	tp       *sdktrace.TracerProvider
	metricsS *http.Server
}

func NewObservability(cfg *config.Config) *Observability {
	return &Observability{cfg: cfg}
}

// StartMetricsServer starts Prometheus metrics endpoint in a separate goroutine
func (o *Observability) StartMetricsServer() {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	addr := ":" + o.cfg.Metrics.Port
	o.metricsS = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		fmt.Printf("Metrics available at http://localhost%s/metrics\n", addr)
		if err := o.metricsS.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Metrics server error: %v\n", err)
		}
	}()
}

// InitTracing initializes and sets OpenTelemetry tracer provider
func (o *Observability) InitTracing(ctx context.Context) error {
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpointURL(o.cfg.Tracing.Endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(o.cfg.App.Name),
		),
	)
	if err != nil {
		return err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.TraceIDRatioBased(o.cfg.Tracing.Sample)),
	)

	otel.SetTracerProvider(tp)
	o.tp = tp
	return nil
}

// Shutdown gracefully stops observability components
func (o *Observability) Shutdown(ctx context.Context) error {
	var err error
	if o.tp != nil {
		err = o.tp.Shutdown(ctx)
	}
	if o.metricsS != nil {
		shutdownErr := o.metricsS.Shutdown(ctx)
		if shutdownErr != nil {
			fmt.Printf("Metrics server shutdown error: %v\n", shutdownErr)
		}
		if err == nil {
			err = shutdownErr
		}
	}
	return err
}
