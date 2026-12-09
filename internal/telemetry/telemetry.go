// Package telemetry configures optional OpenTelemetry export for the server.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	otelruntime "go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"

	"github.com/dotwaffle/podsim/internal/session"
)

const instrumentationName = "github.com/dotwaffle/podsim/internal/telemetry"

// Provider owns optional OpenTelemetry providers and HTTP instrumentation.
type Provider struct {
	traces       *sdktrace.TracerProvider
	metrics      *sdkmetric.MeterProvider
	registration metric.Registration
}

// New configures OTLP export from standard OpenTelemetry environment variables.
// Export remains disabled until an OTLP endpoint is present.
func New(ctx context.Context, version string, snapshot func() session.Metrics) (*Provider, error) {
	tracesEnabled, metricsEnabled := enabledSignals(os.Getenv)
	provider := &Provider{}
	if !tracesEnabled && !metricsEnabled {
		return provider, nil
	}
	res, err := resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithAttributes(
			semconv.ServiceName("podsim"),
			semconv.ServiceVersion(version),
		),
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, fmt.Errorf("create telemetry resource: %w", err)
	}
	if tracesEnabled {
		exporter, err := otlptracehttp.New(ctx)
		if err != nil {
			return nil, fmt.Errorf("create OTLP trace exporter: %w", err)
		}
		provider.traces = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exporter),
			sdktrace.WithResource(res),
		)
	}
	if metricsEnabled {
		exporter, err := otlpmetrichttp.New(ctx)
		if err != nil {
			_ = provider.Shutdown(ctx)
			return nil, fmt.Errorf("create OTLP metric exporter: %w", err)
		}
		provider.metrics = sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter)),
			sdkmetric.WithResource(res),
		)
		if runtimeErr := otelruntime.Start(otelruntime.WithMeterProvider(provider.metrics)); runtimeErr != nil {
			_ = provider.Shutdown(ctx)
			return nil, fmt.Errorf("start Go runtime metrics: %w", runtimeErr)
		}
		provider.registration, err = registerSessionMetrics(provider.metrics.Meter(instrumentationName), snapshot)
		if err != nil {
			_ = provider.Shutdown(ctx)
			return nil, err
		}
	}
	if provider.traces != nil {
		otel.SetTracerProvider(provider.traces)
	}
	if provider.metrics != nil {
		otel.SetMeterProvider(provider.metrics)
	}
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	return provider, nil
}

// Enabled reports whether any telemetry provider is active.
func (p *Provider) Enabled() bool {
	return p.traces != nil || p.metrics != nil
}

// HTTPHandler instruments low-rate application requests with bounded route names.
func (p *Provider) HTTPHandler(next http.Handler) http.Handler {
	if !p.Enabled() {
		return next
	}
	labeled := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if labeler, ok := otelhttp.LabelerFromContext(r.Context()); ok {
			labeler.Add(semconv.HTTPRoute(boundedRoute(r)))
		}
		next.ServeHTTP(w, r)
	})
	return otelhttp.NewHandler(labeled, "podsim.http",
		otelhttp.WithFilter(instrumentRequest),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + boundedRoute(r)
		}),
	)
}

func boundedRoute(r *http.Request) string {
	switch r.URL.Path {
	case "/api/topology", "/api/state/stream", "/api/state", "/api/places", "/api/project", "/api/command", "/healthz":
		return r.URL.Path
	default:
		if strings.HasPrefix(r.URL.Path, "/api/presets/") {
			return "/api/presets/{name}"
		}
		return "/*"
	}
}

func instrumentRequest(r *http.Request) bool {
	return r.URL.Path != "/api/state" && r.URL.Path != "/healthz"
}

// Shutdown flushes telemetry and releases exporter resources.
func (p *Provider) Shutdown(ctx context.Context) error {
	var errs []error
	if p.registration != nil {
		errs = append(errs, p.registration.Unregister())
	}
	if p.metrics != nil {
		errs = append(errs, p.metrics.Shutdown(ctx))
	}
	if p.traces != nil {
		errs = append(errs, p.traces.Shutdown(ctx))
	}
	return errors.Join(errs...)
}

