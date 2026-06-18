"use client";

export function MoonLoadingSkeleton() {
  return (
    <div className="grid gap-5 lg:grid-cols-[minmax(0,1.05fr)_minmax(320px,0.95fr)]">
      <div className="overflow-hidden rounded-3xl border border-white/10 bg-[#0a0a1a] p-6">
        <div className="mx-auto aspect-square w-full max-w-[400px] animate-pulse rounded-full bg-white/5" />
        <div className="mx-auto mt-4 h-3 w-48 animate-pulse rounded bg-white/5" />
      </div>

      <div className="space-y-4">
        {[1, 2, 3].map((i) => (
          <div key={i} className="rounded-3xl border border-white/10 bg-white/5 p-5">
            <div className="h-3 w-24 animate-pulse rounded bg-white/5" />
            <div className="mt-3 h-6 w-40 animate-pulse rounded bg-white/5" />
            <div className="mt-3 grid grid-cols-2 gap-3">
              <div className="h-16 animate-pulse rounded-2xl bg-white/5" />
              <div className="h-16 animate-pulse rounded-2xl bg-white/5" />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
