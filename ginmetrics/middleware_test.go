package ginmetrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

func TestMonitorCountsPanickingRequests(t *testing.T) {
	previousMonitor, previousFilter := monitor, bloomFilter
	previousRegisterer := prometheus.DefaultRegisterer
	t.Cleanup(func() {
		monitor, bloomFilter = previousMonitor, previousFilter
		prometheus.DefaultRegisterer = previousRegisterer
	})
	monitor = nil
	registry := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = registry

	router := gin.New()
	GetMonitor().UseWithoutExposingEndpoint(router)
	router.GET("/panic", func(c *gin.Context) {
		panic("handler failed")
	})
	func() {
		defer func() {
			if got := recover(); got != "handler failed" {
				t.Fatalf("recovered %v, want the original panic", got)
			}
		}()
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/panic", nil))
	}()

	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() == metricRequestTotal {
			if got := family.Metric[0].GetCounter().GetValue(); got != 1 {
				t.Fatalf("request count = %v, want 1", got)
			}
			return
		}
	}
	t.Fatal("request total missing after panic")
}
