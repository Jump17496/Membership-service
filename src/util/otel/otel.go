package otel

import (
	"context"
	"errors"
	"fmt"

	pkgerrors "github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

type Provider struct {
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
}

func (p *Provider) Shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}

	var err error
	if p.meterProvider != nil {
		err = errors.Join(err, p.meterProvider.Shutdown(ctx))
	}
	if p.tracerProvider != nil {
		err = errors.Join(err, p.tracerProvider.Shutdown(ctx))
	}
	return err
}

// Init ตั้งค่า OTLP exporter ไปยัง Collector (trace + metric)
func Init(ctx context.Context, opts ...InitOption) (*Provider, error) {
	o := &initOptions{}
	for _, opt := range opts {
		opt(o)
	}

	config, err := InitConfig()
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to load OpenTelemetry config")
	}

	// Default to no-op providers
	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.NeverSample()))
	mp := sdkmetric.NewMeterProvider()

	// If master switch is off or both sub-switches are off, return no-op providers
	if !config.Enable || (!config.TracingEnabled && !config.MetricsEnabled) {
		otel.SetTracerProvider(tp)
		otel.SetMeterProvider(mp)
		fmt.Printf("OpenTelemetry: disabled\n")
		return &Provider{
			tracerProvider: tp,
			meterProvider:  mp,
		}, nil
	}

	res, err := resource.New(ctx,
		resource.WithFromEnv(),      // Discover and provide attributes from OTEL_RESOURCE_ATTRIBUTES and OTEL_SERVICE_NAME environment variables.
		resource.WithTelemetrySDK(), // Discover and provide information about the OpenTelemetry SDK used.
		resource.WithProcess(),      // Discover and provide process information.
		resource.WithOS(),           // Discover and provide OS information.
		resource.WithContainer(),    // Discover and provide container information.
		resource.WithHost(),         // Discover and provide host information.
		resource.WithAttributes(
			semconv.ServiceNameKey.String(config.ServiceName),
			semconv.ServiceVersionKey.String(o.serviceVersion), // optional
		),
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to create resource")
	}

	if config.TracingEnabled {
		traceOpts := []otlptracegrpc.Option{
			otlptracegrpc.WithEndpoint(config.Endpoint),
			otlptracegrpc.WithInsecure(),
		}

		traceExporter, err := otlptracegrpc.New(ctx, traceOpts...)
		if err != nil {
			return nil, pkgerrors.Wrap(err, "failed to create OTLP trace gRPC exporter")
		}

		tp = sdktrace.NewTracerProvider(
			sdktrace.WithSpanProcessor(sdktrace.NewBatchSpanProcessor(traceExporter)),
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
		)
		fmt.Printf("OpenTelemetry: tracing initialized for service %q at %q\n", config.ServiceName, config.Endpoint)
	}

	if config.MetricsEnabled {
		metricOpts := []otlpmetricgrpc.Option{
			otlpmetricgrpc.WithEndpoint(config.Endpoint),
			otlpmetricgrpc.WithInsecure(),
		}

		metricExporter, err := otlpmetricgrpc.New(ctx, metricOpts...)
		if err != nil {
			return nil, pkgerrors.Wrap(err, "failed to create OTLP metric gRPC exporter")
		}

		reader := sdkmetric.NewPeriodicReader(metricExporter)
		mp = sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(reader),
			sdkmetric.WithResource(res),
		)
		fmt.Printf("OpenTelemetry: metrics initialized for service %q at %q\n", config.ServiceName, config.Endpoint)
	}

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	// SetTextMapPropagator enables distributed tracing by allowing the trace context (Trace ID, etc.)
	// to be injected into and extracted from HTTP headers.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	fmt.Printf("OpenTelemetry: initialized successfully\n")
	return &Provider{
		tracerProvider: tp,
		meterProvider:  mp,
	}, nil
}
