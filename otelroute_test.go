package otelroute_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	otelroute "github.com/t00mas/go-otelroute"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	oteltrace "go.opentelemetry.io/otel/trace"

	"context"
)

func newTestTracer(t *testing.T) (*trace.TracerProvider, *tracetest.SpanRecorder) {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	tp := trace.NewTracerProvider(trace.WithSpanProcessor(recorder))
	return tp, recorder
}

func startRequest(tp *trace.TracerProvider, method, path string) (*http.Request, oteltrace.Span) {
	ctx, span := tp.Tracer("test").Start(context.Background(), "test-span")
	r := httptest.NewRequest(method, path, nil)
	r = r.WithContext(ctx)
	return r, span
}

func findAttr(attrs []attribute.KeyValue, key attribute.Key) (attribute.Value, bool) {
	for _, a := range attrs {
		if a.Key == key {
			return a.Value, true
		}
	}
	return attribute.Value{}, false
}

func TestHTTPRouteInferred(t *testing.T) {
	tp, recorder := newTestTracer(t)

	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if err != nil {
		t.Fatal(err)
	}

	r, span := startRequest(tp, http.MethodGet, "/users/42/profile")
	mw.ServeHTTP(httptest.NewRecorder(), r)
	span.End()

	spans := recorder.Ended()
	if len(spans) == 0 {
		t.Fatal("no spans recorded")
	}
	val, ok := findAttr(spans[0].Attributes(), semconv.HTTPRouteKey)
	if !ok {
		t.Fatal("http.route not set")
	}
	if val.AsString() == "/users/42/profile" {
		t.Errorf("http.route was not clustered, got raw path: %s", val.AsString())
	}
	t.Logf("http.route = %s", val.AsString())
}

func TestHTTPRouteExplicit(t *testing.T) {
	tp, recorder := newTestTracer(t)

	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otelroute.SetRoute(r, "/users/{id}/profile")
	}))
	if err != nil {
		t.Fatal(err)
	}

	r, span := startRequest(tp, http.MethodGet, "/users/42/profile")
	mw.ServeHTTP(httptest.NewRecorder(), r)
	span.End()

	spans := recorder.Ended()
	val, ok := findAttr(spans[0].Attributes(), semconv.HTTPRouteKey)
	if !ok {
		t.Fatal("http.route not set")
	}
	if got := val.AsString(); got != "/users/{id}/profile" {
		t.Errorf("expected /users/{id}/profile, got %s", got)
	}
}

func TestClientAddressXForwardedFor(t *testing.T) {
	tp, recorder := newTestTracer(t)

	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if err != nil {
		t.Fatal(err)
	}

	r, span := startRequest(tp, http.MethodGet, "/")
	r.Header.Set("X-Forwarded-For", "203.0.113.5, 10.0.0.1")
	mw.ServeHTTP(httptest.NewRecorder(), r)
	span.End()

	spans := recorder.Ended()
	val, ok := findAttr(spans[0].Attributes(), semconv.ClientAddressKey)
	if !ok {
		t.Fatal("client.address not set")
	}
	if got := val.AsString(); got != "203.0.113.5" {
		t.Errorf("expected 203.0.113.5, got %s", got)
	}
}

func TestClientAddressXRealIP(t *testing.T) {
	tp, recorder := newTestTracer(t)

	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if err != nil {
		t.Fatal(err)
	}

	r, span := startRequest(tp, http.MethodGet, "/")
	r.Header.Set("X-Real-IP", "198.51.100.7")
	mw.ServeHTTP(httptest.NewRecorder(), r)
	span.End()

	spans := recorder.Ended()
	val, ok := findAttr(spans[0].Attributes(), semconv.ClientAddressKey)
	if !ok {
		t.Fatal("client.address not set")
	}
	if got := val.AsString(); got != "198.51.100.7" {
		t.Errorf("expected 198.51.100.7, got %s", got)
	}
}

func TestClientAddressRemoteAddr(t *testing.T) {
	tp, recorder := newTestTracer(t)

	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if err != nil {
		t.Fatal(err)
	}

	r, span := startRequest(tp, http.MethodGet, "/")
	r.RemoteAddr = "192.0.2.1:54321"
	mw.ServeHTTP(httptest.NewRecorder(), r)
	span.End()

	spans := recorder.Ended()
	val, ok := findAttr(spans[0].Attributes(), semconv.ClientAddressKey)
	if !ok {
		t.Fatal("client.address not set")
	}
	if got := val.AsString(); got != "192.0.2.1" {
		t.Errorf("expected 192.0.2.1, got %s", got)
	}
}

func TestNetworkProtocolVersion(t *testing.T) {
	tp, recorder := newTestTracer(t)

	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if err != nil {
		t.Fatal(err)
	}

	r, span := startRequest(tp, http.MethodGet, "/")
	r.Proto = "HTTP/2.0"
	mw.ServeHTTP(httptest.NewRecorder(), r)
	span.End()

	spans := recorder.Ended()
	val, ok := findAttr(spans[0].Attributes(), semconv.NetworkProtocolVersionKey)
	if !ok {
		t.Fatal("network.protocol.version not set")
	}
	if got := val.AsString(); got != "2.0" {
		t.Errorf("expected 2.0, got %s", got)
	}
}

func TestNoSpanNoOp(t *testing.T) {
	mw, err := otelroute.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	if err != nil {
		t.Fatal(err)
	}
	// No span in context — should not panic
	r := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	mw.ServeHTTP(httptest.NewRecorder(), r)
}
