package metrics

import (
	"sync"
	"sync/atomic"
)

type Metrics struct {
	TotalRequests   int64            `json:"total_requests"`
	AllowedRequests int64            `json:"allowed_requests"`
	BlockedRequests int64            `json:"blocked_requests"`
	ActiveBans      int64            `json:"active_bans"`
	RateByID        map[string]int64 `json:"rate_by_identifier"`
}

type MetricsCollector struct {
	totalRequests   atomic.Int64
	allowedRequests atomic.Int64
	blockedRequests atomic.Int64
	activeBans      atomic.Int64
	rateByID        sync.Map
	mu              sync.RWMutex
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{}
}

func (m *MetricsCollector) RecordRequest() {
	m.totalRequests.Add(1)
}

func (m *MetricsCollector) RecordAllowed(identifier string) {
	m.allowedRequests.Add(1)
	m.incrementIdentifier(identifier)
}

func (m *MetricsCollector) RecordBlocked(identifier string) {
	m.blockedRequests.Add(1)
	m.incrementIdentifier(identifier)
}

func (m *MetricsCollector) RecordBan() {
	m.activeBans.Add(1)
}

func (m *MetricsCollector) RecordUnban() {
	m.activeBans.Add(-1)
}

func (m *MetricsCollector) incrementIdentifier(identifier string) {
	val, _ := m.rateByID.LoadOrStore(identifier, &atomic.Int64{})
	counter := val.(*atomic.Int64)
	counter.Add(1)
}

func (m *MetricsCollector) GetMetrics() *Metrics {
	rateMap := make(map[string]int64)
	m.rateByID.Range(func(key, value interface{}) bool {
		identifier := key.(string)
		counter := value.(*atomic.Int64)
		rateMap[identifier] = counter.Load()
		return true
	})

	return &Metrics{
		TotalRequests:   m.totalRequests.Load(),
		AllowedRequests: m.allowedRequests.Load(),
		BlockedRequests: m.blockedRequests.Load(),
		ActiveBans:      m.activeBans.Load(),
		RateByID:        rateMap,
	}
}

func (m *MetricsCollector) Reset() {
	m.totalRequests.Store(0)
	m.allowedRequests.Store(0)
	m.blockedRequests.Store(0)
	m.activeBans.Store(0)
	m.rateByID = sync.Map{}
}
