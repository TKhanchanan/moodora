"use client";

import { Card } from "@/components/ui/card";
import type { MoonByDate } from "@/lib/api/types";
import { formatDistanceKm, formatDiameterArcsec } from "@/lib/moon/phase-utils";

interface MoonDataPanelProps {
  moon: MoonByDate;
}

export function MoonDataPanel({ moon }: MoonDataPanelProps) {
  return (
    <div className="space-y-4">
      <Card className="border-white/10 bg-white/5 backdrop-blur">
        <p className="text-xs uppercase tracking-wider text-white/40">Phase Summary</p>
        <h2 className="mt-2 text-2xl font-semibold text-white">{moon.moonPhaseNameTh}</h2>
        <p className="mt-1 text-sm text-white/50">{moon.moonPhaseNameEn}</p>
        <div className="mt-4 grid grid-cols-2 gap-3">
          <div className="rounded-2xl bg-white/5 px-4 py-3">
            <p className="text-xs text-white/40">Illumination</p>
            <p className="mt-1 text-lg font-semibold text-white">{moon.illumination.toFixed(2)}%</p>
          </div>
          <div className="rounded-2xl bg-white/5 px-4 py-3">
            <p className="text-xs text-white/40">Moon Age</p>
            <p className="mt-1 text-lg font-semibold text-white">{moon.moonAge.toFixed(2)} days</p>
          </div>
        </div>
      </Card>

      <Card className="border-white/10 bg-white/5 backdrop-blur">
        <p className="text-xs uppercase tracking-wider text-white/40">Distance &amp; Size</p>
        <div className="mt-3 grid grid-cols-2 gap-3">
          <div className="rounded-2xl bg-white/5 px-4 py-3">
            <p className="text-xs text-white/40">Distance</p>
            <p className="mt-1 text-base font-semibold text-white">{formatDistanceKm(moon.distanceKm)}</p>
          </div>
          <div className="rounded-2xl bg-white/5 px-4 py-3">
            <p className="text-xs text-white/40">Apparent Diameter</p>
            <p className="mt-1 text-base font-semibold text-white">{formatDiameterArcsec(moon.diameterArcsec)}</p>
          </div>
        </div>
      </Card>

      <Card className="border-white/10 bg-white/5 backdrop-blur">
        <p className="text-xs uppercase tracking-wider text-white/40">Reflection</p>
        <p className="mt-3 text-sm leading-7 text-white/60">{moon.interpretation}</p>
        <p className="mt-3 text-[10px] text-white/25 italic">{"\u0e41\u0e23\u0e07 self-reflection \u0e44\u0e21\u0e48\u0e43\u0e0a\u0e49\u0e07\u0e32\u0e19\u0e41\u0e1a\u0e1a"}</p>
      </Card>

      <Card className="border-white/10 bg-white/5 backdrop-blur">
        <p className="text-xs uppercase tracking-wider text-white/40">Source</p>
        <p className="mt-2 text-sm text-white/60">{moon.source.credit}</p>
        <p className="mt-1 text-xs text-white/30">{moon.source.api}</p>
        {moon.resolvedTimeUtc && (
          <p className="mt-1 text-xs text-white/30">Resolved UTC: {moon.resolvedTimeUtc}</p>
        )}
        {moon.source.fallbackUsed && (
          <p className="mt-2 text-xs text-peach">Fallback used — NASA unavailable</p>
        )}
      </Card>
    </div>
  );
}
