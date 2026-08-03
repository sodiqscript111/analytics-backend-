package demo

import (
	"analytics-backend/config"
	"analytics-backend/metrics"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrScenarioNotFound = errors.New("demo scenario not found")

type Scenario struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	WatchMetrics []string `json:"watch_metrics"`
	Hints        []string `json:"hints"`
}

type EventLogEntry struct {
	Timestamp  time.Time `json:"timestamp"`
	ScenarioID string    `json:"scenario_id"`
	Level      string    `json:"level"`
	Message    string    `json:"message"`
}

type ControlRoomStatus struct {
	ActiveScenarios []string        `json:"active_scenarios"`
	CurrentScenario *Scenario       `json:"current_scenario,omitempty"`
	Phase           string          `json:"phase"`
	Runner          RunnerStatus    `json:"runner"`
	Workers         WorkerSnapshot  `json:"workers"`
	Faults          Status          `json:"faults"`
	Events          []EventLogEntry `json:"events"`
	GrafanaEmbedURL string          `json:"grafana_embed_url"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type Orchestrator struct {
	cfg        config.DemoConfig
	supervisor *WorkerSupervisor
	runner     *RunnerClient

	mu              sync.RWMutex
	currentScenario string
	currentPhase    string
	events          []EventLogEntry
}

func NewOrchestrator(cfg config.DemoConfig, supervisor *WorkerSupervisor) *Orchestrator {
	orchestrator := &Orchestrator{
		cfg:        cfg,
		supervisor: supervisor,
		runner:     NewRunnerClient(cfg.RunnerBaseURL),
	}

	orchestrator.setPhase("", "idle")
	return orchestrator
}

func DemoScenarios() []Scenario {
	return []Scenario{
		{
			ID:           "baseline-load",
			Name:         "Baseline Load",
			Description:  "Steady traffic with no injected faults so the dashboard stays healthy.",
			WatchMetrics: []string{"analytics_events_received_total", "analytics_events_processed_total", "analytics_stream_backlog"},
			Hints:        []string{"Show the healthy baseline first.", "No alerts should fire here."},
		},
		{
			ID:           "ingest-overload",
			Name:         "Ingest Overload",
			Description:  "Ramped traffic to push POST /event past comfortable throughput.",
			WatchMetrics: []string{"analytics_http_request_duration_seconds", "analytics_events_received_total", "analytics_events_processed_total"},
			Hints:        []string{"Watch received outpace processed.", "Latency should start to climb before total failure."},
		},
		{
			ID:           "queue-buildup",
			Name:         "Queue Buildup",
			Description:  "High ingest with paused indexers so the indexing queue keeps growing and the forecast stays honest.",
			WatchMetrics: []string{"analytics_stream_backlog", "analytics_events_processed_total", "analytics_search_events_indexed_total"},
			Hints:        []string{"Watch the events:index backlog specifically.", "First the forecast should warn, then the actual backlog threshold should trip."},
		},
		{
			ID:           "worker-failure",
			Name:         "Worker Failure",
			Description:  "Reduce aggregator capacity so worker health drops and the queue starts to feel it.",
			WatchMetrics: []string{"analytics_active_workers", "analytics_stream_backlog", "analytics_events_failed_total"},
			Hints:        []string{"Point out the drop in active workers.", "Then show the secondary impact on backlog."},
		},
		{
			ID:           "indexer-failure",
			Name:         "Indexer Failure",
			Description:  "Force indexing failures while traffic keeps flowing so search observability lights up.",
			WatchMetrics: []string{"analytics_search_index_failures_total", "analytics_search_events_indexed_total", "analytics_active_workers"},
			Hints:        []string{"Watch indexing failures spike.", "Search lag should separate from core ingestion health."},
		},
		{
			ID:           "memory-leak",
			Name:         "Memory Leak",
			Description:  "Controlled heap retention growth to trigger predictive memory alerts and pprof evidence.",
			WatchMetrics: []string{"go_memstats_heap_alloc_bytes", "analytics_demo_memory_leak_bytes", "analytics_demo_fault_config"},
			Hints:        []string{"Watch current heap against projected heap.", "Use pprof heap to prove the leak signal is real."},
		},
		{
			ID:           "recovery",
			Name:         "Recovery",
			Description:  "Clear all demo faults, restore workers, and keep moderate traffic to show the system recovering.",
			WatchMetrics: []string{"analytics_stream_backlog", "analytics_active_workers", "analytics_demo_scenario_active"},
			Hints:        []string{"Show backlog draining.", "This closes the story with operational control."},
		},
	}
}

func (o *Orchestrator) Scenarios() []Scenario {
	return DemoScenarios()
}

func (o *Orchestrator) Start(ctx context.Context, id string) (ControlRoomStatus, error) {
	scenario, ok := findScenario(id)
	if !ok {
		status, statusErr := o.Status(ctx)
		if statusErr != nil {
			return ControlRoomStatus{}, errors.Join(ErrScenarioNotFound, statusErr)
		}
		return status, ErrScenarioNotFound
	}

	o.mu.RLock()
	currentScenario := o.currentScenario
	currentPhase := o.currentPhase
	o.mu.RUnlock()

	if currentScenario == id && currentPhase == "running" {
		return o.Status(ctx)
	}

	if err := o.prepareBaseState(ctx); err != nil {
		o.log(id, "error", fmt.Sprintf("failed to prepare base state: %v", err))
		status, statusErr := o.Status(ctx)
		return status, errors.Join(err, statusErr)
	}

	var runnerErr error
	switch id {
	case "baseline-load":
		runnerErr = o.startRunnerPreset(ctx, "moderate")
	case "ingest-overload":
		runnerErr = o.startRunnerPreset(ctx, "ramp_high")
	case "queue-buildup":
		runnerErr = o.startRunnerPreset(ctx, "slow_leak")
		o.supervisor.PauseType(WorkerTypeIndexer)
	case "worker-failure":
		runnerErr = o.startRunnerPreset(ctx, "high")
		snapshot := o.supervisor.Snapshot()
		target := snapshot.Aggregator.DefaultDesired - 1
		if target < 0 {
			target = 0
		}
		o.supervisor.SetDesiredCount(WorkerTypeAggregator, target)
	case "indexer-failure":
		runnerErr = o.startRunnerPreset(ctx, "high")
		Configure(FaultConfig{IndexerForceError: true})
	case "memory-leak":
		runnerErr = o.startRunnerPreset(ctx, "moderate")
		Configure(FaultConfig{
			MemoryLeakMBPerSec: 16,
			MemoryLeakMaxMB:    512,
		})
	case "recovery":
		runnerErr = o.startRunnerPreset(ctx, "moderate")
	}

	if runnerErr != nil {
		o.log(id, "error", fmt.Sprintf("runner failed to start preset: %v", runnerErr))
		status, statusErr := o.Status(ctx)
		return status, errors.Join(runnerErr, statusErr)
	}

	o.setPhase(id, "running")
	o.log(id, "info", scenario.Description)
	metrics.DemoScenarioTransitions.WithLabelValues(id, "start").Inc()
	return o.Status(ctx)
}

func (o *Orchestrator) Stop(ctx context.Context, id string) (ControlRoomStatus, error) {
	scenario, ok := findScenario(id)
	if !ok {
		status, statusErr := o.Status(ctx)
		if statusErr != nil {
			return ControlRoomStatus{}, errors.Join(ErrScenarioNotFound, statusErr)
		}
		return status, ErrScenarioNotFound
	}

	o.mu.RLock()
	currentScenario := o.currentScenario
	o.mu.RUnlock()
	if currentScenario != id {
		return o.Status(ctx)
	}

	if err := o.prepareBaseState(ctx); err != nil {
		o.log(id, "error", fmt.Sprintf("failed to stop scenario cleanly: %v", err))
		status, statusErr := o.Status(ctx)
		return status, errors.Join(err, statusErr)
	}

	o.setPhase("", "idle")
	o.log(id, "info", fmt.Sprintf("Stopped %s", scenario.Name))
	metrics.DemoScenarioTransitions.WithLabelValues(id, "stop").Inc()
	return o.Status(ctx)
}

func (o *Orchestrator) Reset(ctx context.Context) (ControlRoomStatus, error) {
	if !o.cfg.AllowReset {
		status, statusErr := o.Status(ctx)
		if statusErr != nil {
			return ControlRoomStatus{}, statusErr
		}
		return status, nil
	}

	if err := o.prepareBaseState(ctx); err != nil {
		o.log("recovery", "error", fmt.Sprintf("reset failed: %v", err))
		status, statusErr := o.Status(ctx)
		return status, errors.Join(err, statusErr)
	}

	o.setPhase("", "idle")
	o.log("recovery", "info", "Demo state reset")
	metrics.DemoScenarioTransitions.WithLabelValues("recovery", "reset").Inc()
	return o.Status(ctx)
}

func (o *Orchestrator) Status(ctx context.Context) (ControlRoomStatus, error) {
	runnerStatus, err := o.runner.Status(ctx)
	if err != nil && o.runner.Enabled() {
		runnerStatus.LastMessage = err.Error()
	}

	metrics.DemoRunnerActive.Set(boolToFloat(runnerStatus.Active))
	metrics.DemoRunnerTargetRPS.Set(runnerStatus.ApproxRPS)

	o.mu.RLock()
	currentScenario := o.currentScenario
	currentPhase := o.currentPhase
	events := append([]EventLogEntry(nil), o.events...)
	o.mu.RUnlock()

	var active []string
	if currentScenario != "" {
		active = []string{currentScenario}
	}

	var current *Scenario
	if scenario, ok := findScenario(currentScenario); ok {
		current = &scenario
	}

	return ControlRoomStatus{
		ActiveScenarios: active,
		CurrentScenario: current,
		Phase:           currentPhase,
		Runner:          runnerStatus,
		Workers:         o.supervisor.Snapshot(),
		Faults:          CurrentStatus(),
		Events:          events,
		GrafanaEmbedURL: o.cfg.GrafanaEmbedURL,
		UpdatedAt:       time.Now(),
	}, nil
}

func (o *Orchestrator) prepareBaseState(ctx context.Context) error {
	Reset()
	o.supervisor.RestoreDefaults()
	if o.runner.Enabled() {
		if _, err := o.runner.Stop(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (o *Orchestrator) startRunnerPreset(ctx context.Context, preset string) error {
	if !o.runner.Enabled() {
		return nil
	}

	status, err := o.runner.Start(ctx, preset)
	if err != nil {
		return err
	}

	metrics.DemoRunnerActive.Set(boolToFloat(status.Active))
	metrics.DemoRunnerTargetRPS.Set(status.ApproxRPS)
	return nil
}

func (o *Orchestrator) setPhase(scenarioID, phase string) {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.currentScenario = scenarioID
	o.currentPhase = phase

	metrics.DemoLastTransitionUnix.Set(float64(time.Now().Unix()))

	for _, scenario := range DemoScenarios() {
		if scenario.ID == scenarioID && phase == "running" {
			metrics.DemoScenarioActive.WithLabelValues(scenario.ID).Set(1)
			metrics.DemoScenarioPhase.WithLabelValues(scenario.ID, phase).Set(1)
			continue
		}

		metrics.DemoScenarioActive.WithLabelValues(scenario.ID).Set(0)
		for _, possiblePhase := range []string{"idle", "running"} {
			value := 0.0
			if scenario.ID == scenarioID && phase == possiblePhase {
				value = 1
			}
			metrics.DemoScenarioPhase.WithLabelValues(scenario.ID, possiblePhase).Set(value)
		}
	}
}

func (o *Orchestrator) log(scenarioID, level, message string) {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.events = append([]EventLogEntry{{
		Timestamp:  time.Now(),
		ScenarioID: scenarioID,
		Level:      level,
		Message:    message,
	}}, o.events...)

	if len(o.events) > 20 {
		o.events = o.events[:20]
	}
}

func findScenario(id string) (Scenario, bool) {
	for _, scenario := range DemoScenarios() {
		if scenario.ID == id {
			return scenario, true
		}
	}

	return Scenario{}, false
}

func boolToFloat(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
