"use client";

import { useState } from "react";
import { cn } from "@/lib/utils/cn";
import type { MoonByDate } from "@/lib/api/types";
import { formatCoord, formatCoordLat } from "@/lib/moon/phase-utils";

interface MoonAdvancedDataProps {
  moon: MoonByDate;
}

export function MoonAdvancedData({ moon }: MoonAdvancedDataProps) {
  const [expanded, setExpanded] = useState(false);

  return (
    <div className="rounded-3xl border border-white/10 bg-white/5 backdrop-blur">
      <button
        onClick={() => setExpanded(!expanded)}
        className="flex w-full items-center justify-between px-5 py-4 text-left transition hover:bg-white/5"
      >
        <span className="text-xs uppercase tracking-wider text-white/40">Advanced Data</span>
        <span className={cn("text-sm text-white/30 transition-transform", expanded && "rotate-180")}>
          ▾
        </span>
      </button>

      {expanded && (
        <div className="grid grid-cols-2 gap-3 px-5 pb-5 sm:grid-cols-3">
          <DataCell label="Position Angle" value={moon.posAngle != null ? `${moon.posAngle.toFixed(1)}\u00b0` : "\u2014"} />
          <DataCell label="Sub-Solar Lon" value={formatCoord(moon.subSolarLon)} />
          <DataCell label="Sub-Solar Lat" value={formatCoordLat(moon.subSolarLat)} />
          <DataCell label="Sub-Earth Lon" value={formatCoord(moon.subEarthLon)} />
          <DataCell label="Sub-Earth Lat" value={formatCoordLat(moon.subEarthLat)} />
          <DataCell label="Method" value={moon.calculationMethodVersion} />
        </div>
      )}
    </div>
  );
}

function DataCell({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-2xl bg-white/5 px-3 py-2">
      <p className="text-[10px] text-white/30">{label}</p>
      <p className="mt-0.5 text-xs font-medium text-white/70">{value}</p>
    </div>
  );
}
