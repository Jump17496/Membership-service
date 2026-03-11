package otel

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type config struct {
	TracerProvider         oteltrace.TracerProvider
	MeterProvider          metric.MeterProvider
	Propagators            propagation.TextMapPropagator
	SpanNameFormatter      func(*gin.Context) string
	collectClientIP        bool
	withoutMetrics         bool
	Port                   *int
	CustomAttributes       func(*gin.Context) []attribute.KeyValue
	CustomMetricAttributes func(*gin.Context) []attribute.KeyValue
}

type MiddlewareOption interface {
	apply(*config)
}

type middlewareOptionFunc func(*config)

func (f middlewareOptionFunc) apply(c *config) {
	f(c)
}

const (
	tracerKey           = "gin-otel-tracer"
	instrumentationName = "otel-gin"

	MetricNameHttpServerDuration         = "http.server.duration"
	MetricNameHttpServerRequestSize      = "http.server.request.size"
	MetricNameHttpServerResponseSize     = "http.server.response.size"
	MetricNameHttpServerActiveRequests   = "http.server.active_requests"
	MetricNameHTTPClientRequestDuration  = "http.client.request.duration"
	MetricNameHTTPClientRequestBodySize  = "http.client.request.body.size"
	MetricNameHTTPClientResponseBodySize = "http.client.response.body.size"
	MetricNameHTTPClientActiveRequests   = "http.client.active_requests"

	// Unit constants for deprecated metric units
	UnitDimensionless = "1"
	UnitBytes         = "By"
	UnitMilliseconds  = "ms"
)

func Middleware(opts ...MiddlewareOption) gin.HandlerFunc {
	cfg := config{
		collectClientIP: true,
	}
	for _, opt := range opts {
		opt.apply(&cfg)
	}

	if cfg.TracerProvider == nil {
		cfg.TracerProvider = otel.GetTracerProvider()
	}
	tracer := cfg.TracerProvider.Tracer(instrumentationName)

	var httpServerDuration metric.Float64Histogram
	var httpServerRequestSize metric.Int64Histogram
	var httpServerResponseSize metric.Int64Histogram
	var httpServerActiveRequests metric.Int64UpDownCounter

	var httpClientDuration metric.Float64Histogram
	var httpClientRequestSize metric.Int64Histogram
	var httpClientResponseSize metric.Int64Histogram
	var httpClientActiveRequests metric.Int64UpDownCounter

	if !cfg.withoutMetrics {
		if cfg.MeterProvider == nil {
			cfg.MeterProvider = otel.GetMeterProvider()
		}
		meter := cfg.MeterProvider.Meter(instrumentationName)

		var err error
		httpServerDuration, err = meter.Float64Histogram(MetricNameHttpServerDuration, metric.WithUnit(UnitMilliseconds))
		if err != nil {
			otel.Handle(err)
		}
		httpServerRequestSize, err = meter.Int64Histogram(MetricNameHttpServerRequestSize, metric.WithUnit(UnitBytes))
		if err != nil {
			otel.Handle(err)
		}
		httpServerResponseSize, err = meter.Int64Histogram(MetricNameHttpServerResponseSize, metric.WithUnit(UnitBytes))
		if err != nil {
			otel.Handle(err)
		}
		httpServerActiveRequests, err = meter.Int64UpDownCounter(MetricNameHttpServerActiveRequests, metric.WithUnit(UnitDimensionless), metric.WithDescription("measures the number of concurrent HTTP requests that are currently in-flight"))
		if err != nil {
			otel.Handle(err)
		}

		httpClientDuration, err = meter.Float64Histogram(MetricNameHTTPClientRequestDuration, metric.WithUnit(UnitMilliseconds), metric.WithDescription("measures the duration outbound HTTP requests"))
		if err != nil {
			otel.Handle(err)
		}
		httpClientRequestSize, err = meter.Int64Histogram(MetricNameHTTPClientRequestBodySize, metric.WithUnit(UnitBytes), metric.WithDescription("measures the size of HTTP request messages"))
		if err != nil {
			otel.Handle(err)
		}
		httpClientResponseSize, err = meter.Int64Histogram(MetricNameHTTPClientResponseBodySize, metric.WithUnit(UnitBytes), metric.WithDescription("measures the size of HTTP response messages"))
		if err != nil {
			otel.Handle(err)
		}
		httpClientActiveRequests, err = meter.Int64UpDownCounter(MetricNameHTTPClientActiveRequests, metric.WithUnit(UnitDimensionless), metric.WithDescription("measures the number of concurrent HTTP requests that are currently in-flight"))
		if err != nil {
			otel.Handle(err)
		}
	}

	if cfg.Propagators == nil {
		cfg.Propagators = otel.GetTextMapPropagator()
	}
	if cfg.SpanNameFormatter == nil {
		cfg.SpanNameFormatter = defaultSpanNameFormatter
	}

	return func(c *gin.Context) {
		c.Set(tracerKey, tracer)
		start := time.Now()

		requestMetricsAttrs := httpServerMetricAttributesFromRequest(c, cfg)
		if !cfg.withoutMetrics {
			httpServerActiveRequests.Add(c.Request.Context(), 1, metric.WithAttributes(requestMetricsAttrs...))
			httpClientActiveRequests.Add(c.Request.Context(), 1, metric.WithAttributes(requestMetricsAttrs...))
		}

		ctx := cfg.Propagators.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))

		opts := []oteltrace.SpanStartOption{
			oteltrace.WithAttributes(httpServerTraceAttributesFromRequest(c, cfg)...),
			oteltrace.WithSpanKind(oteltrace.SpanKindServer),
		}

		spanName := c.FullPath()
		if spanName == "" {
			spanName = c.Request.URL.Path
		}

		ctx, span := tracer.Start(ctx, spanName, opts...)
		defer span.End()

		c.Request = c.Request.WithContext(ctx)

		c.Next()

		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				span.RecordError(err)
			}
		}

		responseAttrs := []attribute.KeyValue{
			semconv.HTTPResponseStatusCode(c.Writer.Status()),
			semconv.HTTPRoute(c.FullPath()),
		}

		var responseSize int64
		requestSize := c.Request.ContentLength
		if c.Writer.Header().Get("Content-Type") != "text/event-stream" {
			responseSize = int64(c.Writer.Size())
		}

		responseMetricAttrs := append(requestMetricsAttrs, responseAttrs...)

		if !cfg.withoutMetrics {
			httpServerActiveRequests.Add(c.Request.Context(), -1, metric.WithAttributes(requestMetricsAttrs...))
			httpServerDuration.Record(c.Request.Context(), float64(time.Since(start).Milliseconds()), metric.WithAttributes(responseMetricAttrs...))
			httpServerRequestSize.Record(c.Request.Context(), requestSize, metric.WithAttributes(responseMetricAttrs...))
			httpServerResponseSize.Record(c.Request.Context(), responseSize, metric.WithAttributes(responseMetricAttrs...))

			httpClientActiveRequests.Add(c.Request.Context(), -1, metric.WithAttributes(requestMetricsAttrs...))
			httpClientDuration.Record(c.Request.Context(), float64(time.Since(start).Milliseconds()), metric.WithAttributes(responseMetricAttrs...))
			httpClientRequestSize.Record(c.Request.Context(), requestSize, metric.WithAttributes(responseMetricAttrs...))
			httpClientResponseSize.Record(c.Request.Context(), responseSize, metric.WithAttributes(responseMetricAttrs...))
		}

		span.SetAttributes(append(responseAttrs, semconv.HTTPResponseBodySize(int(responseSize)))...)
		span.SetName(cfg.SpanNameFormatter(c))

		if c.Writer.Status() >= 500 {
			span.SetStatus(codes.Error, "")
		} else {
			span.SetStatus(codes.Unset, "")
		}

		// Propagate tracing context as headers in outbound response
		tracingHeaders := make(propagation.HeaderCarrier)
		cfg.Propagators.Inject(ctx, tracingHeaders)
		for _, headerKey := range tracingHeaders.Keys() {
			c.Writer.Header().Set(headerKey, tracingHeaders.Get(headerKey))
		}
	}
}