func enabledSignals(getenv func(string) string) (bool, bool) {
	if strings.EqualFold(getenv("OTEL_SDK_DISABLED"), "true") {
		return false, false
	}
	common := getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != ""
	traces := common || getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != ""
	metrics := common || getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT") != ""
	if strings.EqualFold(getenv("OTEL_TRACES_EXPORTER"), "none") {
		traces = false
	}
	if strings.EqualFold(getenv("OTEL_METRICS_EXPORTER"), "none") {
		metrics = false
	}
	return traces, metrics
}

// Attributes of the podsim.state.saves series.
var (
	savedResult  = metric.WithAttributeSet(attribute.NewSet(attribute.String("result", "ok")))
	failedResult = metric.WithAttributeSet(attribute.NewSet(attribute.String("result", "error")))
)

type sessionInstruments struct {
	stream                                                     map[string]metric.Int64ObservableGauge
	tick, submitted, completed, pending, interrupted           metric.Int64ObservableGauge
	vehicles, activeVehicles, passengerVehicles, stoppedPods   metric.Int64ObservableGauge
	checkpoints                                                metric.Int64ObservableGauge
	httpSheds, commandUnsavedReplies                           metric.Int64ObservableCounter
	incidents                                                  map[string]metric.Int64ObservableGauge
	passengerDistance, emptyDistance, averageWait, maximumWait metric.Float64ObservableGauge
	state                                                      stateInstruments
}

// stateInstruments report the session state saves.
type stateInstruments struct {
	saves         metric.Int64ObservableCounter
	size, enabled metric.Int64ObservableGauge
	unsaved       metric.Float64ObservableGauge
}

func registerSessionMetrics(meter metric.Meter, snapshot func() session.Metrics) (metric.Registration, error) {
	instruments, err := newSessionInstruments(meter)
	if err != nil {
		return nil, err
	}
	return meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		state := snapshot()
		for name, value := range streamMetricValues(state.Stream) {
			observer.ObserveInt64(instruments.stream[name], value)
		}
		observer.ObserveInt64(instruments.tick, state.Tick)
		observer.ObserveInt64(instruments.submitted, int64(state.Submitted))
		observer.ObserveInt64(instruments.completed, int64(state.Completed))
		observer.ObserveInt64(instruments.pending, int64(state.Pending))
		observer.ObserveInt64(instruments.interrupted, int64(state.Interrupted))
		observer.ObserveInt64(instruments.vehicles, int64(state.Vehicles))
		observer.ObserveInt64(instruments.activeVehicles, int64(state.ActiveVehicles))
		observer.ObserveInt64(instruments.passengerVehicles, int64(state.PassengerVehicles))
		observer.ObserveInt64(instruments.stoppedPods, int64(state.StoppedVehicles))
		observer.ObserveFloat64(instruments.passengerDistance, state.PassengerDistanceMeters)
		observer.ObserveFloat64(instruments.emptyDistance, state.EmptyDistanceMeters)
		observer.ObserveFloat64(instruments.averageWait, state.AverageWaitSeconds)
		observer.ObserveFloat64(instruments.maximumWait, state.MaximumWaitSeconds)
		observer.ObserveInt64(instruments.checkpoints, int64(state.Checkpoints))
		observer.ObserveInt64(instruments.httpSheds, counterValue(state.HTTPSheds))
		for _, series := range incidentSeries(state.Incidents) {
			observer.ObserveInt64(instruments.incidents[series.name], series.value)
		}
		// The state series exist only when the session has a state store.
		if state.StateConfigured {
			instruments.state.observe(observer, state)
			observer.ObserveInt64(instruments.commandUnsavedReplies, counterValue(state.CommandUnsavedReplies))
		}
		return nil
	}, instruments.observables()...)
}

// observe observes the state saves. The size exists after the first good
// save.
func (i stateInstruments) observe(observer metric.Observer, state session.Metrics) {
	observer.ObserveInt64(i.saves, counterValue(state.StateSaves), savedResult)
	observer.ObserveInt64(i.saves, counterValue(state.StateSaveErrors), failedResult)
	if state.StateSaves > 0 {
		observer.ObserveInt64(i.size, state.StateBytes)
	}
	observer.ObserveFloat64(i.unsaved, state.StateUnsavedSeconds)
	var enabled int64
	if state.StateEnabled {
		enabled = 1
	}
	observer.ObserveInt64(i.enabled, enabled)
}

// counterValue returns count as an int64. It stops at math.MaxInt64.
func counterValue(count uint64) int64 {
	if count > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(count)
}

