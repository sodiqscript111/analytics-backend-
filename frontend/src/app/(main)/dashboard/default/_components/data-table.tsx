"use client";

import { Search, X } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Brackets } from "@/components/ui/brackets";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { EventItem, SearchFilters } from "@/lib/analytics-dashboard";

interface DataTableProps {
  data: EventItem[];
  filters: SearchFilters;
  isSearchMode: boolean;
  isLoading: boolean;
  isLoadingMore: boolean;
  nextCursor: string;
  resultCount: number;
  searchTookMs: number;
  sourceLabel: string;
  onFilterChange: (next: Partial<SearchFilters>) => void;
  onClearFilters: () => void;
  onLoadMore: () => void;
}

function truncateId(id: number | undefined): string {
  if (!id) return "-";
  const value = String(id);
  return value.length > 10 ? `${value.slice(0, 6)}...${value.slice(-4)}` : value;
}

function formatTimestamp(value: string | undefined): string {
  if (!value) return "-";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "-";
  }

  return `${date.toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
  })} ${date.toLocaleTimeString("en-US", {
    hour12: false,
    hour: "2-digit",
    minute: "2-digit",
  })}`;
}

const actionColors: Record<string, "default" | "secondary" | "outline"> = {
  click: "default",
  scroll: "secondary",
  hover: "outline",
  submit: "default",
  navigate: "secondary",
  focus: "outline",
  blur: "outline",
  keypress: "secondary",
};

const actionOptions = ["", "click", "scroll", "hover", "submit", "navigate", "focus", "blur", "keypress"];

export function DataTable({
  data,
  filters,
  isSearchMode,
  isLoading,
  isLoadingMore,
  nextCursor,
  resultCount,
  searchTookMs,
  sourceLabel,
  onFilterChange,
  onClearFilters,
  onLoadMore,
}: DataTableProps) {
  return (
    <div className="group relative border border-white/10 bg-black/20 p-4 transition-all hover:border-white/20">
      <div className="opacity-0 transition-opacity group-hover:opacity-100"><Brackets /></div>
      
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-2">
          <h3 className="text-sm font-medium uppercase tracking-[0.1em] text-white">Event Log</h3>
          <p className="text-xs font-mono uppercase tracking-[0.2em] text-gray-300">
            {isSearchMode
              ? `${resultCount} results from ${sourceLabel}${searchTookMs ? ` in ${searchTookMs}ms` : ""}`
              : `${resultCount} recent events from ${sourceLabel}`}
          </p>
        </div>
        <div className={`px-2 py-1 text-[10px] font-mono uppercase tracking-widest border ${isSearchMode ? "border-gray-400 text-white" : "border-white/10 text-gray-300"}`}>
          {isSearchMode ? "Search mode" : "Default view"}
        </div>
      </div>

      <div className="mb-6 space-y-4">
        <div className="grid gap-3 md:grid-cols-5">
          <div className="md:col-span-2">
            <div className="relative">
              <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                className="pl-9"
                placeholder="Search by id, user, action, or element"
                value={filters.query}
                onChange={(event) => onFilterChange({ query: event.target.value })}
              />
            </div>
          </div>

          <select
            className="border-input h-9 rounded-md border bg-transparent px-3 text-sm shadow-xs"
            value={filters.action}
            onChange={(event) => onFilterChange({ action: event.target.value })}
          >
            {actionOptions.map((option) => (
              <option key={option || "all"} value={option}>
                {option ? option : "All actions"}
              </option>
            ))}
          </select>

          <Input
            placeholder="Filter by user"
            value={filters.userId}
            onChange={(event) => onFilterChange({ userId: event.target.value })}
          />

          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              className="w-full"
              onClick={onClearFilters}
              disabled={!isSearchMode}
            >
              <X className="size-4" />
              Clear
            </Button>
          </div>
        </div>

        <div className="grid gap-3 md:grid-cols-2">
          <Input
            type="datetime-local"
            value={filters.from}
            onChange={(event) => onFilterChange({ from: event.target.value })}
          />
          <Input
            type="datetime-local"
            value={filters.to}
            onChange={(event) => onFilterChange({ to: event.target.value })}
          />
        </div>
      </div>

      <div>
        <div className="overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow className="border-white/10 hover:bg-white/5">
                <TableHead className="w-[110px] text-xs font-mono uppercase tracking-widest text-gray-200">ID</TableHead>
                <TableHead className="text-xs font-mono uppercase tracking-widest text-gray-200">Loc</TableHead>
                <TableHead className="text-xs font-mono uppercase tracking-widest text-gray-200">User</TableHead>
                <TableHead className="text-xs font-mono uppercase tracking-widest text-gray-200">Action</TableHead>
                <TableHead className="text-xs font-mono uppercase tracking-widest text-gray-200">Element</TableHead>
                <TableHead className="text-right text-xs font-mono uppercase tracking-widest text-gray-200">Duration</TableHead>
                <TableHead className="text-right text-xs font-mono uppercase tracking-widest text-gray-200">Timestamp</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading ? (
                <TableRow>
                  <TableCell
                    colSpan={6}
                    className="py-8 text-center text-muted-foreground"
                  >
                    Loading events...
                  </TableCell>
                </TableRow>
              ) : data.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={6}
                    className="py-8 text-center text-muted-foreground"
                  >
                    {isSearchMode
                      ? "No events matched the current filters"
                      : "No events recorded yet"}
                  </TableCell>
                </TableRow>
              ) : (
                data.map((event, index) => (
                  <TableRow key={`${event.id}-${index}`} className="border-white/10 hover:bg-white/5">
                    <TableCell className="font-mono text-xs text-gray-300">
                      {truncateId(event.id)}
                    </TableCell>
                    <TableCell className="font-mono text-xs text-gray-400">
                      {event.location ? `[${event.location}]` : "[-]"}
                    </TableCell>
                    <TableCell className="font-mono text-xs text-white">{event.user_id}</TableCell>
                    <TableCell>
                      <div className="inline-block border border-white/10 bg-black px-2 py-0.5 font-mono text-[10px] uppercase tracking-widest text-gray-300">
                        {event.action}
                      </div>
                    </TableCell>
                    <TableCell className="font-mono text-xs text-gray-300">{event.element}</TableCell>
                    <TableCell className="text-right font-mono text-xs tabular-nums text-white">
                      {event.duration?.toFixed(2)}ms
                    </TableCell>
                    <TableCell className="text-right font-mono text-xs text-gray-300">
                      {formatTimestamp(event.timestamp)}
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>

        {isSearchMode && nextCursor ? (
          <div className="mt-4 flex justify-end">
            <Button
              variant="outline"
              size="sm"
              onClick={onLoadMore}
              disabled={isLoadingMore}
            >
              {isLoadingMore ? "Loading..." : "Load more"}
            </Button>
          </div>
        ) : null}
      </div>
    </div>
  );
}
