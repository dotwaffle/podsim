package telemetry

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/dotwaffle/podsim/internal/session"
)

func TestEnabledSignals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name                    string
		environment             map[string]string
		wantTraces, wantMetrics bool
	}{
		{name: "disabled"},
		{name: "common endpoint", environment: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector:4318"}, wantTraces: true, wantMetrics: true},
		{name: "traces only", environment: map[string]string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "http://collector/v1/traces"}, wantTraces: true},
		{name: "metrics only", environment: map[string]string{"OTEL_EXPORTER_OTLP_METRICS_ENDPOINT": "http://collector/v1/metrics"}, wantMetrics: true},
		{name: "metrics suppressed", environment: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector:4318", "OTEL_METRICS_EXPORTER": "none"}, wantTraces: true},
		{name: "SDK disabled", environment: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector:4318", "OTEL_SDK_DISABLED": "true"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			traces, metrics := enabledSignals(func(name string) string { return test.environment[name] })
			if traces != test.wantTraces || metrics != test.wantMetrics {
				t.Fatalf("enabled signals = %t, %t", traces, metrics)
			}
		})
	}
}

func TestInstrumentRequestExcludesHighRateAndHealthPaths(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		path string
		want bool
	}{{path: "/api/state"}, {path: "/healthz"}, {path: "/api/project", want: true}, {path: "/game.html", want: true}} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, test.path, http.NoBody)
		if got := instrumentRequest(request); got != test.want {
			t.Fatalf("instrument %s = %t", test.path, got)
		}
	}
}

func TestSessionMetricsReportRetainedCheckpoints(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name        string
		checkpoints int
	}{{name: "none"}, {name: "limit", checkpoints: 8}} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			reader := sdkmetric.NewManualReader()
			meter := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter(instrumentationName)
			snapshot := func() session.Metrics { return session.Metrics{Checkpoints: test.checkpoints} }
			if _, err := registerSessionMetrics(meter, snapshot); err != nil {
				t.Fatal(err)
			}
			var collected metricdata.ResourceMetrics
			if err := reader.Collect(t.Context(), &collected); err != nil {
				t.Fatal(err)
			}
			retained, ok := findMetric(collected, "podsim.checkpoint.retained")
			if !ok {
				t.Fatal("podsim.checkpoint.retained is missing")
			}
			gauge, ok := retained.Data.(metricdata.Gauge[int64])
			if !ok || retained.Unit != "{checkpoint}" || len(gauge.DataPoints) != 1 ||
				gauge.DataPoints[0].Value != int64(test.checkpoints) {
				t.Fatalf("podsim.checkpoint.retained = %+v, want one %d {checkpoint} gauge point", retained, test.checkpoints)
			}
		})
	}
}

// TestSessionMetricsReportInterruptedOrders checks the gauge of the
// orders that ended interrupted (incident contract, section 8.4).
func TestSessionMetricsReportInterruptedOrders(t *testing.T) {
	t.Parallel()
	reader := sdkmetric.NewManualReader()
	meter := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter(instrumentationName)
	snapshot := func() session.Metrics { return session.Metrics{Pending: 4, Interrupted: 3} }
	if _, err := registerSessionMetrics(meter, snapshot); err != nil {
		t.Fatal(err)
	}
	var collected metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &collected); err != nil {
		t.Fatal(err)
	}
	interrupted, ok := findMetric(collected, "podsim.orders.interrupted")
	if !ok {
		t.Fatal("podsim.orders.interrupted is missing")
	}
	gauge, ok := interrupted.Data.(metricdata.Gauge[int64])
	if !ok || interrupted.Unit != "{order}" || len(gauge.DataPoints) != 1 || gauge.DataPoints[0].Value != 3 {
		t.Fatalf("podsim.orders.interrupted = %+v, want one 3 {order} gauge point", interrupted)
	}
}