func defaultSpanNameFormatter(ctx *gin.Context) string {
	path := ctx.FullPath()
	if path == "" {
		path = ctx.Request.URL.Path
	}
	return path
}

func httpServerTraceAttributesFromRequest(c *gin.Context, cfg config) []attribute.KeyValue {
	protocolAttributes := httpNetworkProtocolAttributes(c)
	attrs := []attribute.KeyValue{
		semconv.HTTPRequestMethodKey.String(c.Request.Method),
		semconv.URLScheme(c.Request.URL.Scheme),
		semconv.HTTPRequestBodySize(int(c.Request.ContentLength)),
		semconv.URLPath(c.Request.URL.Path),
		semconv.URLQuery(c.Request.URL.RawQuery),
		semconv.URLFull(c.Request.URL.String()),
		semconv.UserAgentOriginal(c.Request.UserAgent()),
		semconv.ServerAddress(c.Request.Host),
		semconv.NetTransportTCP,
	}
	attrs = append(attrs, protocolAttributes...)

	if cfg.Port != nil {
		attrs = append(attrs, semconv.NetHostPortKey.Int(*cfg.Port))
	}
	if username, _, ok := c.Request.BasicAuth(); ok {
		attrs = append(attrs, semconv.EnduserIDKey.String(username))
	}
	if cfg.collectClientIP {
		attrs = append(attrs, semconv.ClientAddress(c.ClientIP()))
	}
	if cfg.CustomAttributes != nil {
		attrs = append(attrs, cfg.CustomAttributes(c)...)
	}
	return attrs
}

func httpServerMetricAttributesFromRequest(c *gin.Context, cfg config) []attribute.KeyValue {
	protocolAttributes := httpNetworkProtocolAttributes(c)
	attrs := []attribute.KeyValue{
		semconv.URLScheme(c.Request.URL.Scheme),
		semconv.ServerAddress(c.Request.Host),
		semconv.HTTPRequestMethodKey.String(c.Request.Method),
	}
	attrs = append(attrs, protocolAttributes...)

	if cfg.Port != nil {
		attrs = append(attrs, semconv.ServerPort(*cfg.Port))
	}
	if cfg.CustomMetricAttributes != nil {
		attrs = append(attrs, cfg.CustomMetricAttributes(c)...)
	}
	return attrs
}

func httpNetworkProtocolAttributes(c *gin.Context) []attribute.KeyValue {
	httpProtocolAttributes := []attribute.KeyValue{semconv.NetworkProtocolName("http")}
	if c.Request.ProtoMajor == 1 && c.Request.ProtoMinor == 1 {
		return append(httpProtocolAttributes, semconv.NetworkProtocolVersion("1.1"))
	}
	if c.Request.ProtoMajor == 1 && c.Request.ProtoMinor == 0 {
		return append(httpProtocolAttributes, semconv.NetworkProtocolVersion("1.0"))
	}
	if c.Request.ProtoMajor == 2 {
		return append(httpProtocolAttributes, semconv.NetworkProtocolVersion("2.0"))
	}
	return httpProtocolAttributes
}