func newSessionInstruments(meter metric.Meter) (sessionInstruments, error) {
	var instruments sessionInstruments
	var err error
	instruments.stream = map[string]metric.Int64ObservableGauge{}
	for name := range streamMetricValues(session.StreamMetrics{}) {
		instrument, e := meter.Int64ObservableGauge("podsim.stream." + name)
		if e != nil {
			return instruments, fmt.Errorf("create stream metric: %w", e)
		}
		instruments.stream[name] = instrument
	}
	if instruments.tick, err = meter.Int64ObservableGauge("podsim.simulation.tick", metric.WithUnit("{tick}")); err != nil {
		return instruments, fmt.Errorf("create simulation tick metric: %w", err)
	}
	if instruments.submitted, err = meter.Int64ObservableGauge("podsim.journey.submitted", metric.WithUnit("{journey}")); err != nil {
		return instruments, fmt.Errorf("create submitted journey metric: %w", err)
	}
	if instruments.completed, err = meter.Int64ObservableGauge("podsim.journey.completed", metric.WithUnit("{journey}")); err != nil {
		return instruments, fmt.Errorf("create completed journey metric: %w", err)
	}
	if instruments.pending, err = meter.Int64ObservableGauge("podsim.journey.pending", metric.WithUnit("{journey}")); err != nil {
		return instruments, fmt.Errorf("create pending journey metric: %w", err)
	}
	if instruments.interrupted, err = meter.Int64ObservableGauge("podsim.orders.interrupted", metric.WithUnit("{order}")); err != nil {
		return instruments, fmt.Errorf("create interrupted order metric: %w", err)
	}
	if instruments.vehicles, err = meter.Int64ObservableGauge("podsim.pod.total", metric.WithUnit("{pod}")); err != nil {
		return instruments, fmt.Errorf("create total pod metric: %w", err)
	}
	if instruments.activeVehicles, err = meter.Int64ObservableGauge("podsim.pod.active", metric.WithUnit("{pod}")); err != nil {
		return instruments, fmt.Errorf("create active pod metric: %w", err)
	}
	if instruments.passengerVehicles, err = meter.Int64ObservableGauge("podsim.pod.passenger", metric.WithUnit("{pod}")); err != nil {
		return instruments, fmt.Errorf("create passenger pod metric: %w", err)
	}
	if instruments.stoppedPods, err = meter.Int64ObservableGauge("podsim.pod.stopped", metric.WithUnit("{pod}")); err != nil {
		return instruments, fmt.Errorf("create stopped pod metric: %w", err)
	}
	if instruments.passengerDistance, err = meter.Float64ObservableGauge("podsim.travel.passenger.distance", metric.WithUnit("m")); err != nil {
		return instruments, fmt.Errorf("create passenger distance metric: %w", err)
	}
	if instruments.emptyDistance, err = meter.Float64ObservableGauge("podsim.travel.empty.distance", metric.WithUnit("m")); err != nil {
		return instruments, fmt.Errorf("create empty distance metric: %w", err)
	}
	if instruments.averageWait, err = meter.Float64ObservableGauge("podsim.wait.average", metric.WithUnit("s")); err != nil {
		return instruments, fmt.Errorf("create average wait metric: %w", err)
	}
	if instruments.maximumWait, err = meter.Float64ObservableGauge("podsim.wait.maximum", metric.WithUnit("s")); err != nil {
		return instruments, fmt.Errorf("create maximum wait metric: %w", err)
	}
	if instruments.checkpoints, err = meter.Int64ObservableGauge("podsim.checkpoint.retained", metric.WithUnit("{checkpoint}"),
		metric.WithDescription("Save points that the session keeps in memory.")); err != nil {
		return instruments, fmt.Errorf("create retained checkpoint metric: %w", err)
	}
	if instruments.httpSheds, err = meter.Int64ObservableCounter("podsim.http.sheds", metric.WithUnit("{request}"),
		metric.WithDescription("HTTP 503 replies sent when an admission limit was full.")); err != nil {
		return instruments, fmt.Errorf("create HTTP shed metric: %w", err)
	}
	if instruments.commandUnsavedReplies, err = meter.Int64ObservableCounter("podsim.command.unsaved_replies", metric.WithUnit("{reply}"),
		metric.WithDescription("Command replies sent with stateSaved false.")); err != nil {
		return instruments, fmt.Errorf("create command unsaved replies metric: %w", err)
	}
	instruments.incidents = map[string]metric.Int64ObservableGauge{}
	for _, series := range incidentSeries(session.IncidentMetrics{}) {
		if instruments.incidents[series.name], err = meter.Int64ObservableGauge(series.name, metric.WithUnit(series.unit)); err != nil {
			return instruments, fmt.Errorf("create incident metric: %w", err)
		}
	}
	if instruments.state, err = newStateInstruments(meter); err != nil {
		return instruments, err
	}
	return instruments, nil
}

