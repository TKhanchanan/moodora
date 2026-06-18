"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api/client";
import { Card } from "@/components/ui/card";
import { ErrorState } from "@/components/ui/state";
import { MoonVisualCard } from "./moon-visual-card";
import { MoonDataPanel } from "./moon-data-panel";
import { MoonAdvancedData } from "./moon-advanced-data";
import { MoonLoadingSkeleton } from "./moon-loading-skeleton";

const timezone = "Asia/Bangkok";

export function MoonByDate() {
  const [date, setDate] = useState(() => formatLocalDate(new Date()));

  const query = useQuery({
    queryKey: ["moon-by-date", date, timezone],
    queryFn: () => api.moonByDate(date, timezone)
  });

  const moon = query.data;
  const isNasa = moon && !moon.source.fallbackUsed;

  return (
    <div className="space-y-6">
      <div className="relative overflow-hidden rounded-3xl border border-white/10 bg-gradient-to-br from-[#0a0a1a] via-[#12102a] to-[#1a0a2a] p-6 sm:p-8">
        <div className="pointer-events-none absolute inset-0">
          <div className="absolute -right-20 -top-20 h-64 w-64 rounded-full bg-lilac/10 blur-[100px]" />
          <div className="absolute -left-20 bottom-0 h-48 w-48 rounded-full bg-sky/10 blur-[80px]" />
        </div>

        <div className="relative flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-3xl font-semibold tracking-tight text-white sm:text-4xl">
                Moon Phase Studio
              </h1>
            </div>
            <p className="mt-2 max-w-lg text-sm leading-6 text-white/50">
              Explore today&apos;s Moon through NASA visual data
            </p>
            {isNasa && (
              <span className="mt-3 inline-flex items-center gap-1.5 rounded-full border border-lilac/30 bg-lilac/10 px-3 py-1 text-xs text-lilac">
                <span className="h-1.5 w-1.5 rounded-full bg-lilac animate-pulse" />
                NASA SVS Live Data
              </span>
            )}
          </div>

          <label className="flex flex-col gap-2 text-sm font-semibold text-white/50">
            Date
            <input
              className="h-12 rounded-2xl border border-white/10 bg-white/5 px-4 text-base text-white outline-none transition focus:border-lilac focus:ring-1 focus:ring-lilac/50"
              type="date"
              value={date}
              onChange={(event) => setDate(event.target.value)}
            />
          </label>
        </div>
      </div>

      {query.isLoading && <MoonLoadingSkeleton />}
      {query.isError && (
        <ErrorState message="Moon data is unavailable. Please check that the API server is running." />
      )}

      {moon && (
        <div className="animate-fade-in">
          <div className="grid gap-5 lg:grid-cols-[minmax(0,1.05fr)_minmax(320px,0.95fr)]">
            <MoonVisualCard moon={moon} />
            <div className="space-y-4">
              <MoonDataPanel moon={moon} />
              <MoonAdvancedData moon={moon} />
            </div>
          </div>

          {moon.source.fallbackUsed && (
            <Card className="mt-5 border-peach/30 bg-peach/10 backdrop-blur">
              <p className="text-sm font-semibold text-peach-dark">NASA unavailable</p>
              <p className="mt-2 text-sm leading-6 text-white/60">
                NASA SVS Dial-A-Moon was unavailable for this date. Showing calculated moon data as fallback.
              </p>
            </Card>
          )}
        </div>
      )}
    </div>
  );
}

function formatLocalDate(date: Date) {
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  return `${year}-${month}-${day}`;
}
