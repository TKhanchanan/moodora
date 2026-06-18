"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api/client";
import { Card } from "@/components/ui/card";
import { ErrorState, LoadingState } from "@/components/ui/state";

const timezone = "Asia/Bangkok";

export function MoonByDate() {
  const [date, setDate] = useState(() => formatLocalDate(new Date()));
  const [imageLoaded, setImageLoaded] = useState(false);
  const [imageFailed, setImageFailed] = useState(false);

  const query = useQuery({
    queryKey: ["moon-by-date", date, timezone],
    queryFn: () => api.moonByDate(date, timezone)
  });

  const moon = query.data;
  const showImage = Boolean(moon?.imageUrl && !imageFailed);

  return (
    <div className="space-y-5">
      <Card className="bg-white/80">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <p className="text-sm text-ink/55">Moon phase studio · {timezone}</p>
            <h1 className="mt-3 text-3xl font-semibold leading-tight sm:text-4xl">เลือกวันที่เพื่อดูพระจันทร์</h1>
            <p className="mt-3 max-w-2xl text-sm leading-6 text-ink/70">
              ภาพมาจาก AstronomyAPI ผ่าน Moodora backend ส่วนคำอ่านเป็นแนว self-reflection เท่านั้น
            </p>
          </div>
          <label className="flex flex-col gap-2 text-sm font-semibold text-ink/70">
            Date
            <input
              className="h-12 rounded-2xl border border-white bg-white px-4 text-base text-ink shadow-sm outline-none transition focus:border-lilac"
              type="date"
              value={date}
              onChange={(event) => {
                setImageLoaded(false);
                setImageFailed(false);
                setDate(event.target.value);
              }}
            />
          </label>
        </div>
      </Card>

      {query.isLoading && <LoadingState label="Generating moon view..." />}
      {query.isError && <ErrorState message="Moon data is unavailable. Check that apps/api is running." />}

      {moon && (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1.05fr)_minmax(320px,0.95fr)]">
          <Card className="overflow-hidden bg-[#0F1020] p-0 text-white">
            <div className="relative aspect-[4/5] w-full">
              {showImage && !imageLoaded && (
                <div className="absolute inset-0 grid place-items-center bg-[#0F1020] text-sm text-white/65">
                  Loading image...
                </div>
              )}
              {showImage ? (
                <img
                  alt={`${moon.moonPhaseNameEn} on ${moon.targetDate}`}
                  className="h-full w-full object-cover"
                  src={moon.imageUrl}
                  onLoad={() => setImageLoaded(true)}
                  onError={() => setImageFailed(true)}
                />
              ) : (
                <div className="grid h-full place-items-center px-8 text-center">
                  <div>
                    <div className="mx-auto grid h-32 w-32 place-items-center rounded-full bg-white/10 text-6xl">☾</div>
                    <p className="mt-5 text-sm leading-6 text-white/70">
                      Moon image is not available for this date. Internal phase calculation is still shown below.
                    </p>
                  </div>
                </div>
              )}
            </div>
          </Card>

          <div className="space-y-5">
            {moon.source.fallbackUsed && (
              <Card className="border-peach/60 bg-peach/20">
                <p className="text-sm font-semibold">Using internal fallback</p>
                <p className="mt-2 text-sm leading-6 text-ink/70">
                  AstronomyAPI image generation failed or was not configured, so Moodora returned internal moon data.
                </p>
              </Card>
            )}

            <Card>
              <p className="text-sm text-ink/55">{moon.targetDate} · {moon.timezone}</p>
              <h2 className="mt-2 text-2xl font-semibold">{moon.moonPhaseNameTh}</h2>
              <p className="mt-1 text-sm text-ink/55">{moon.moonPhaseNameEn}</p>
              <div className="mt-5 grid grid-cols-2 gap-3">
                <Metric label="Illumination" value={`${moon.illumination.toFixed(2)}%`} />
                <Metric label="Moon age" value={`${moon.moonAge.toFixed(2)} days`} />
              </div>
            </Card>

            <Card>
              <h2 className="text-lg font-semibold">Reflection</h2>
              <p className="mt-3 text-sm leading-7 text-ink/70">{moon.interpretation}</p>
            </Card>

            <Card>
              <h2 className="text-lg font-semibold">Source</h2>
              <p className="mt-3 text-sm leading-6 text-ink/65">{moon.source.name}</p>
              <p className="mt-1 text-xs text-ink/45">
                imageSource: {moon.imageSource} · {moon.calculationMethodVersion}
              </p>
            </Card>
          </div>
        </div>
      )}
    </div>
  );
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-2xl bg-mist px-4 py-3">
      <p className="text-xs text-ink/50">{label}</p>
      <p className="mt-1 text-lg font-semibold">{value}</p>
    </div>
  );
}

function formatLocalDate(date: Date) {
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  return `${year}-${month}-${day}`;
}