// TestSessionMetricsReportIncidents checks that each incident gauge of the
// incident stage 7 contract reports its own value.
func TestSessionMetricsReportIncidents(t *testing.T) {
	t.Parallel()
	reader := sdkmetric.NewManualReader()
	meter := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter(instrumentationName)
	snapshot := func() session.Metrics {
		return session.Metrics{Incidents: session.IncidentMetrics{
			FaultActive: 1, FaultStarted: 2, FaultSampled: 3, FaultSkipped: 4, DelayedRiderTicks: 5,
			EmergencyActive: 6, EmergencyStarted: 7, EmergencySampled: 8, EmergencySkipped: 9,
		}}
	}
	if _, err := registerSessionMetrics(meter, snapshot); err != nil {
		t.Fatal(err)
	}
	var collected metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &collected); err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		name, unit string
		value      int64
	}{
		{"podsim.incident.fault.active", "{fault}", 1},
		{"podsim.incident.fault.started", "{fault}", 2},
		{"podsim.incident.fault.sampled", "{event}", 3},
		{"podsim.incident.fault.skipped", "{event}", 4},
		{"podsim.incident.fault.delayed_rider_ticks", "{tick}", 5},
		{"podsim.incident.emergency.active", "{emergency}", 6},
		{"podsim.incident.emergency.started", "{emergency}", 7},
		{"podsim.incident.emergency.sampled", "{event}", 8},
		{"podsim.incident.emergency.skipped", "{event}", 9},
	} {
		got, ok := findMetric(collected, want.name)
		if !ok {
			t.Errorf("%s is missing", want.name)
			continue
		}
		gauge, ok := got.Data.(metricdata.Gauge[int64])
		if !ok || got.Unit != want.unit || len(gauge.DataPoints) != 1 || gauge.DataPoints[0].Value != want.value {
			t.Errorf("%s = %+v, want one %d %s gauge point", want.name, got, want.value, want.unit)
		}
	}
}

func TestSessionMetricsReportStateSaves(t *testing.T) {
	t.Parallel()
	// saving returns the metrics of a session that saves its state.
	saving := func(change func(*session.Metrics)) session.Metrics {
		metrics := session.Metrics{Tick: 1200, StateConfigured: true, StateEnabled: true}
		change(&metrics)
		return metrics
	}
	unsaved := func(seconds float64) func(*session.Metrics) {
		return func(metrics *session.Metrics) { metrics.StateUnsavedSeconds = seconds }
	}
	tests := []struct {
		name string
		// snapshots holds the session metrics of each collection.
		snapshots []session.Metrics
		// want holds the state series of each collection.
		want []map[string]float64
	}{
		{"no store", []session.Metrics{{Tick: 1200, Checkpoints: 1}}, []map[string]float64{{}}},
		{"no good save", []session.Metrics{saving(unsaved(30)), saving(unsaved(90))}, []map[string]float64{
			{"podsim.state.saves{result=ok}": 0, "podsim.state.saves{result=error}": 0, "podsim.state.unsaved": 30, "podsim.state.enabled": 1},
			{"podsim.state.saves{result=ok}": 0, "podsim.state.saves{result=error}": 0, "podsim.state.unsaved": 90, "podsim.state.enabled": 1},
		}},
		{"good and bad save", []session.Metrics{saving(func(metrics *session.Metrics) {
			metrics.StateSaves, metrics.StateSaveErrors, metrics.StateBytes, metrics.StateUnsavedSeconds = 1, 1, 4096, 30
		})}, []map[string]float64{{
			"podsim.state.saves{result=ok}": 1, "podsim.state.saves{result=error}": 1,
			"podsim.state.size": 4096, "podsim.state.unsaved": 30, "podsim.state.enabled": 1,
		}}},
		{"saved revision", []session.Metrics{saving(func(metrics *session.Metrics) {
			metrics.StateSaves, metrics.StateBytes = 2, 4096
		})}, []map[string]float64{{
			"podsim.state.saves{result=ok}": 2, "podsim.state.saves{result=error}": 0,
			"podsim.state.size": 4096, "podsim.state.unsaved": 0, "podsim.state.enabled": 1,
		}}},
		{"saving off", []session.Metrics{{StateConfigured: true, StateUnsavedSeconds: 600}}, []map[string]float64{{
			"podsim.state.saves{result=ok}": 0, "podsim.state.saves{result=error}": 0,
			"podsim.state.unsaved": 600, "podsim.state.enabled": 0,
		}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			reader := sdkmetric.NewManualReader()
			meter := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter(instrumentationName)
			// Collect runs the callback in the goroutine of the test.
			var collection int
			snapshot := func() session.Metrics { return test.snapshots[collection] }
			if _, err := registerSessionMetrics(meter, snapshot); err != nil {
				t.Fatal(err)
			}
			for index, want := range test.want {
				collection = index
				var collected metricdata.ResourceMetrics
				if err := reader.Collect(t.Context(), &collected); err != nil {
					t.Fatal(err)
				}
				if got := stateSeries(t, collected); !maps.Equal(got, want) {
					t.Fatalf("collection %d: state series = %v, want %v", index, got, want)
				}
			}
		})
	}
}

