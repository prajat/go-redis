package main

import (
	"fmt"
	"time"

	"github.com/prajat/go-redis/store"
)

// MetricsMiddleware tracks usage statistics for the store.
// Like LoggingMiddleware, it wraps a Storer and records how many times each operation gets called.

type MetricsMiddleware struct {
	inner                                                store.Storer
	getCalls, setCalls, deleteCalls, lenCalls, getMisses int
	totalGetLatency, totalSetLatency                     time.Duration
}

func NewMetricsMiddleware(inner store.Storer) *MetricsMiddleware {
	return &MetricsMiddleware{
		inner: inner,
	}
}

func (m *MetricsMiddleware) Keys() []string {
	return m.inner.Keys()
}

func (m *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()
	val, err := m.inner.Get(key)

	m.getCalls++
	if err != nil {
		m.getMisses++ // a Get that errored is a cache miss
	}

	m.totalGetLatency += time.Since(start)

	return val, err
}

func (m *MetricsMiddleware) Set(key, value string) error {
	start := time.Now()
	err := m.inner.Set(key, value)
	m.setCalls++
	m.totalSetLatency += time.Since(start)

	return err
}

func (m *MetricsMiddleware) Delete(key string) {
	m.deleteCalls++
	m.inner.Delete(key)
}

func (m *MetricsMiddleware) Len() int {
	m.lenCalls++
	return m.inner.Len()
}

func (m *MetricsMiddleware) Report() {
	fmt.Printf("GET calls: %d. (missed %d)\n", m.getCalls, m.getMisses)
	fmt.Printf("SET calls: %d\n", m.setCalls)
	fmt.Printf("DELETE calls: %d\n", m.deleteCalls)
	fmt.Printf("LEN calls: %d\n", m.lenCalls)

	if m.getCalls > 0 {
		avg := m.totalGetLatency / time.Duration(m.getCalls)
		fmt.Printf("Avg GET latency : %v\n", avg)
	}

	if m.setCalls > 0 {
		avg := m.totalSetLatency / time.Duration(m.setCalls)
		fmt.Printf("Avg SET latency : %v\n", avg)
	}
}
