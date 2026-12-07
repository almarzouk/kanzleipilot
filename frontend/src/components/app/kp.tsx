"use client";

import { FileUp, Sparkles } from "lucide-react";
import { useRef, useState } from "react";
import { ToneBadge } from "@/components/app/page";
import { selectClass } from "@/components/app/form";
import { Pagination } from "@/components/app/data-table";
import { totalPages, type Paged } from "@/lib/api";
import { percent } from "@/lib/format";
import { confidenceTone } from "@/lib/labels";
import { useClientOptions } from "@/lib/queries";
import { cn } from "@/lib/utils";

/** Kennzeichnet KI-erzeugte Inhalte deutlich (Transparenzpflicht). */
export function AiBadge({
  label = "KI",
  className,
}: {
  label?: string;
  className?: string;
}) {
  return (
    <ToneBadge tone="ai" className={className}>
      <Sparkles className="size-3" aria-hidden /> {label}
    </ToneBadge>
  );
}

export function ConfidenceBadge({ value }: { value: number }) {
  return (
    <ToneBadge tone={confidenceTone(value)}>
      <span className="tabular">{percent(value)}</span>
      <span className="sr-only"> Konfidenz</span>
    </ToneBadge>
  );
}

/** Balken für Konfidenz in Tabellen */
export function ConfidenceBar({ value }: { value: number }) {
  const tone = confidenceTone(value);
  const color =
    tone === "success"
      ? "bg-success"
      : tone === "warning"
        ? "bg-warning"
        : "bg-destructive";
  return (
    <div
      className="flex items-center gap-2"
      title={`Konfidenz ${percent(value)}`}
    >
      <div
        className="hidden h-1.5 w-16 overflow-hidden rounded-full bg-muted sm:block"
        aria-hidden
      >
        <div
          className={cn("h-full rounded-full", color)}
          style={{ width: `${Math.round(value * 100)}%` }}
        />
      </div>
      <span className="text-xs tabular text-muted-foreground">
        {percent(value)}
      </span>
    </div>
  );
}

export function ClientSelect({
  value,
  onChange,
  id,
  allowAll,
  required,
}: {
  value: string;
  onChange: (v: string) => void;
  id?: string;
  allowAll?: boolean;
  required?: boolean;
}) {
  const opts = useClientOptions();
  return (
    <select
      id={id}
      aria-label="Mandant"
      className={selectClass}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      required={required}
    >
      <option value="">
        {allowAll ? "Alle Mandanten" : "Mandant wählen …"}
      </option>
      {(opts.data ?? []).map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  );
}

export function PagedFooter<T>({
  data,
  page,
  onPage,
}: {
  data: Paged<T> | undefined;
  page: number;
  onPage: (p: number) => void;
}) {
  if (!data) return null;
  return (
    <Pagination
      page={page}
      total={data.total}
      totalPages={totalPages(data)}
      onPage={onPage}
    />
  );
}

/** Ablagefläche für Belege: Ziehen & Ablegen oder Auswahl, auch Kamera auf dem Handy. */
export function DropZone({
  onFiles,
  disabled,
  camera,
}: {
  onFiles: (files: File[]) => void;
  disabled?: boolean;
  camera?: boolean;
}) {
  const input = useRef<HTMLInputElement>(null);
  const cam = useRef<HTMLInputElement>(null);
  const [over, setOver] = useState(false);
  const accept =
    ".pdf,.jpg,.jpeg,.png,.xml,application/pdf,image/jpeg,image/png,application/xml,text/xml";
  return (
    <div
      onDragOver={(e) => {
        e.preventDefault();
        setOver(true);
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setOver(false);
        if (!disabled) onFiles(Array.from(e.dataTransfer.files));
      }}
      className={cn(
        "flex flex-col items-center justify-center gap-3 rounded-2xl border-2 border-dashed bg-card px-6 py-10 text-center transition-colors",
        over ? "border-primary bg-primary-soft" : "border-input",
        disabled && "opacity-60",
      )}
    >
      <span className="grid size-12 place-items-center rounded-full bg-primary-soft text-primary">
        <FileUp className="size-5" aria-hidden />
      </span>
      <div>
        <p className="font-medium">Belege hierher ziehen</p>
        <p className="mt-1 text-sm text-muted-foreground">
          PDF, JPG, PNG oder E-Rechnung (XRechnung/ZUGFeRD) · bis 10 Dateien, je
          15 MB
        </p>
      </div>
      <div className="flex flex-wrap justify-center gap-2">
        <button
          type="button"
          disabled={disabled}
          onClick={() => input.current?.click()}
          className="rounded-xl bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
        >
          Dateien auswählen
        </button>
        {camera && (
          <button
            type="button"
            disabled={disabled}
            onClick={() => cam.current?.click()}
            className="rounded-xl border bg-card px-4 py-2 text-sm font-medium hover:bg-accent disabled:opacity-50 sm:hidden"
          >
            Foto aufnehmen
          </button>
        )}
      </div>
      <input
        ref={input}
        type="file"
        multiple
        accept={accept}
        aria-label="Belegdateien auswählen"
        className="sr-only"
        tabIndex={-1}
        onChange={(e) => e.target.files && onFiles(Array.from(e.target.files))}
      />
      <input
        ref={cam}
        type="file"
        accept="image/*"
        capture="environment"
        aria-label="Beleg fotografieren"
        className="sr-only"
        tabIndex={-1}
        onChange={(e) => e.target.files && onFiles(Array.from(e.target.files))}
      />
    </div>
  );
}

export const minutesLabel = (m: number) =>
  `${Math.floor(m / 60)}:${String(m % 60).padStart(2, "0")} h`;
