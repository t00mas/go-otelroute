# go-otelroute

[![CI](https://github.com/t00mas/go-otelroute/actions/workflows/ci.yml/badge.svg)](https://github.com/t00mas/go-otelroute/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/t00mas/go-otelroute/branch/main/graph/badge.svg)](https://codecov.io/gh/t00mas/go-otelroute)
[![Go Reference](https://pkg.go.dev/badge/github.com/t00mas/go-otelroute.svg)](https://pkg.go.dev/github.com/t00mas/go-otelroute)

Go HTTP middleware that enriches active [OpenTelemetry](https://opentelemetry.io/) spans with missing [semantic convention](https://opentelemetry.io/docs/specs/semconv/http/http-spans/) attributes.

## The problem

Standard `net/http` instrumentation (e.g. [`otelhttp`](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp)) cannot populate `http.route` unless your router explicitly sets it. Without it, every unique URL becomes a separate metric series:

```
# Without http.route — unbounded cardinality
http_server_request_duration{http_target="/users/1"}
http_server_request_duration{http_target="/users/2"}
http_server_request_duration{http_target="/users/3"}
...

# With http.route — one series per route
http_server_request_duration{http_route="/users/*"}
```

## What it sets

| Attribute | Source |
|-----------|--------|
| `http.route` | Inferred from URL path via [clusterurl](https://github.com/grafana/clusterurl), or set explicitly via `SetRoute` |
| `client.address` | `X-Forwarded-For` → `X-Real-IP` → `RemoteAddr` |
| `network.protocol.version` | `r.Proto` (e.g. `"1.1"`, `"2.0"`) |

Attributes are set only when there is a recording span in the request context. It is a no-op otherwise.

## Installation

```sh
go get github.com/t00mas/go-otelroute
```

## Usage

### With `net/http` and `otelhttp`

Wrap your handler with `otelroute.New` inside `otelhttp.NewHandler`:

```go
import (
    "net/http"

    otelroute "github.com/t00mas/go-otelroute"
    "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

mux := http.NewServeMux()
mux.HandleFunc("/users/", handleUsers)

enriched, err := otelroute.New(mux)
if err != nil {
    log.Fatal(err)
}

// otelhttp creates the span; otelroute enriches it
http.ListenAndServe(":8080", otelhttp.NewHandler(enriched, "server"))
```

### With a router that knows its routes (e.g. chi, gorilla/mux)

If your router can supply the matched route pattern, call `SetRoute` from your handler or middleware so the exact pattern is used instead of the inferred one:

```go
import otelroute "github.com/t00mas/go-otelroute"

func myMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // e.g. chi.RouteContext(r.Context()).RoutePattern()
        otelroute.SetRoute(r, routePattern)
        next.ServeHTTP(w, r)
    })
}
```

### Custom clusterer

```go
import (
    "github.com/grafana/clusterurl/pkg/clusterurl"
    otelroute "github.com/t00mas/go-otelroute"
)

cfg := clusterurl.DefaultConfig()
cfg.CacheSize = 4096

c, err := clusterurl.NewClusterURLClassifier(cfg)
if err != nil {
    log.Fatal(err)
}

mw, err := otelroute.New(myHandler, otelroute.WithClusterer(c))
```

## License

Apache 2.0 — same as [OpenTelemetry](https://github.com/open-telemetry/opentelemetry-go) and [clusterurl](https://github.com/grafana/clusterurl).
