package demo

import (
	"analytics-backend/metrics"
	"context"
	"errors"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

var ErrInjectedIngestFailure = errors.New("demo injected ingest failure")

type FaultConfig struct {
	IngestFixedDelayMS int     `json:"ingest_fixed_delay_ms"`
	IngestJitterMS     int     `json:"ingest_jitter_ms"`
	IngestErrorRate    float64 `json:"ingest_error_rate"`
	MemoryLeakMBPerSec int     `json:"memory_leak_mb_per_sec"`
	MemoryLeakMaxMB    int     `json:"memory_leak_max_mb"`
	IndexerForceError  bool    `json:"indexer_force_error"`
}

type Status struct {
	Config           FaultConfig `json:"config"`
	MemoryLeakActive bool        `json:"memory_leak_active"`
	MemoryLeakBytes  int64       `json:"memory_leak_bytes"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

type manager struct {
	mu               sync.RWMutex
	config           FaultConfig
	memoryLeakActive bool
	memoryLeakBytes  int64
	memoryChunks     [][]byte
	stopMemoryLeak   chan struct{}
	updatedAt        time.Time
}

var state = &manager{
	updatedAt: time.Now(),
}

func Configure(cfg FaultConfig) Status {
	state.mu.Lock()
	defer state.mu.Unlock()

	if cfg.IngestErrorRate < 0 {
		cfg.IngestErrorRate = 0
	}
	if cfg.IngestErrorRate > 1 {
		cfg.IngestErrorRate = 1
	}
	if cfg.IngestFixedDelayMS < 0 {
		cfg.IngestFixedDelayMS = 0
	}
	if cfg.IngestJitterMS < 0 {
		cfg.IngestJitterMS = 0
	}
	if cfg.MemoryLeakMBPerSec < 0 {
		cfg.MemoryLeakMBPerSec = 0
	}
	if cfg.MemoryLeakMaxMB < 0 {
		cfg.MemoryLeakMaxMB = 0
	}

	state.config = cfg
	state.updatedAt = time.Now()

	metrics.DemoFaultConfig.WithLabelValues("ingest_fixed_delay_seconds").Set(float64(cfg.IngestFixedDelayMS) / 1000)
	metrics.DemoFaultConfig.WithLabelValues("ingest_jitter_seconds").Set(float64(cfg.IngestJitterMS) / 1000)
	metrics.DemoFaultConfig.WithLabelValues("ingest_error_rate").Set(cfg.IngestErrorRate)
	metrics.DemoFaultConfig.WithLabelValues("memory_leak_bytes_per_second").Set(float64(cfg.MemoryLeakMBPerSec << 20))
	metrics.DemoFaultConfig.WithLabelValues("memory_leak_max_bytes").Set(float64(cfg.MemoryLeakMaxMB << 20))
	if cfg.IndexerForceError {
		metrics.DemoFaultConfig.WithLabelValues("indexer_force_error").Set(1)
	} else {
		metrics.DemoFaultConfig.WithLabelValues("indexer_force_error").Set(0)
	}

	state.restartMemoryLeakLocked()
	return state.snapshotLocked()
}

func Reset() Status {
	state.mu.Lock()
	defer state.mu.Unlock()

	state.stopMemoryLeakLocked()
	state.config = FaultConfig{}
	state.memoryChunks = nil
	state.memoryLeakBytes = 0
	state.updatedAt = time.Now()

	metrics.DemoFaultConfig.Reset()
	metrics.DemoMemoryLeakActive.Set(0)
	metrics.DemoMemoryLeakBytes.Set(0)

	runtime.GC()
	return state.snapshotLocked()
}

func CurrentStatus() Status {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.snapshotLocked()
}

func ApplyIngestFault(ctx context.Context) error {
	cfg := CurrentStatus().Config

	delay := time.Duration(cfg.IngestFixedDelayMS) * time.Millisecond
	if cfg.IngestJitterMS > 0 {
		delay += time.Duration(rand.Intn(cfg.IngestJitterMS+1)) * time.Millisecond
	}

	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			metrics.DemoFaultTriggers.WithLabelValues("ingest_delay").Inc()
		}
	}

	if cfg.IngestErrorRate > 0 && rand.Float64() < cfg.IngestErrorRate {
		metrics.DemoFaultTriggers.WithLabelValues("ingest_error").Inc()
		return ErrInjectedIngestFailure
	}

	return nil
}

func BeforeIndexBatch() error {
	if CurrentStatus().Config.IndexerForceError {
		metrics.DemoFaultTriggers.WithLabelValues("indexer_error").Inc()
		return errors.New("demo injected indexer failure")
	}
	return nil
}

func (m *manager) snapshotLocked() Status {
	return Status{
		Config:           m.config,
		MemoryLeakActive: m.memoryLeakActive,
		MemoryLeakBytes:  m.memoryLeakBytes,
		UpdatedAt:        m.updatedAt,
	}
}

func (m *manager) restartMemoryLeakLocked() {
	m.stopMemoryLeakLocked()

	if m.config.MemoryLeakMBPerSec <= 0 {
		metrics.DemoMemoryLeakActive.Set(0)
		return
	}

	stop := make(chan struct{})
	m.stopMemoryLeak = stop
	m.memoryLeakActive = true
	metrics.DemoMemoryLeakActive.Set(1)

	rateBytes := int64(m.config.MemoryLeakMBPerSec) << 20
	maxBytes := int64(m.config.MemoryLeakMaxMB) << 20

	go func(stopCh <-chan struct{}) {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				state.allocateMemory(rateBytes, maxBytes)
			}
		}
	}(stop)
}

func (m *manager) stopMemoryLeakLocked() {
	if m.stopMemoryLeak != nil {
		close(m.stopMemoryLeak)
		m.stopMemoryLeak = nil
	}
	m.memoryLeakActive = false
	metrics.DemoMemoryLeakActive.Set(0)
}

func (m *manager) allocateMemory(rateBytes, maxBytes int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.memoryLeakActive || rateBytes <= 0 {
		return
	}

	if maxBytes > 0 && m.memoryLeakBytes >= maxBytes {
		return
	}

	if maxBytes > 0 && m.memoryLeakBytes+rateBytes > maxBytes {
		rateBytes = maxBytes - m.memoryLeakBytes
	}

	if rateBytes <= 0 {
		return
	}

	chunk := make([]byte, rateBytes)
	for i := 0; i < len(chunk); i += 4096 {
		chunk[i] = 1
	}

	m.memoryChunks = append(m.memoryChunks, chunk)
	m.memoryLeakBytes += rateBytes
	m.updatedAt = time.Now()
	metrics.DemoMemoryLeakBytes.Set(float64(m.memoryLeakBytes))
}