func newStateInstruments(meter metric.Meter) (stateInstruments, error) {
	var instruments stateInstruments
	var err error
	if instruments.saves, err = meter.Int64ObservableCounter("podsim.state.saves", metric.WithUnit("{save}"),
		metric.WithDescription("Session state saves by result.")); err != nil {
		return instruments, fmt.Errorf("create state save metric: %w", err)
	}
	if instruments.size, err = meter.Int64ObservableGauge("podsim.state.size", metric.WithUnit("By"),
		metric.WithDescription("Compressed size of the last saved session state.")); err != nil {
		return instruments, fmt.Errorf("create state size metric: %w", err)
	}
	if instruments.unsaved, err = meter.Float64ObservableGauge("podsim.state.unsaved", metric.WithUnit("s"),
		metric.WithDescription("Time since the last good save, or 0 when the session did not change after it.")); err != nil {
		return instruments, fmt.Errorf("create unsaved state metric: %w", err)
	}
	if instruments.enabled, err = meter.Int64ObservableGauge("podsim.state.enabled", metric.WithUnit("{1}"),
		metric.WithDescription("1 while the session saves its state, and 0 when saving is off.")); err != nil {
		return instruments, fmt.Errorf("create state saving metric: %w", err)
	}
	return instruments, nil
}

func (i sessionInstruments) observables() []metric.Observable {
	all := []metric.Observable{
		i.tick, i.submitted, i.completed, i.pending, i.interrupted,
		i.vehicles, i.activeVehicles, i.passengerVehicles, i.stoppedPods,
		i.passengerDistance, i.emptyDistance, i.averageWait, i.maximumWait,
		i.checkpoints, i.httpSheds, i.commandUnsavedReplies,
		i.state.saves, i.state.size, i.state.unsaved, i.state.enabled,
	}
	for _, instrument := range i.stream {
		all = append(all, instrument)
	}
	for _, instrument := range i.incidents {
		all = append(all, instrument)
	}
	return all
}

// incidentGauge is one incident series and its value.
type incidentGauge struct {
	name, unit string
	value      int64
}

// incidentSeries returns the incident series of m (incident stage 7 contract,
// section 5.5).
func incidentSeries(m session.IncidentMetrics) []incidentGauge {
	return []incidentGauge{
		{"podsim.incident.fault.active", "{fault}", int64(m.FaultActive)},
		{"podsim.incident.fault.started", "{fault}", m.FaultStarted},
		{"podsim.incident.fault.sampled", "{event}", m.FaultSampled},
		{"podsim.incident.fault.skipped", "{event}", m.FaultSkipped},
		{"podsim.incident.fault.delayed_rider_ticks", "{tick}", m.DelayedRiderTicks},
		{"podsim.incident.emergency.active", "{emergency}", int64(m.EmergencyActive)},
		{"podsim.incident.emergency.started", "{emergency}", m.EmergencyStarted},
		{"podsim.incident.emergency.sampled", "{event}", m.EmergencySampled},
		{"podsim.incident.emergency.skipped", "{event}", m.EmergencySkipped},
	}
}

func streamMetricValues(s session.StreamMetrics) map[string]int64 {
	return map[string]int64{"connections": int64(s.Connections), "full": counterValue(s.Full), "delta": counterValue(s.Delta), "bytes": counterValue(s.Bytes), "retained_bytes": int64(s.RetainedBytes), "encoding_bytes": int64(s.EncodingBytes), "pressure_sheds": counterValue(s.PressureSheds), "history_messages": int64(s.HistoryMessages), "history_first": counterValue(s.HistoryFirst), "history_last": counterValue(s.HistoryLast), "outstanding_messages": int64(s.OutstandingMessages), "outstanding_bytes": int64(s.OutstandingBytes), "ack_age_ms": s.OldestACKMilliseconds, "resync_history": counterValue(s.ResyncHistory), "resync_source": counterValue(s.ResyncSource)}
}
