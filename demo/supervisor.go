package demo

import (
	"analytics-backend/metrics"
	"analytics-backend/worker"
	"context"
	"fmt"
	"sync"
)

const (
	WorkerTypeAggregator = "aggregator"
	WorkerTypeIndexer    = "indexer"
)

type WorkerTypeStatus struct {
	DefaultDesired int  `json:"default_desired"`
	Desired        int  `json:"desired"`
	Running        int  `json:"running"`
	Paused         bool `json:"paused"`
}

type WorkerSnapshot struct {
	Aggregator WorkerTypeStatus `json:"aggregator"`
	Indexer    WorkerTypeStatus `json:"indexer"`
}

type workerProcess struct {
	name    string
	control *worker.LoopControl
	cancel  context.CancelFunc
	done    chan struct{}
}

type workerTypeState struct {
	kind           string
	defaultDesired int
	desired        int
	paused         bool
	nextID         int
	processes      []*workerProcess
}

type WorkerSupervisor struct {
	mu     sync.Mutex
	states map[string]*workerTypeState
}

func NewWorkerSupervisor(defaultAggregators, defaultIndexers int) *WorkerSupervisor {
	supervisor := &WorkerSupervisor{
		states: map[string]*workerTypeState{
			WorkerTypeAggregator: {
				kind:           WorkerTypeAggregator,
				defaultDesired: defaultAggregators,
				desired:        defaultAggregators,
			},
			WorkerTypeIndexer: {
				kind:           WorkerTypeIndexer,
				defaultDesired: defaultIndexers,
				desired:        defaultIndexers,
			},
		},
	}

	metrics.DemoPausedWorkers.WithLabelValues(WorkerTypeAggregator).Set(0)
	metrics.DemoPausedWorkers.WithLabelValues(WorkerTypeIndexer).Set(0)
	return supervisor
}

func (s *WorkerSupervisor) StartDefaults() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.ensureDesiredLocked(WorkerTypeAggregator)
	s.ensureDesiredLocked(WorkerTypeIndexer)
}

func (s *WorkerSupervisor) RestoreDefaults() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, kind := range []string{WorkerTypeAggregator, WorkerTypeIndexer} {
		state := s.states[kind]
		state.paused = false
		state.desired = state.defaultDesired
		metrics.DemoPausedWorkers.WithLabelValues(kind).Set(0)
		for _, process := range state.processes {
			process.control.Resume()
		}
		s.ensureDesiredLocked(kind)
	}
}

func (s *WorkerSupervisor) PauseType(kind string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[kind]
	if !ok {
		return
	}

	state.paused = true
	metrics.DemoPausedWorkers.WithLabelValues(kind).Set(1)
	for _, process := range state.processes {
		process.control.Pause()
	}
}

func (s *WorkerSupervisor) ResumeType(kind string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[kind]
	if !ok {
		return
	}

	state.paused = false
	metrics.DemoPausedWorkers.WithLabelValues(kind).Set(0)
	for _, process := range state.processes {
		process.control.Resume()
	}
}

func (s *WorkerSupervisor) SetDesiredCount(kind string, count int) {
	if count < 0 {
		count = 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[kind]
	if !ok {
		return
	}

	state.desired = count
	s.ensureDesiredLocked(kind)
}

func (s *WorkerSupervisor) Snapshot() WorkerSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	return WorkerSnapshot{
		Aggregator: snapshotWorkerState(s.states[WorkerTypeAggregator]),
		Indexer:    snapshotWorkerState(s.states[WorkerTypeIndexer]),
	}
}

func snapshotWorkerState(state *workerTypeState) WorkerTypeStatus {
	if state == nil {
		return WorkerTypeStatus{}
	}
	return WorkerTypeStatus{
		DefaultDesired: state.defaultDesired,
		Desired:        state.desired,
		Running:        len(state.processes),
		Paused:         state.paused,
	}
}

func (s *WorkerSupervisor) ensureDesiredLocked(kind string) {
	state := s.states[kind]
	if state == nil {
		return
	}

	for len(state.processes) < state.desired {
		s.startWorkerLocked(state)
	}

	for len(state.processes) > state.desired {
		process := state.processes[len(state.processes)-1]
		process.cancel()
		state.processes = state.processes[:len(state.processes)-1]
	}
}

func (s *WorkerSupervisor) startWorkerLocked(state *workerTypeState) {
	state.nextID++
	name := fmt.Sprintf("%s-%d", state.kind, state.nextID)
	ctx, cancel := context.WithCancel(context.Background())
	control := worker.NewLoopControl()
	if state.paused {
		control.Pause()
	}

	process := &workerProcess{
		name:    name,
		control: control,
		cancel:  cancel,
		done:    make(chan struct{}),
	}
	state.processes = append(state.processes, process)

	go func(kind, workerName string, control *worker.LoopControl, done chan struct{}) {
		defer close(done)

		switch kind {
		case WorkerTypeAggregator:
			store := &worker.DefaultEventStore{Consumer: workerName}
			worker.StartAggregatorWorker(ctx, control, workerName, store)
		case WorkerTypeIndexer:
			store := &worker.DefaultIndexStore{Consumer: workerName}
			worker.StartSearchIndexerWorker(ctx, control, workerName, store, BeforeIndexBatch)
		}
	}(state.kind, name, control, process.done)

	go s.cleanupProcess(state.kind, process.name, process.done)
}

func (s *WorkerSupervisor) cleanupProcess(kind, name string, done <-chan struct{}) {
	<-done

	s.mu.Lock()
	defer s.mu.Unlock()

	state := s.states[kind]
	if state == nil {
		return
	}

	for index, process := range state.processes {
		if process.name == name {
			state.processes = append(state.processes[:index], state.processes[index+1:]...)
			break
		}
	}

	if len(state.processes) < state.desired {
		s.ensureDesiredLocked(kind)
	}
}
