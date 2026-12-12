package metrics

import (
	"net/http"
	"net/http/httptest"
	// Imported for its side effect: net/http/pprof registers the debug
	// endpoints on http.DefaultServeMux, which is exactly the leak the metrics
	// mux must not inherit.
	_ "net/http/pprof"
	"strings"
	"testing"
)

func TestMetricsServeMuxDoesNotExposeProfiling(t *testing.T) {
	// Guards against the assertion below passing vacuously: it is only a
	// regression test while the default mux really does carry pprof.
	defaultRecorder := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(defaultRecorder, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
	if defaultRecorder.Code == http.StatusNotFound {
		t.Fatal("net/http/pprof did not register on http.DefaultServeMux; the leak this test guards can no longer occur")
	}

	for _, path := range []string{"/debug/pprof/", "/debug/pprof/heap", "/debug/pprof/profile"} {
		recorder := httptest.NewRecorder()
		NewServeMux().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))

		if recorder.Code != http.StatusNotFound {
			t.Fatalf("GET %s on the metrics mux returned %d, want %d", path, recorder.Code, http.StatusNotFound)
		}
	}
}

func TestMetricsServeMuxSamplesCurrentBreakerStates(t *testing.T) {
	states := map[string]string{"primary": "open"}
	mux := NewServeMux(NewSystemOneBreakerCollector(func() map[string]string { return states }))
	scrape := func() string {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("metrics status = %d", recorder.Code)
		}
		return recorder.Body.String()
	}
	if body := scrape(); !strings.Contains(body, `sr_systemone_signal_breaker_state{deployment="primary",state="open"} 1`) ||
		!strings.Contains(body, `sr_systemone_signal_breaker_state{deployment="primary",state="closed"} 0`) {
		t.Fatal("scrape did not report exactly the supplied active state")
	}
	states = map[string]string{"replacement": "closed"}
	if body := scrape(); strings.Contains(body, `sr_systemone_signal_breaker_state{deployment="primary"`) ||
		!strings.Contains(body, `sr_systemone_signal_breaker_state{deployment="replacement",state="closed"} 1`) {
		t.Fatal("scrape did not replace the previous deployment series")
	}
}
