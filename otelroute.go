// Package otelroute provides an HTTP middleware that enriches active OpenTelemetry
// spans with missing HTTP semantic convention attributes.
//
// Standard net/http instrumentation (e.g. otelhttp) cannot populate http.route
// without router cooperation, leading to unbounded metric cardinality. This
// middleware infers the route from the URL path using the clusterurl ML model
// and also adds client.address and network.protocol.version.
//
// Usage:
//
//	h, err := otelroute.New(myHandler)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	http.ListenAndServe(":8080", otelhttp.NewHandler(h, "server"))
package otelroute

import (
	"context"
	"net"
	"net/http"
	"strings"

	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

type contextKey struct{}

type routeHolder struct {
	route string
}

// SetRoute explicitly marks the matched route pattern on the request so the
// middleware uses it instead of inferring it from the URL path. Call this from
// your router or handler when you know the template (e.g. "/users/{id}").
//
// The request must have passed through the otelroute middleware for this to
// have any effect.
func SetRoute(r *http.Request, route string) {
	if h, ok := r.Context().Value(contextKey{}).(*routeHolder); ok {
		h.route = route
	}
}

// New wraps next and returns an http.Handler that enriches the active OTel
// span with missing HTTP semantic convention attributes after the wrapped
// handler returns:
//
//   - http.route  — inferred via clusterurl or set explicitly via SetRoute
//   - client.address — real client IP, proxy-header aware
//   - network.protocol.version — e.g. "1.1" or "2.0"
//
// It is a no-op when there is no recording span in the request context.
func New(next http.Handler, opts ...Option) (http.Handler, error) {
	cfg, err := newConfig(opts...)
	if err != nil {
		return nil, err
	}
	return &middleware{next: next, cfg: cfg}, nil
}

type middleware struct {
	next http.Handler
	cfg  *config
}

func (m *middleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	holder := &routeHolder{}
	r = r.WithContext(context.WithValue(r.Context(), contextKey{}, holder))

	m.next.ServeHTTP(w, r)

	span := trace.SpanFromContext(r.Context())
	if !span.IsRecording() {
		return
	}

	route := holder.route
	if route == "" {
		route = m.cfg.clusterer.ClusterURL(r.URL.Path)
	}
	if route != "" {
		span.SetAttributes(semconv.HTTPRoute(route))
	}

	if ip := clientIP(r); ip != "" {
		span.SetAttributes(semconv.ClientAddress(ip))
	}

	if v := protoVersion(r.Proto); v != "" {
		span.SetAttributes(semconv.NetworkProtocolVersion(v))
	}
}

// clientIP returns the best-effort real client IP, checking proxy headers
// before falling back to RemoteAddr.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// protoVersion extracts the version from an HTTP proto string like "HTTP/1.1".
func protoVersion(proto string) string {
	if _, v, ok := strings.Cut(proto, "/"); ok {
		return v
	}
	return ""
}
