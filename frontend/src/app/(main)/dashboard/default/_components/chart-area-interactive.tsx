"use client";

import * as React from "react";
import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts";

import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@/components/ui/chart";
import { Brackets } from "@/components/ui/brackets";
import type { AnalyticsData, EventItem } from "@/lib/analytics-dashboard";

const chartConfig = {
  count: {
    label: "Event Count",
    color: "var(--chart-1)",
  },
} satisfies ChartConfig;

interface ChartAreaInteractiveProps {
  analytics: AnalyticsData | null;
  recentFeed: EventItem[];
}

export function ChartAreaInteractive({
  analytics,
  recentFeed,
}: ChartAreaInteractiveProps) {
  const chartData = React.useMemo(() => {
    if (!analytics?.action_counts) return [];
    return Object.entries(analytics.action_counts)
      .map(([action, count]) => ({
        action,
        count: Number(count),
      }))
      .sort((left, right) => right.count - left.count);
  }, [analytics]);

  const displayFeed = React.useMemo(() => recentFeed.slice(0, 5), [recentFeed]);

  return (
    <div className="grid grid-cols-1 gap-8 @3xl/main:grid-cols-5">
      <div className="group relative @3xl/main:col-span-3 border border-white/10 bg-black/20 p-4 transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="mb-6 space-y-2">
          <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Action Breakdown</h3>
          <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Event count per action</p>
        </div>
        <div className="w-full">
          <ChartContainer
            config={chartConfig}
            className="aspect-auto h-48 w-full"
          >
            <BarChart data={chartData} layout="vertical">
              <CartesianGrid horizontal={false} stroke="#1f2937" strokeDasharray="3 3" />
              <XAxis type="number" tickLine={false} axisLine={false} tick={{ fill: "#d1d5db", fontSize: 12, fontFamily: "monospace" }} />
              <YAxis
                dataKey="action"
                type="category"
                tickLine={false}
                axisLine={false}
                width={80}
                className="text-xs uppercase font-mono tracking-widest fill-gray-300"
              />
              <ChartTooltip
                cursor={{ fill: "rgba(255,255,255,0.05)" }}
                content={<ChartTooltipContent indicator="line" />}
              />
              <Bar
                dataKey="count"
                fill="#ffffff"
                radius={[0, 0, 0, 0]}
              />
            </BarChart>
          </ChartContainer>
        </div>
      </div>

      <div className="group relative @3xl/main:col-span-2 border border-white/10 bg-black/20 p-4 transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="mb-6 space-y-2">
          <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Recent Feed</h3>
          <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Live SSE Stream</p>
        </div>
        <div className="space-y-4">
          {displayFeed.length === 0 ? (
            <p className="py-8 text-center text-xs uppercase tracking-widest text-gray-400">
              No recent events
            </p>
          ) : (
            displayFeed.map((event) => (
              <div
                key={event.id}
                className="flex items-center justify-between border-b border-white/10 pb-3 text-sm last:border-0 last:pb-0"
              >
                <div className="flex flex-col gap-1">
                  <span className="font-mono text-sm uppercase tracking-wider text-white">
                    {event.action} {event.location ? `[${event.location}]` : ""}
                  </span>
                  <span className="font-mono text-xs text-gray-300">
                    {event.element} <span className="text-gray-700">·</span> {event.user_id}
                  </span>
                </div>
                <div className="flex flex-col items-end gap-1">
                  <span className="font-mono text-xs tabular-nums tracking-widest text-white">
                    {event.duration?.toFixed(1)}ms
                  </span>
                  <span className="font-mono text-xs text-gray-300">
                    {event.timestamp
                      ? new Date(event.timestamp).toLocaleTimeString("en-US", {
                          hour12: false,
                          hour: "2-digit",
                          minute: "2-digit",
                          second: "2-digit",
                        })
                      : "-"}
                  </span>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