// stateSeries returns the value of each podsim.state series in collected.
// The key of a series with attributes adds them in braces. stateSeries also
// checks the data type and the unit of each state instrument.
func stateSeries(t *testing.T, collected metricdata.ResourceMetrics) map[string]float64 {
	t.Helper()
	kinds := map[string]string{
		"podsim.state.saves":   "metricdata.Sum[int64] {save}",
		"podsim.state.size":    "metricdata.Gauge[int64] By",
		"podsim.state.unsaved": "metricdata.Gauge[float64] s",
		"podsim.state.enabled": "metricdata.Gauge[int64] {1}",
	}
	series := make(map[string]float64)
	for _, scope := range collected.ScopeMetrics {
		for _, data := range scope.Metrics {
			if !strings.HasPrefix(data.Name, "podsim.state.") {
				continue
			}
			if kind := fmt.Sprintf("%T %s", data.Data, data.Unit); kind != kinds[data.Name] {
				t.Errorf("%s is %s, want %s", data.Name, kind, kinds[data.Name])
			}
			switch points := data.Data.(type) {
			case metricdata.Sum[int64]:
				if !points.IsMonotonic || points.Temporality != metricdata.CumulativeTemporality {
					t.Errorf("%s is not a cumulative counter", data.Name)
				}
				addPoints(series, data.Name, points.DataPoints)
			case metricdata.Gauge[int64]:
				addPoints(series, data.Name, points.DataPoints)
			case metricdata.Gauge[float64]:
				addPoints(series, data.Name, points.DataPoints)
			}
		}
	}
	return series
}

// addPoints adds the value of each point to series.
func addPoints[N int64 | float64](series map[string]float64, name string, points []metricdata.DataPoint[N]) {
	for _, point := range points {
		key := name
		if point.Attributes.Len() > 0 {
			key += "{" + point.Attributes.Encoded(attribute.DefaultEncoder()) + "}"
		}
		series[key] = float64(point.Value)
	}
}

func findMetric(collected metricdata.ResourceMetrics, name string) (metricdata.Metrics, bool) {
	for _, scope := range collected.ScopeMetrics {
		for _, data := range scope.Metrics {
			if data.Name == name {
				return data, true
			}
		}
	}
	return metricdata.Metrics{}, false
}

func TestStreamMetricsHaveNoClientLabels(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(t.Context()) })
	s := session.StreamMetrics{Connections: 2, Full: 1, Delta: 20, RetainedBytes: 4096, OutstandingMessages: 12, OldestACKMilliseconds: 600}
	if _, err := registerSessionMetrics(provider.Meter(instrumentationName), func() session.Metrics { return session.Metrics{Stream: s} }); err != nil {
		t.Fatal(err)
	}
	var result metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &result); err != nil {
		t.Fatal(err)
	}
	for name, want := range streamMetricValues(s) {
		m, ok := findMetric(result, "podsim.stream."+name)
		if !ok {
			t.Fatal("missing stream metric", name)
		}
		g, ok := m.Data.(metricdata.Gauge[int64])
		if !ok || len(g.DataPoints) != 1 || g.DataPoints[0].Value != want || g.DataPoints[0].Attributes.Len() != 0 {
			t.Fatal("invalid or labeled stream metric", name)
		}
	}
}

func TestBoundedRouteTemplates(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/api/command", "/api/command"},
		{"/api/presets/london-full", "/api/presets/{name}"},
		{"/api/presets/custom-abc", "/api/presets/{name}"},
		{"/game.html", "/*"},
		{"/unknown/deep/path", "/*"},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, http.NoBody)
		if got := boundedRoute(req); got != tc.want {
			t.Errorf("boundedRoute(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestSessionMetricsReportShedsAndUnsavedReplies(t *testing.T) {
	t.Parallel()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(t.Context()) })
	snapshot := func() session.Metrics {
		return session.Metrics{
			StateConfigured:       true,
			HTTPSheds:             7,
			CommandUnsavedReplies: 3,
		}
	}
	if _, err := registerSessionMetrics(provider.Meter(instrumentationName), snapshot); err != nil {
		t.Fatal(err)
	}
	var collected metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &collected); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		unit string
		want int64
	}{
		{"podsim.http.sheds", "{request}", 7},
		{"podsim.command.unsaved_replies", "{reply}", 3},
	} {
		got, ok := findMetric(collected, tc.name)
		if !ok {
			t.Fatalf("%s is missing", tc.name)
		}
		sum, ok := got.Data.(metricdata.Sum[int64])
		if !ok || !sum.IsMonotonic || got.Unit != tc.unit || len(sum.DataPoints) != 1 || sum.DataPoints[0].Value != tc.want {
			t.Fatalf("%s = %+v, want monotonic sum %d %s", tc.name, got, tc.want, tc.unit)
		}
	}
}
