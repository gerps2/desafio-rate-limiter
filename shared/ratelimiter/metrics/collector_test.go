package metrics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMetricsCollector(t *testing.T) {
	collector := NewMetricsCollector()
	assert.NotNil(t, collector)

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(0), metrics.TotalRequests)
	assert.Equal(t, int64(0), metrics.AllowedRequests)
	assert.Equal(t, int64(0), metrics.BlockedRequests)
	assert.Equal(t, int64(0), metrics.ActiveBans)
}

func TestMetricsCollector_RecordRequest(t *testing.T) {
	collector := NewMetricsCollector()

	collector.RecordRequest()
	collector.RecordRequest()

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(2), metrics.TotalRequests)
}

func TestMetricsCollector_RecordAllowed(t *testing.T) {
	collector := NewMetricsCollector()

	collector.RecordAllowed("user1")
	collector.RecordAllowed("user1")
	collector.RecordAllowed("user2")

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(3), metrics.AllowedRequests)
	assert.Equal(t, int64(2), metrics.RateByID["user1"])
	assert.Equal(t, int64(1), metrics.RateByID["user2"])
}

func TestMetricsCollector_RecordBlocked(t *testing.T) {
	collector := NewMetricsCollector()

	collector.RecordBlocked("user1")
	collector.RecordBlocked("user1")

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(2), metrics.BlockedRequests)
	assert.Equal(t, int64(2), metrics.RateByID["user1"])
}

func TestMetricsCollector_RecordBan(t *testing.T) {
	collector := NewMetricsCollector()

	collector.RecordBan()
	collector.RecordBan()

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(2), metrics.ActiveBans)
}

func TestMetricsCollector_RecordUnban(t *testing.T) {
	collector := NewMetricsCollector()

	collector.RecordBan()
	collector.RecordBan()
	collector.RecordUnban()

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(1), metrics.ActiveBans)
}

func TestMetricsCollector_Reset(t *testing.T) {
	collector := NewMetricsCollector()

	collector.RecordRequest()
	collector.RecordAllowed("user1")
	collector.RecordBlocked("user2")
	collector.RecordBan()

	collector.Reset()

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(0), metrics.TotalRequests)
	assert.Equal(t, int64(0), metrics.AllowedRequests)
	assert.Equal(t, int64(0), metrics.BlockedRequests)
	assert.Equal(t, int64(0), metrics.ActiveBans)
	assert.Empty(t, metrics.RateByID)
}

func TestMetricsCollector_Concurrent(t *testing.T) {
	collector := NewMetricsCollector()

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				collector.RecordRequest()
				collector.RecordAllowed("user1")
			}
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	metrics := collector.GetMetrics()
	assert.Equal(t, int64(1000), metrics.TotalRequests)
	assert.Equal(t, int64(1000), metrics.AllowedRequests)
}
