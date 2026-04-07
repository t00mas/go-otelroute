package otelroute

import (
	"github.com/grafana/clusterurl/pkg/clusterurl"
)

type config struct {
	clusterer *clusterurl.ClusterURLClassifier
}

// Option configures the middleware.
type Option func(*config)

// WithClusterer sets a pre-built ClusterURLClassifier for route inference.
// Use this when you want full control over the clusterer configuration.
func WithClusterer(c *clusterurl.ClusterURLClassifier) Option {
	return func(cfg *config) {
		cfg.clusterer = c
	}
}

// clustererFactory is a package-level var so tests can replace it.
var clustererFactory = func() (*clusterurl.ClusterURLClassifier, error) {
	return clusterurl.NewClusterURLClassifier(nil)
}

// newConfig initialises a config with defaults, then applies opts.
// Panics only if the embedded model is corrupt — impossible in normal use.
func newConfig(opts ...Option) *config {
	c, err := clustererFactory()
	if err != nil {
		panic("otelroute: failed to initialise default clusterer: " + err.Error())
	}
	cfg := &config{clusterer: c}
	for _, o := range opts {
		o(cfg)
	}
	return cfg
}
