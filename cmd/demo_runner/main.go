package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type runnerStatus struct {
	Active      bool      `json:"active"`
	Preset      string    `json:"preset"`
	TargetURL   string    `json:"target_url"`
	Workers     int       `json:"workers"`
	DelayMS     int       `json:"delay_ms"`
	ApproxRPS   float64   `json:"approx_rps"`
	Requests    uint64    `json:"requests"`
	Errors      uint64    `json:"errors"`
	StartedAt   time.Time `json:"started_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	LastMessage string    `json:"last_message"`
}

type startRequest struct {
	Preset string `json:"preset"`
}

type loadPreset struct {
	Name   string
	Phases []phase
}

type phase struct {
	Workers  int
	DelayMS  int
	Duration time.Duration
}

type manager struct {
	targetURL string
	client    *http.Client

	mu      sync.Mutex
	cancel  context.CancelFunc
	status  runnerStatus
	request uint64
	errors  uint64
}

type eventPayload struct {
	UserID    string    `json:"user_id"`
	Action    string    `json:"action"`
	Element   string    `json:"element"`
	Duration  float64   `json:"duration"`
	Timestamp time.Time `json:"timestamp"`
}

var presets = map[string]loadPreset{
	"moderate": {
		Name: "moderate",
		Phases: []phase{
			{Workers: 12, DelayMS: 40, Duration: 0},
		},
	},
	"slow_leak": {
		Name: "slow_leak",
		Phases: []phase{
			{Workers: 2, DelayMS: 100, Duration: 0},
		},
	},
	"high": {
		Name: "high",
		Phases: []phase{
			{Workers: 80, DelayMS: 2, Duration: 0},
		},
	},
	"very_high": {
		Name: "very_high",
		Phases: []phase{
			{Workers: 180, DelayMS: 0, Duration: 0},
		},
	},
	"ramp_high": {
		Name: "ramp_high",
		Phases: []phase{
			{Workers: 20, DelayMS: 40, Duration: 30 * time.Second},
			{Workers: 60, DelayMS: 10, Duration: 30 * time.Second},
			{Workers: 120, DelayMS: 2, Duration: 30 * time.Second},
			{Workers: 200, DelayMS: 0, Duration: 0},
		},
	},
}

func main() {
	targetURL := os.Getenv("RUNNER_TARGET_URL")
	if targetURL == "" {
		targetURL = "http://localhost:8080/event"
	}

	port := os.Getenv("RUNNER_PORT")
	if port == "" {
		port = "8090"
	}

	mgr := &manager{
		targetURL: targetURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        512,
				MaxIdleConnsPerHost: 512,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		status: runnerStatus{
			TargetURL: targetURL,
			UpdatedAt: time.Now(),
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/status", mgr.handleStatus)
	mux.HandleFunc("/start", mgr.handleStart)
	mux.HandleFunc("/stop", mgr.handleStop)
	mux.HandleFunc("/health", mgr.handleHealth)

	log.Printf("Demo runner listening on :%s targeting %s", port, targetURL)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("demo runner failed: %v", err)
	}
}

func (m *manager) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (m *manager) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, m.snapshot())
}

func (m *manager) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req startRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	preset, ok := presets[req.Preset]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown preset"})
		return
	}

	m.start(preset)
	writeJSON(w, http.StatusOK, m.snapshot())
}

func (m *manager) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	m.stop("stopped by request")
	writeJSON(w, http.StatusOK, m.snapshot())
}

func (m *manager) start(preset loadPreset) {
	m.stop("replaced by new preset")

	m.mu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.status = runnerStatus{
		Active:      true,
		Preset:      preset.Name,
		TargetURL:   m.targetURL,
		StartedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		LastMessage: "runner active",
	}
	atomic.StoreUint64(&m.request, 0)
	atomic.StoreUint64(&m.errors, 0)
	m.mu.Unlock()

	go m.runPreset(ctx, preset)
}

func (m *manager) stop(message string) {
	m.mu.Lock()
	cancel := m.cancel
	m.cancel = nil
	status := m.status
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.Active = false
	m.status.LastMessage = message
	m.status.Workers = 0
	m.status.DelayMS = 0
	m.status.ApproxRPS = 0
	m.status.Requests = atomic.LoadUint64(&m.request)
	m.status.Errors = atomic.LoadUint64(&m.errors)
	m.status.UpdatedAt = time.Now()
	if !status.StartedAt.IsZero() {
		m.status.StartedAt = status.StartedAt
	}
}

func (m *manager) runPreset(ctx context.Context, preset loadPreset) {
	for _, step := range preset.Phases {
		m.applyPhase(step)

		phaseCtx, phaseCancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		for workerID := 0; workerID < step.Workers; workerID++ {
			wg.Add(1)
			go func(seedOffset int) {
				defer wg.Done()
				random := rand.New(rand.NewSource(time.Now().UnixNano() + int64(seedOffset)))
				for {
					select {
					case <-phaseCtx.Done():
						return
					default:
						if err := m.sendEvent(random); err != nil {
							atomic.AddUint64(&m.errors, 1)
						} else {
							atomic.AddUint64(&m.request, 1)
						}

						if step.DelayMS > 0 {
							timer := time.NewTimer(time.Duration(step.DelayMS) * time.Millisecond)
							select {
							case <-phaseCtx.Done():
								timer.Stop()
								return
							case <-timer.C:
							}
						}
					}
				}
			}(workerID + step.Workers*1000)
		}

		if step.Duration > 0 {
			timer := time.NewTimer(step.Duration)
			select {
			case <-ctx.Done():
				timer.Stop()
				phaseCancel()
				wg.Wait()
				return
			case <-timer.C:
			}
		} else {
			<-ctx.Done()
			phaseCancel()
			wg.Wait()
			return
		}

		phaseCancel()
		wg.Wait()
	}
}

func (m *manager) applyPhase(step phase) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.status.Workers = step.Workers
	m.status.DelayMS = step.DelayMS
	m.status.ApproxRPS = approximateRPS(step.Workers, step.DelayMS)
	m.status.LastMessage = "phase updated"
	m.status.UpdatedAt = time.Now()
}

func (m *manager) sendEvent(random *rand.Rand) error {
	payload := eventPayload{
		UserID:    randomUser(random),
		Action:    randomAction(random),
		Element:   randomElement(random),
		Duration:  random.Float64() * 500,
		Timestamp: time.Now().UTC(),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := m.client.Post(m.targetURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	return nil
}

func (m *manager) snapshot() runnerStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.status.Requests = atomic.LoadUint64(&m.request)
	m.status.Errors = atomic.LoadUint64(&m.errors)
	m.status.UpdatedAt = time.Now()
	return m.status
}

func approximateRPS(workers, delayMS int) float64 {
	if workers <= 0 {
		return 0
	}
	if delayMS <= 0 {
		return float64(workers) * 8
	}
	return float64(workers) * (1000 / float64(delayMS))
}

func randomUser(random *rand.Rand) string {
	return fmt.Sprintf("demo_user_%03d", random.Intn(500))
}

func randomAction(random *rand.Rand) string {
	actions := []string{"click", "scroll", "hover", "submit", "navigate", "focus"}
	return actions[random.Intn(len(actions))]
}

func randomElement(random *rand.Rand) string {
	elements := []string{"signup_button", "pricing_link", "hero_banner", "cta_modal", "sidebar_nav", "search_box"}
	return elements[random.Intn(len(elements))]
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
