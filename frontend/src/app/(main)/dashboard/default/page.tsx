"use client";

import * as React from "react";
import { RefreshCcw } from "lucide-react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";

import { Button } from "@/components/ui/button";
import {
  API_BASE,
  EMPTY_FILTERS,
  type AnalyticsData,
  buildSearchParams,
  formatDateTimeLocal,
  hasActiveFilters,
  type SearchEventsResponse,
  type SearchFilters,
  type EventItem,
} from "@/lib/analytics-dashboard";

import { ChartAreaInteractive } from "./_components/chart-area-interactive";
import { DataTable } from "./_components/data-table";
import { SectionCards } from "./_components/section-cards";

function getMockEvents(count = 50): EventItem[] {
  return Array.from({ length: count }).map((_, i) => ({
    id: i + Date.now(),
    user_id: `user_${Math.floor(Math.random() * 5) + 1}`,
    action: ["click", "scroll", "hover", "submit", "navigate"][Math.floor(Math.random() * 5)],
    element: ["button", "link", "form", "div", "input"][Math.floor(Math.random() * 5)],
    location: ["US", "GB", "DE", "JP", "BR", "FR", "CA"][Math.floor(Math.random() * 7)],
    duration: Math.floor(Math.random() * 100),
    timestamp: new Date(Date.now() - Math.floor(Math.random() * 7 * 24 * 60 * 60 * 1000)).toISOString(),
  })).sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime());
}

async function fetchAnalytics(signal?: AbortSignal): Promise<AnalyticsData | null> {
  return {
    action_counts: { click: 150, scroll: 120, hover: 200, submit: 30, navigate: 45 },
    avg_duration: 45.2,
    total_events: 545,
    unique_users: 15,
    processing_type: "mocked (no backend)",
  };
}

async function fetchRecentFeed(signal?: AbortSignal): Promise<EventItem[]> {
  return getMockEvents(10);
}

async function fetchEvents(signal?: AbortSignal): Promise<EventItem[]> {
  return getMockEvents(50);
}

async function fetchSearchEvents(
  filters: SearchFilters,
  cursor?: string,
  signal?: AbortSignal,
): Promise<SearchEventsResponse | null> {
  const events = getMockEvents(20);
  return {
    items: events,
    total: 245,
    took_ms: 12,
    source: "mocked",
  };
}

