"use client";

import * as React from "react";
import {
  AlertTriangle,
  Gauge,
  Mail,
  Play,
  RefreshCcw,
  Square,
  Workflow,
  Wrench,
} from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  type DemoScenario,
  type DemoStatus,
  fetchDemoScenarios,
  fetchDemoStatus,
  resetDemo,
  startScenario,
  stopScenario,
} from "@/lib/demo-control-room";
import { API_BASE } from "@/lib/analytics-dashboard";

const FALLBACK_GRAFANA_URL =
  "http://localhost:3000/d/analytics-observability/analytics-observability?orgId=1&refresh=5s&kiosk";

function formatTimestamp(value?: string): string {
  if (!value) {
    return "Waiting";
  }

  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    return "Waiting";
  }

  return parsed.toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

function bytesToMB(value: number): string {
  return `${(value / (1024 * 1024)).toFixed(1)} MB`;
}

export default function Page() {
  const [scenarios, setScenarios] = React.useState<DemoScenario[]>([]);
  const [status, setStatus] = React.useState<DemoStatus | null>(null);
  const [loading, setLoading] = React.useState(true);
  const [actionId, setActionId] = React.useState<string>("");
  const [error, setError] = React.useState<string>("");

  const load = React.useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const [nextScenarios, nextStatus] = await Promise.all([
        fetchDemoScenarios(),
        fetchDemoStatus(),
      ]);
      setScenarios(nextScenarios);
      setStatus(nextStatus);
    } catch (loadError) {
      setError(loadError instanceof Error ? loadError.message : "Failed to load demo data");
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  React.useEffect(() => {
    const source = new EventSource(`${API_BASE}/demo/stream`);

    source.addEventListener("status", (event) => {
      try {
        const payload = JSON.parse((event as MessageEvent).data) as DemoStatus;
        setStatus({
          ...payload,
          active_scenarios: payload.active_scenarios ?? [],
          events: payload.events ?? [],
        });
      } catch (parseError) {
        console.error("Failed to parse demo stream payload", parseError);
      }
    });

    source.onerror = () => {
      source.close();
    };

    return () => {
      source.close();
    };
  }, []);

  const currentScenario = status?.current_scenario;
  const grafanaUrl = status?.grafana_embed_url || FALLBACK_GRAFANA_URL;
  const activeScenarios = status?.active_scenarios ?? [];
  const events = status?.events ?? [];

  const runAction = React.useCallback(
    async (action: () => Promise<DemoStatus>, id: string) => {
      setActionId(id);
      setError("");
      try {
        const nextStatus = await action();
        setStatus(nextStatus);
      } catch (actionError) {
        setError(actionError instanceof Error ? actionError.message : "Action failed");
      } finally {
        setActionId("");
      }
    },
    [],
  );

  const presenterHints = currentScenario?.hints ?? [
    "Start with baseline load to establish a healthy system.",
    "Then trigger a fault and let Grafana tell the story.",
    "Close with recovery so the interviewer sees operational control.",
  ];

  return (
    <div className="@container/main flex flex-col gap-6">
      <div className="grid gap-4 lg:grid-cols-[1.25fr_0.75fr]">
        <Card className="overflow-hidden border-none bg-linear-to-br from-primary/12 via-card to-card shadow-xs">
          <CardHeader className="gap-3">
            <div className="flex items-center gap-2">
              <Badge variant="outline">
                <Gauge className="size-3" />
                Control Room
              </Badge>
              <Badge variant={status?.runner.active ? "default" : "secondary"}>
                {status?.runner.active ? "Runner live" : "Runner idle"}
              </Badge>
            </div>
            <CardTitle className="text-3xl">Predictive Observability Demo</CardTitle>
            <CardDescription className="max-w-2xl text-sm">
              Trigger realistic failure scenarios, watch Grafana respond on the same
              screen, and use the hints below to narrate what the metrics are
              predicting before the system fully breaks.
            </CardDescription>
          </CardHeader>
          <CardFooter className="flex flex-wrap gap-2">
            <Button size="sm" variant="outline" onClick={load} disabled={loading || Boolean(actionId)}>
              <RefreshCcw className="size-4" />
              Refresh status
            </Button>
            <Button
              size="sm"
              variant="destructive"
              onClick={() => runAction(() => resetDemo(), "reset")}
              disabled={Boolean(actionId)}
            >
              <Wrench className="size-4" />
              Reset demo
            </Button>
          </CardFooter>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Presenter Notes</CardTitle>
            <CardDescription>Talk tracks for the scenario currently on screen.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3 text-sm">
            {presenterHints.map((hint) => (
              <div key={hint} className="rounded-lg border bg-muted/50 px-3 py-2">
                {hint}
              </div>
            ))}
          </CardContent>
        </Card>
      </div>

      {error ? (
        <div className="rounded-xl border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {error}
        </div>
      ) : null}

      <div className="grid gap-4 @4xl/main:grid-cols-4">
        <StatusCard
          title="Current Scenario"
          value={currentScenario?.name ?? "Idle"}
          detail={`Phase: ${status?.phase ?? "idle"}`}
          icon={<Workflow className="size-4" />}
        />
        <StatusCard
          title="Runner"
          value={status?.runner.active ? status.runner.preset : "Stopped"}
          detail={
            status?.runner.active
              ? `${status.runner.workers} workers • ~${status.runner.approx_rps.toFixed(0)} RPS`
              : "No synthetic load right now"
          }
          icon={<Play className="size-4" />}
        />
        <StatusCard
          title="Workers"
          value={`${status?.workers.aggregator.running ?? 0} agg / ${status?.workers.indexer.running ?? 0} idx`}
          detail={
            status?.workers.aggregator.paused
              ? "Aggregators paused for scenario pressure"
              : "Workers processing normally"
          }
          icon={<Wrench className="size-4" />}
        />
        <StatusCard
          title="Faults"
          value={status?.faults.memory_leak_active ? "Memory leak active" : "No retained leak"}
          detail={
            status
              ? `${bytesToMB(status.faults.memory_leak_bytes)} retained • Indexer fault ${
                  status.faults.config.indexer_force_error ? "on" : "off"
                }`
              : "Waiting for status"
          }
          icon={<AlertTriangle className="size-4" />}
        />
      </div>

      <div className="grid gap-4 xl:grid-cols-[1.15fr_0.85fr]">
        <div className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Scenario Triggers</CardTitle>
              <CardDescription>
                Fixed presets keep the interview demo consistent and repeatable.
              </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-4 md:grid-cols-2">
              {scenarios.map((scenario) => {
                const isActive = activeScenarios.includes(scenario.id);
                const isBusy = actionId === scenario.id;
                const watchMetrics = scenario.watch_metrics ?? [];
                return (
                  <Card
                    key={scenario.id}
                    className="border bg-linear-to-br from-card via-card to-primary/5 py-5"
                  >
                    <CardHeader className="gap-3 px-5">
                      <div className="flex items-center justify-between gap-2">
                        <CardTitle className="text-lg">{scenario.name}</CardTitle>
                        <Badge variant={isActive ? "default" : "outline"}>
                          {isActive ? "Live" : "Ready"}
                        </Badge>
                      </div>
                      <CardDescription>{scenario.description}</CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-3 px-5">
                      <div className="flex flex-wrap gap-2">
                        {watchMetrics.map((metric) => (
                          <Badge key={metric} variant="secondary">
                            {metric}
                          </Badge>
                        ))}
                      </div>
                    </CardContent>
                    <CardFooter className="justify-between gap-2 px-5">
                      <Button
                        size="sm"
                        onClick={() => runAction(() => startScenario(scenario.id), scenario.id)}
                        disabled={Boolean(actionId)}
                      >
                        <Play className="size-4" />
                        {isBusy ? "Starting..." : "Start"}
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => runAction(() => stopScenario(scenario.id), scenario.id)}
                        disabled={Boolean(actionId) || !isActive}
                      >
                        <Square className="size-4" />
                        Stop
                      </Button>
                    </CardFooter>
                  </Card>
                );
              })}
            </CardContent>
          </Card>

          <div className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Live Demo Log</CardTitle>
                <CardDescription>
                  Scenario transitions and runner notes for your narration.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-3">
                {events.length ? (
                  events.map((event) => (
                    <div
                      key={`${event.timestamp}-${event.message}`}
                      className="rounded-lg border bg-card px-3 py-3"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <Badge variant="outline">{event.scenario_id || "system"}</Badge>
                        <span className="text-xs text-muted-foreground">
                          {formatTimestamp(event.timestamp)}
                        </span>
                      </div>
                      <p className="mt-2 text-sm">{event.message}</p>
                    </div>
                  ))
                ) : (
                  <p className="text-sm text-muted-foreground">
                    No scenario activity yet.
                  </p>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">What To Watch</CardTitle>
                <CardDescription>
                  Explain these signals while the charts are moving.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-3 text-sm">
                <div className="rounded-lg border bg-muted/40 px-3 py-3">
                  <div className="font-medium">Predictive view</div>
                  <p className="mt-1 text-muted-foreground">
                    Focus on backlog forecast and heap forecast panels before the
                    system fully degrades.
                  </p>
                </div>
                <div className="rounded-lg border bg-muted/40 px-3 py-3">
                  <div className="font-medium">Normal observability</div>
                  <p className="mt-1 text-muted-foreground">
                    Tie worker health, errors, and p95 latency back to the scenario
                    you just triggered.
                  </p>
                </div>
                <div className="rounded-lg border bg-muted/40 px-3 py-3">
                  <div className="flex items-center gap-2 font-medium">
                    <Mail className="size-4" />
                    Email alert story
                  </div>
                  <p className="mt-1 text-muted-foreground">
                    The stack is provisioned for Grafana alert emails through Resend
                    once you provide SMTP credentials.
                  </p>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>

        <Card className="min-h-[880px] overflow-hidden">
          <CardHeader>
            <CardTitle className="text-base">Embedded Grafana</CardTitle>
            <CardDescription>
              The same observability screen you will show the interviewer.
            </CardDescription>
          </CardHeader>
          <CardContent className="h-[780px] px-3 pb-3">
            <iframe
              title="Grafana analytics observability dashboard"
              src={grafanaUrl}
              className="h-full w-full rounded-xl border bg-background"
            />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function StatusCard({
  title,
  value,
  detail,
  icon,
}: {
  title: string;
  value: string;
  detail: string;
  icon: React.ReactNode;
}) {
  return (
    <Card className="@container/card bg-linear-to-t from-primary/5 to-card shadow-xs">
      <CardHeader className="gap-2">
        <div className="flex items-center justify-between gap-2">
          <CardDescription>{title}</CardDescription>
          <Badge variant="outline">{icon}</Badge>
        </div>
        <CardTitle className="text-xl @[250px]/card:text-2xl">{value}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-sm text-muted-foreground">{detail}</p>
      </CardContent>
    </Card>
  );
}
