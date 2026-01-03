package middleware

import (
	"net/http"
	"sync/atomic"
)

type serverMetrics struct {
	fileserverHits atomic.Int32
}

type ServerMetrics interface {
	MetricsInc(next http.Handler) http.Handler
	GetCount() int32
	ResetCount()
}

func NewServerMetrics() ServerMetrics {
	return &serverMetrics{}
}

func (m *serverMetrics) MetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (m *serverMetrics) GetCount() int32 {
	return m.fileserverHits.Load()
}

func (m *serverMetrics) ResetCount() {
	m.fileserverHits.Store(0)
}
