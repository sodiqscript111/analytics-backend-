package demo

import (
	"analytics-backend/config"
	"sync"
)

var (
	orchestratorMu sync.RWMutex
	orchestrator   *Orchestrator
)

func Init(cfg config.DemoConfig, supervisor *WorkerSupervisor) *Orchestrator {
	instance := NewOrchestrator(cfg, supervisor)

	orchestratorMu.Lock()
	defer orchestratorMu.Unlock()
	orchestrator = instance
	return instance
}

func GetOrchestrator() *Orchestrator {
	orchestratorMu.RLock()
	defer orchestratorMu.RUnlock()
	return orchestrator
}
