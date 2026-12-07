"use client";

import { useState } from "react";
import { cn } from "@/lib/utils";

export interface BarDatum {
  label: string;
  /** kurze Achsenbeschriftung, z. B. „Dez" */
  short: string;
  value: number;
  /** optionaler Anteil (z. B. Außendienst) – wird als hellerer Sockel gezeichnet */
  part?: number;
  detail?: string;
}

/**
 * Schlichtes Säulendiagramm (eine Reihe, optional mit Anteil), ohne Bibliothek.
 * Hover/Fokus zeigt den Wert, eine versteckte Tabelle liefert die Daten für Screenreader.
 */
export function BarChart({
  data,
  format,
  title,
  partLabel,
  valueLabel = "Wert",
  height = 180,
}: {
  data: BarDatum[];
  format: (v: number) => string;
  title: string;
  partLabel?: string;
  valueLabel?: string;
  height?: number;
}) {
  const [active, setActive] = useState<number | null>(null);
  const max = Math.max(1, ...data.map((d) => d.value));
  const nice = niceMax(max);
  const ticks = [0, nice / 2, nice];
  const a = active !== null ? data[active] : null;
  return (
    <figure className="relative">
      <div className="flex gap-2" style={{ height }}>
        <div
          className="flex flex-col justify-between pb-5 text-right text-[11px] text-muted-foreground tabular"
          aria-hidden
        >
          {[...ticks].reverse().map((t) => (
            <span
              key={t}
              className="-translate-y-1/2 leading-none first:translate-y-0 last:translate-y-0"
            >
              {compact(t)}
            </span>
          ))}
        </div>
        <div className="relative flex-1">
          <div
            className="absolute inset-x-0 top-0 bottom-5 flex flex-col justify-between"
            aria-hidden
          >
            {ticks.map((t) => (
              <span key={t} className="border-t border-border/70" />
            ))}
          </div>
          <div
            className="absolute inset-x-0 top-0 bottom-5 flex items-end gap-[2px]"
            role="group"
            aria-label={`${title}. Details in der Tabelle.`}
          >
            {data.map((d, i) => (
              <button
                key={d.label}
                type="button"
                tabIndex={0}
                aria-label={`${d.label}: ${format(d.value)}`}
                onMouseEnter={() => setActive(i)}
                onMouseLeave={() => setActive(null)}
                onFocus={() => setActive(i)}
                onBlur={() => setActive(null)}
                className="group relative flex h-full flex-1 items-end focus-visible:outline-none"
              >
                <span
                  className={cn(
                    "relative block w-full rounded-t-[4px] bg-primary transition-opacity",
                    active !== null && active !== i && "opacity-40",
                    "group-focus-visible:ring-2 group-focus-visible:ring-ring",
                  )}
                  style={{
                    height: `${(d.value / nice) * 100}%`,
                    minHeight: d.value > 0 ? 2 : 0,
                  }}
                >
                  {d.part != null && d.value > 0 && (
                    <span
                      className="absolute inset-x-0 bottom-0 block bg-[#7fc4b8]"
                      style={{ height: `${(d.part / d.value) * 100}%` }}
                    />
                  )}
                </span>
              </button>
            ))}
          </div>
          <div
            className="absolute inset-x-0 bottom-0 flex h-5 items-end gap-[2px]"
            aria-hidden
          >
            {data.map((d, i) => (
              <span
                key={d.label}
                className={cn(
                  "min-w-0 flex-1 overflow-visible text-center text-[11px] whitespace-nowrap text-muted-foreground",
                  data.length > 14 &&
                    i % Math.ceil(data.length / 10) !== 0 &&
                    "invisible",
                  data.length > 7 &&
                    data.length <= 14 &&
                    i % 2 === 1 &&
                    "max-sm:invisible",
                )}
              >
                {d.short}
              </span>
            ))}
          </div>
        </div>
      </div>
      {a && (
        <div
          className="pointer-events-none absolute top-0 right-0 rounded-lg border bg-popover px-3 py-2 text-xs shadow-[var(--shadow-pop)]"
          role="status"
        >
          <p className="font-medium">{a.label}</p>
          <p className="tabular">
            {valueLabel}: {format(a.value)}
          </p>
          {a.part != null && partLabel && (
            <p className="text-muted-foreground tabular">
              {partLabel}: {format(a.part)}
            </p>
          )}
          {a.detail && <p className="text-muted-foreground">{a.detail}</p>}
        </div>
      )}
      {partLabel && (
        <figcaption className="mt-2 flex gap-4 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-primary" aria-hidden />{" "}
            {valueLabel}
          </span>
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-[#7fc4b8]" aria-hidden />{" "}
            {partLabel}
          </span>
        </figcaption>
      )}
      <table className="sr-only">
        <caption>{title}</caption>
        <thead>
          <tr>
            <th scope="col">Zeitraum</th>
            <th scope="col">{valueLabel}</th>
            {partLabel && <th scope="col">{partLabel}</th>}
          </tr>
        </thead>
        <tbody>
          {data.map((d) => (
            <tr key={d.label}>
              <th scope="row">{d.label}</th>
              <td>{format(d.value)}</td>
              {partLabel && <td>{d.part != null ? format(d.part) : "–"}</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </figure>
  );
}

function niceMax(v: number) {
  const exp = Math.pow(10, Math.floor(Math.log10(v)));
  const n = v / exp;
  const step = n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10;
  return step * exp;
}

function compact(v: number) {
  return new Intl.NumberFormat("de-DE", {
    notation: "compact",
    maximumFractionDigits: 1,
  }).format(v);
}
