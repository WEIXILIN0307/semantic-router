package metrics

import "github.com/prometheus/client_golang/prometheus"

type systemOneBreakerCollector struct {
	snapshot func() map[string]string
	desc     *prometheus.Desc
}

// NewSystemOneBreakerCollector samples the serving generation on each scrape.
func NewSystemOneBreakerCollector(snapshot func() map[string]string) prometheus.Collector {
	return &systemOneBreakerCollector{
		snapshot: snapshot,
		desc: prometheus.NewDesc("sr_systemone_signal_breaker_state",
			"Current custom System One signal circuit breaker state in the serving router generation.",
			[]string{"deployment", "state"}, nil),
	}
}

func (c *systemOneBreakerCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

func (c *systemOneBreakerCollector) Collect(ch chan<- prometheus.Metric) {
	for deployment, current := range c.snapshot() {
		for _, state := range []string{"closed", "open", "half_open"} {
			value := 0.0
			if state == current {
				value = 1
			}
			ch <- prometheus.MustNewConstMetric(c.desc, prometheus.GaugeValue, value, deployment, state)
		}
	}
}
