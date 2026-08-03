"use client";

import { API_BASE } from "@/lib/analytics-dashboard";

export interface DemoScenario {
  id: string;
  name: string;
  description: string;
  watch_metrics: string[];
  hints: string[];
}

export interface DemoFaultStatus {
  config: {
    ingest_fixed_delay_ms: number;
    ingest_jitter_ms: number;
    ingest_error_rate: number;
    memory_leak_mb_per_sec: number;
    memory_leak_max_mb: number;
    indexer_force_error: boolean;
  };
  memory_leak_active: boolean;
  memory_leak_bytes: number;
  updated_at: string;
}

export interface WorkerTypeStatus {
  default_desired: number;
  desired: number;
  running: number;
  paused: boolean;
}

export interface DemoStatus {
  active_scenarios: string[] | null;
  current_scenario?: DemoScenario;
  phase: string;
  runner: {
    active: boolean;
    preset: string;
    target_url: string;
    workers: number;
    delay_ms: number;
    approx_rps: number;
    requests: number;
    errors: number;
    started_at?: string;
    updated_at?: string;
    last_message?: string;
  };
  workers: {
    aggregator: WorkerTypeStatus;
    indexer: WorkerTypeStatus;
  };
  faults: DemoFaultStatus;
  events:
    | Array<{
        timestamp: string;
        scenario_id: string;
        level: string;
        message: string;
      }>
    | null;
  grafana_embed_url: string;
  updated_at: string;
}

export async function fetchDemoScenarios(): Promise<DemoScenario[]> {
  const response = await fetch(`${API_BASE}/demo/scenarios`, { cache: "no-store" });
  if (!response.ok) {
    throw new Error("Failed to load demo scenarios");
  }

  const payload = await response.json();
  return payload.scenarios ?? [];
}

export async function fetchDemoStatus(): Promise<DemoStatus> {
  const response = await fetch(`${API_BASE}/demo/status`, { cache: "no-store" });
  if (!response.ok) {
    throw new Error("Failed to load demo status");
  }

  const payload = (await response.json()) as DemoStatus;
  return {
    ...payload,
    active_scenarios: payload.active_scenarios ?? [],
    events: payload.events ?? [],
  };
}

export async function startScenario(id: string): Promise<DemoStatus> {
  const response = await fetch(`${API_BASE}/demo/scenarios/${id}/start`, {
    method: "POST",
  });
  if (!response.ok) {
    throw new Error(`Failed to start ${id}`);
  }

  const payload = await response.json();
  return payload.details;
}

export async function stopScenario(id: string): Promise<DemoStatus> {
  const response = await fetch(`${API_BASE}/demo/scenarios/${id}/stop`, {
    method: "POST",
  });
  if (!response.ok) {
    throw new Error(`Failed to stop ${id}`);
  }

  const payload = await response.json();
  return payload.details;
}

export async function resetDemo(): Promise<DemoStatus> {
  const response = await fetch(`${API_BASE}/demo/reset`, {
    method: "POST",
  });
  if (!response.ok) {
    throw new Error("Failed to reset demo");
  }

  const payload = await response.json();
  return payload.details;
}
