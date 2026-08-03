"use client";

import { Activity, Database, TrendingUp, Zap, Users } from "lucide-react";

import { Brackets } from "@/components/ui/brackets";
import type { AnalyticsData } from "@/lib/analytics-dashboard";

interface SectionCardsProps {
  analytics: AnalyticsData | null;
}

export function SectionCards({ analytics }: SectionCardsProps) {
  const totalEvents = analytics?.total_events ?? 0;
  const avgDuration = analytics?.avg_duration ?? 0;
  const uniqueActions = analytics?.action_counts
    ? Object.keys(analytics.action_counts).length
    : 0;
  const uniqueUsersCount = analytics?.unique_users ?? 0;
  const processingType = analytics?.processing_type ?? "-";

  return (
    <div className="grid grid-cols-1 gap-4 @xl/main:grid-cols-2 @5xl/main:grid-cols-5">
      
      {/* Total Events */}
      <div className="group relative flex flex-col justify-between gap-4 border border-white/10 bg-black/20 p-4 text-left transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-2">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-white/10 bg-black/40">
                <Activity size={20} className="text-gray-200" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Total Events</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Live feed</p>
              </div>
            </div>
          </div>
          <div className="text-2xl tabular-nums font-semibold text-white tracking-widest">
            {totalEvents.toLocaleString()}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-white/10 pt-2">
           <span className="text-xs text-gray-200 uppercase tracking-[0.15em]">Total events ingested</span>
        </div>
      </div>

      {/* Avg Duration */}
      <div className="group relative flex flex-col justify-between gap-4 border border-white/10 bg-black/20 p-4 text-left transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-2">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-white/10 bg-black/40">
                <Zap size={20} className="text-gray-200" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Avg Duration</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Performance</p>
              </div>
            </div>
          </div>
          <div className="text-2xl tabular-nums font-semibold text-white tracking-widest">
            {avgDuration.toFixed(2)}ms
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-white/10 pt-2">
           <span className="text-xs text-gray-200 uppercase tracking-[0.15em]">Ms per interaction</span>
        </div>
      </div>

      {/* Unique Actions */}
      <div className="group relative flex flex-col justify-between gap-4 border border-white/10 bg-black/20 p-4 text-left transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-2">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-white/10 bg-black/40">
                <TrendingUp size={20} className="text-gray-200" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Unique Actions</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Event types</p>
              </div>
            </div>
          </div>
          <div className="text-2xl tabular-nums font-semibold text-white tracking-widest">
            {uniqueActions}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-white/10 pt-2">
           <span className="text-xs text-gray-200 uppercase tracking-[0.15em]">Distinct action types</span>
        </div>
      </div>

      {/* Unique Active Users */}
      <div className="group relative flex flex-col justify-between gap-4 border border-white/10 bg-black/20 p-4 text-left transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-2">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-white/10 bg-black/40">
                <Users size={20} className="text-gray-200" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Active Users</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Live visitors</p>
              </div>
            </div>
          </div>
          <div className="text-2xl tabular-nums font-semibold text-white tracking-widest">
            {uniqueUsersCount.toLocaleString()}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-white/10 pt-2">
           <span className="text-xs text-gray-200 uppercase tracking-[0.15em]">Unique visitors</span>
        </div>
      </div>

      {/* Processing Engine */}
      <div className="group relative flex flex-col justify-between gap-4 border border-white/10 bg-black/20 p-4 text-left transition-all hover:border-white/20">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-2">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-white/10 bg-black/40">
                <Database size={20} className="text-gray-200" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">System Status</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">Platform Health</p>
              </div>
            </div>
          </div>
          <div className="text-2xl tabular-nums font-semibold text-white tracking-widest capitalize">
            Healthy
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-white/10 pt-2">
           <span className="text-xs text-gray-200 uppercase tracking-[0.15em]">All systems operational</span>
        </div>
      </div>

    </div>
  );
}
