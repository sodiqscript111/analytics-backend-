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
      <div className="group relative flex flex-col justify-between gap-6 border border-gray-800 bg-black/30 p-6 text-left transition-all hover:border-gray-600 hover:bg-white/5">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-4">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-gray-700 bg-black/40">
                <Activity size={20} className="text-gray-400" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Total Events</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-500">Live feed</p>
              </div>
            </div>
          </div>
          <div className="text-3xl tabular-nums font-semibold text-white tracking-widest">
            {totalEvents.toLocaleString()}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-gray-800 pt-4">
           <span className="text-xs text-gray-400 uppercase tracking-[0.15em]">Total events ingested</span>
        </div>
      </div>

      {/* Avg Duration */}
      <div className="group relative flex flex-col justify-between gap-6 border border-gray-800 bg-black/30 p-6 text-left transition-all hover:border-gray-600 hover:bg-white/5">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-4">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-gray-700 bg-black/40">
                <Zap size={20} className="text-gray-400" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Avg Duration</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-500">Performance</p>
              </div>
            </div>
          </div>
          <div className="text-3xl tabular-nums font-semibold text-white tracking-widest">
            {avgDuration.toFixed(2)}ms
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-gray-800 pt-4">
           <span className="text-xs text-gray-400 uppercase tracking-[0.15em]">Ms per interaction</span>
        </div>
      </div>

      {/* Unique Actions */}
      <div className="group relative flex flex-col justify-between gap-6 border border-gray-800 bg-black/30 p-6 text-left transition-all hover:border-gray-600 hover:bg-white/5">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-4">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-gray-700 bg-black/40">
                <TrendingUp size={20} className="text-gray-400" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Unique Actions</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-500">Event types</p>
              </div>
            </div>
          </div>
          <div className="text-3xl tabular-nums font-semibold text-white tracking-widest">
            {uniqueActions}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-gray-800 pt-4">
           <span className="text-xs text-gray-400 uppercase tracking-[0.15em]">Distinct action types</span>
        </div>
      </div>

      {/* Unique Active Users */}
      <div className="group relative flex flex-col justify-between gap-6 border border-gray-800 bg-black/30 p-6 text-left transition-all hover:border-gray-600 hover:bg-white/5">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-4">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-gray-700 bg-black/40">
                <Users size={20} className="text-gray-400" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Active Users</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-500">HyperLogLog</p>
              </div>
            </div>
          </div>
          <div className="text-3xl tabular-nums font-semibold text-white tracking-widest">
            {uniqueUsersCount.toLocaleString()}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-gray-800 pt-4">
           <span className="text-xs text-gray-400 uppercase tracking-[0.15em]">Approx distinct users</span>
        </div>
      </div>

      {/* Processing Engine */}
      <div className="group relative flex flex-col justify-between gap-6 border border-gray-800 bg-black/30 p-6 text-left transition-all hover:border-gray-600 hover:bg-white/5">
        <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
        <div className="space-y-4">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center border border-gray-700 bg-black/40">
                <Database size={20} className="text-gray-400" />
              </div>
              <div>
                <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Engine</h3>
                <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-500">Infrastructure</p>
              </div>
            </div>
          </div>
          <div className="text-3xl tabular-nums font-semibold text-white tracking-widest capitalize">
            {processingType}
          </div>
        </div>
        <div className="flex items-center gap-4 border-t border-gray-800 pt-4">
           <span className="text-xs text-gray-400 uppercase tracking-[0.15em]">Go + TimescaleDB</span>
        </div>
      </div>

    </div>
  );
}
