"use client";

import { useState } from "react";
import { cn } from "@/lib/utils/cn";
import type { MoonByDate } from "@/lib/api/types";

interface MoonVisualCardProps {
  moon: MoonByDate;
}

export function MoonVisualCard({ moon }: MoonVisualCardProps) {
  const [imageLoaded, setImageLoaded] = useState(false);
  const [imageFailed, setImageFailed] = useState(false);

  const showImage = Boolean(moon.imageUrl && !imageFailed);

  return (
    <div className="relative overflow-hidden rounded-3xl border border-white/10 bg-[#0a0a1a] p-6 shadow-glow">
      <div className="pointer-events-none absolute inset-0">
        <div className="absolute left-1/2 top-1/2 h-[300px] w-[300px] -translate-x-1/2 -translate-y-1/2 rounded-full bg-lilac/8 blur-[80px]" />
      </div>

      <div className="relative mx-auto aspect-square w-full max-w-[400px]">
        {showImage && !imageLoaded && (
          <div className="absolute inset-0 grid place-items-center">
            <div className="h-48 w-48 animate-pulse rounded-full bg-white/5" />
          </div>
        )}

        {showImage ? (
          <img
            alt={moon.imageAltText || `${moon.moonPhaseNameEn} on ${moon.targetDate}`}
            className={cn(
              "h-full w-full rounded-full object-contain transition-opacity duration-500",
              imageLoaded ? "opacity-100" : "opacity-0"
            )}
            src={moon.imageUrl}
            onLoad={() => setImageLoaded(true)}
            onError={() => setImageFailed(true)}
          />
        ) : (
          <div className="grid h-full place-items-center">
            <div className="grid h-48 w-48 place-items-center rounded-full bg-white/5 text-7xl text-white/20">
              ☾
            </div>
          </div>
        )}
      </div>

      <p className="relative mt-4 text-center text-xs text-white/30">
        {moon.source.fallbackUsed
          ? "NASA unavailable — showing calculated fallback"
          : "Source: NASA Scientific Visualization Studio"}
      </p>
    </div>
  );
}
