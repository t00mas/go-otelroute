package otelroute

import (
	"errors"
	"testing"

	"github.com/grafana/clusterurl/pkg/clusterurl"
)

func TestNewConfigPanic(t *testing.T) {
	orig := clustererFactory
	defer func() { clustererFactory = orig }()

	clustererFactory = func() (*clusterurl.ClusterURLClassifier, error) {
		return nil, errors.New("mock init failure")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected newConfig to panic on clusterer init failure")
		}
	}()
	newConfig()
}