function RealtimeAnalyticsPage() {
  const pathname = usePathname();
  const router = useRouter();
  const searchParams = useSearchParams();

  const filters = React.useMemo<SearchFilters>(
    () => ({
      query: searchParams.get("q") ?? EMPTY_FILTERS.query,
      action: searchParams.get("action") ?? EMPTY_FILTERS.action,
      userId: searchParams.get("user_id") ?? EMPTY_FILTERS.userId,
      from: formatDateTimeLocal(searchParams.get("from") ?? EMPTY_FILTERS.from),
      to: formatDateTimeLocal(searchParams.get("to") ?? EMPTY_FILTERS.to),
    }),
    [searchParams],
  );

  const isSearchMode = hasActiveFilters(filters);

  const [analytics, setAnalytics] = React.useState<AnalyticsData | null>(null);
  const [recentFeed, setRecentFeed] = React.useState<EventItem[]>([]);
  const [events, setEvents] = React.useState<EventItem[]>([]);
  const [searchResponse, setSearchResponse] =
    React.useState<SearchEventsResponse | null>(null);
  const [autoRefresh, setAutoRefresh] = React.useState(true);
  const [isAnalyticsLoading, setIsAnalyticsLoading] = React.useState(false);
  const [isEventsLoading, setIsEventsLoading] = React.useState(false);
  const [isSearchLoading, setIsSearchLoading] = React.useState(false);
  const [isLoadingMore, setIsLoadingMore] = React.useState(false);
  const [lastUpdated, setLastUpdated] = React.useState<string>("");

  const updateLastUpdated = React.useCallback(() => {
    setLastUpdated(new Date().toLocaleTimeString("en-US", {
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    }));
  }, []);

  const updateFilters = React.useCallback(
    (next: Partial<SearchFilters>) => {
      const params = new URLSearchParams(searchParams.toString());
      const merged = { ...filters, ...next };

      const mappings: Array<[string, string]> = [
        ["q", merged.query],
        ["action", merged.action],
        ["user_id", merged.userId],
        ["from", merged.from],
        ["to", merged.to],
      ];

      for (const [key, value] of mappings) {
        if (value) {
          params.set(key, value);
        } else {
          params.delete(key);
        }
      }

      const query = params.toString();
      router.replace(query ? `${pathname}?${query}` : pathname, {
        scroll: false,
      });
    },
    [filters, pathname, router, searchParams],
  );

  const clearFilters = React.useCallback(() => {
    router.replace(pathname, { scroll: false });
  }, [pathname, router]);

  const refreshAnalytics = React.useCallback(async () => {
    setIsAnalyticsLoading(true);
    const data = await fetchAnalytics();
    if (data) {
      setAnalytics(data);
      updateLastUpdated();
    }
    setIsAnalyticsLoading(false);
  }, [updateLastUpdated]);

  const refreshDefaultEvents = React.useCallback(async () => {
    setIsEventsLoading(true);
    const rows = await fetchEvents();
    setEvents(rows);
    setIsEventsLoading(false);
  }, []);

  const runSearch = React.useCallback(
    async (cursor?: string, append = false) => {
      if (!hasActiveFilters(filters)) {
        setSearchResponse(null);
        return;
      }

      if (append) {
        setIsLoadingMore(true);
      } else {
        setIsSearchLoading(true);
      }

      const response = await fetchSearchEvents(filters, cursor);
      if (response) {
        setSearchResponse((previous) => {
          if (!append || !previous) {
            return response;
          }

          return {
            ...response,
            items: [...previous.items, ...response.items],
          };
        });
      } else if (!append) {
        setSearchResponse({
          items: [],
          total: 0,
          took_ms: 0,
          source: "elasticsearch",
        });
      }

      setIsSearchLoading(false);
      setIsLoadingMore(false);
    },
    [filters],
  );

  React.useEffect(() => {
    const controller = new AbortController();
    fetchRecentFeed(controller.signal).then(setRecentFeed);
    refreshAnalytics();
    refreshDefaultEvents();

    return () => {
      controller.abort();
    };
  }, [refreshAnalytics, refreshDefaultEvents]);

  React.useEffect(() => {
    // Disabled EventSource for mock data
    /*
    const es = new EventSource(`${API_BASE}/events/stream`);

    es.onmessage = (event) => {
      try {
        const nextEvent: EventItem = JSON.parse(event.data);

        setRecentFeed((previous) => {
          if (previous.some((item) => item.id === nextEvent.id)) {
            return previous;
          }
          return [nextEvent, ...previous].slice(0, 50);
        });

        setEvents((previous) => {
          if (previous.some((item) => item.id === nextEvent.id)) {
            return previous;
          }
          return [nextEvent, ...previous].slice(0, 50);
        });
      } catch (error) {
        console.error("Failed to parse SSE event", error);
      }
    };

    es.onerror = (error) => {
      console.error("EventSource failed:", error);
    };

    return () => {
      es.close();
    };
    */
  }, []);

  React.useEffect(() => {
    if (!isSearchMode) {
      setSearchResponse(null);
      return;
    }

    const controller = new AbortController();
    const timeout = window.setTimeout(async () => {
      setIsSearchLoading(true);
      const response = await fetchSearchEvents(filters, undefined, controller.signal);
      if (response) {
        setSearchResponse(response);
      } else {
        setSearchResponse({
          items: [],
          total: 0,
          took_ms: 0,
          source: "elasticsearch",
        });
      }
      setIsSearchLoading(false);
    }, 300);

    return () => {
      controller.abort();
      window.clearTimeout(timeout);
    };
  }, [filters, isSearchMode]);

  React.useEffect(() => {
    if (!autoRefresh) return;

    const interval = window.setInterval(() => {
      refreshAnalytics();
    }, 5000);

    return () => {
      window.clearInterval(interval);
    };
  }, [autoRefresh, refreshAnalytics]);

  const handleManualRefresh = React.useCallback(async () => {
    await refreshAnalytics();
    if (isSearchMode) {
      await runSearch();
      return;
    }
    await refreshDefaultEvents();
  }, [isSearchMode, refreshAnalytics, refreshDefaultEvents, runSearch]);

  const handleLoadMore = React.useCallback(async () => {
    if (!searchResponse?.next_cursor) return;
    await runSearch(searchResponse.next_cursor, true);
  }, [runSearch, searchResponse?.next_cursor]);

  const tableRows = isSearchMode
    ? searchResponse?.items ?? []
    : events;

  return (
    <div className="@container/main flex flex-col min-h-screen text-white" style={{ backgroundColor: "#3A3A3D" }}>
      {/* Header matching Pathwatch style */}
      <header className="border-b border-gray-800 px-4 py-6 md:px-8">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="space-y-2">
            <h1 className="text-xl uppercase tracking-[0.2em]">Realtime Analytics</h1>
            <p className="text-xs uppercase tracking-[0.25em] text-gray-300">
              Live event feed and fast search
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-4">
            <span className="text-xs font-mono tracking-widest text-gray-400">
              {lastUpdated ? `LAST_SYNC:${lastUpdated}` : "WAITING..."}
            </span>
            <button
              className={`flex items-center gap-2 border px-4 py-2 text-xs uppercase tracking-widest transition-colors ${autoRefresh ? 'border-gray-400 text-white hover:bg-white/10' : 'border-white/10 text-gray-400 hover:bg-white/5'}`}
              onClick={() => setAutoRefresh((current) => !current)}
            >
              AUTO_REFRESH:{autoRefresh ? "ON" : "OFF"}
            </button>
            <button
              className="flex items-center gap-2 border border-white/10 px-4 py-2 text-xs uppercase tracking-widest text-gray-400 transition-colors hover:bg-white/5 disabled:opacity-50"
              onClick={handleManualRefresh}
              disabled={isAnalyticsLoading || isEventsLoading || isSearchLoading}
            >
              <RefreshCcw className="size-3" />
              SYNC
            </button>
          </div>
        </div>
      </header>

      {/* Main Content Area */}
      <main className="flex-1 space-y-8 p-4 md:p-8">

      <SectionCards analytics={analytics} />
      <ChartAreaInteractive analytics={analytics} recentFeed={recentFeed} />
      <DataTable
        data={tableRows}
        filters={filters}
        isSearchMode={isSearchMode}
        isLoading={isEventsLoading || isSearchLoading}
        isLoadingMore={isLoadingMore}
        nextCursor={searchResponse?.next_cursor ?? ""}
        resultCount={isSearchMode ? searchResponse?.total ?? tableRows.length : tableRows.length}
        searchTookMs={searchResponse?.took_ms ?? 0}
        sourceLabel={isSearchMode ? "Elasticsearch" : "PostgreSQL"}
        onFilterChange={updateFilters}
        onClearFilters={clearFilters}
        onLoadMore={handleLoadMore}
      />
      </main>
    </div>
  );
}

export default function Page() {
  return (
    <React.Suspense
      fallback={
        <div className="flex min-h-[320px] items-center justify-center rounded-xl border bg-card text-sm text-muted-foreground">
          Loading realtime analytics...
        </div>
      }
    >
      <RealtimeAnalyticsPage />
    </React.Suspense>
  );
}
