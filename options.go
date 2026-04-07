package otelroute

import (
	"github.com/grafana/clusterurl/pkg/clusterurl"
)

type config struct {
	clusterer *clusterurl.ClusterURLClassifier
}

// Option configures the middleware.
type Option func(*config)

// WithClusterer sets a custom ClusterURLClassifier for route inference.
// Use this to tune the clustering behaviour (e.g. custom model path, cache
// size, or additional valid characters).
func WithClusterer(c *clusterurl.ClusterURLClassifier) Option {
	return func(cfg *config) {
		cfg.clusterer = c
	}
}

func newConfig(opts ...Option) (*config, error) {
	c, err := clusterurl.NewClusterURLClassifier(nil) // uses embedded model + defaults
	if err != nil {
		return nil, err
	}
	cfg := &config{clusterer: c}
	for _, o := range opts {
		o(cfg)
	}
	return cfg, nil
}
