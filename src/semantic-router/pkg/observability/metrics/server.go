package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewServeMux returns a mux serving only the Prometheus scrape endpoint.
//
// The metrics listener deliberately avoids http.DefaultServeMux: packages such
// as net/http/pprof register handlers there from their init functions, which
// would otherwise expose debug endpoints on the metrics port.
func NewServeMux(collectors ...prometheus.Collector) *http.ServeMux {
	mux := http.NewServeMux()
	gatherer := prometheus.DefaultGatherer
	if len(collectors) > 0 {
		registry := prometheus.NewRegistry()
		registry.MustRegister(collectors...)
		gatherer = prometheus.Gatherers{gatherer, registry}
	}
	handler := promhttp.HandlerFor(gatherer, promhttp.HandlerOpts{})
	mux.Handle("/metrics", promhttp.InstrumentMetricHandler(prometheus.DefaultRegisterer, handler))
	return mux
}
