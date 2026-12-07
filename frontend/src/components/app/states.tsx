"use client";

import type { UseQueryResult } from "@tanstack/react-query";
import { AlertTriangle, Inbox, Lock, RotateCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/utils";

export function LoadingState({
  rows = 5,
  className,
}: {
  rows?: number;
  className?: string;
}) {
  return (
    <div
      className={cn("space-y-3", className)}
      role="status"
      aria-live="polite"
    >
      <span className="sr-only">Wird geladen …</span>
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton
          key={i}
          className="h-12 w-full rounded-xl"
          style={{ opacity: 1 - i * 0.12 }}
        />
      ))}
    </div>
  );
}

export function EmptyState({
  title = "Noch keine Einträge",
  hint,
  icon: Icon = Inbox,
  action,
  className,
}: {
  title?: string;
  hint?: string;
  icon?: React.ComponentType<{ className?: string }>;
  action?: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center rounded-2xl border border-dashed bg-card px-6 py-12 text-center",
        className,
      )}
    >
      <div className="mb-3 grid size-12 place-items-center rounded-full bg-muted">
        <Icon className="size-5 text-muted-foreground" aria-hidden />
      </div>
      <p className="font-medium">{title}</p>
      {hint && (
        <p className="mt-1 max-w-sm text-sm text-muted-foreground">{hint}</p>
      )}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

export function ForbiddenState({ hint }: { hint?: string }) {
  return (
    <div
      className="flex flex-col items-center rounded-2xl border bg-card px-6 py-12 text-center"
      role="alert"
    >
      <div className="mb-3 grid size-12 place-items-center rounded-full bg-warning-soft">
        <Lock className="size-5 text-warning" aria-hidden />
      </div>
      <p className="font-medium">Kein Zugriff</p>
      <p className="mt-1 max-w-sm text-sm text-muted-foreground">
        {hint ??
          "Für diesen Bereich fehlt Ihrer Rolle die Berechtigung. Wenden Sie sich bei Bedarf an Ihre Administration."}
      </p>
    </div>
  );
}

export function ErrorState({
  error,
  onRetry,
}: {
  error: unknown;
  onRetry?: () => void;
}) {
  const e = error instanceof ApiError ? error : null;
  if (e?.forbidden) return <ForbiddenState hint={e.message} />;
  if (e?.status === 404)
    return (
      <EmptyState
        title="Nicht gefunden"
        hint="Der Eintrag existiert nicht oder gehört nicht zu Ihrem Konto."
      />
    );
  return (
    <div
      role="alert"
      className="flex flex-col items-center rounded-2xl border border-destructive/30 bg-destructive-soft px-6 py-10 text-center"
    >
      <AlertTriangle className="mb-3 size-6 text-destructive" aria-hidden />
      <p className="font-medium">
        {e?.message ?? "Die Daten konnten nicht geladen werden."}
      </p>
      <p className="mt-1 max-w-md text-sm text-muted-foreground">
        Bitte versuchen Sie es erneut. Besteht das Problem weiter, melden Sie
        sich beim Support.
      </p>
      {onRetry && (
        <Button variant="outline" className="mt-4" onClick={onRetry}>
          <RotateCw /> Erneut versuchen
        </Button>
      )}
    </div>
  );
}

/** Rendert die vier Zustände (laden, Fehler/403, leer, Daten) einer Abfrage einheitlich. */
export function QueryView<T>({
  query,
  children,
  empty,
  isEmpty,
  loading,
}: {
  query: UseQueryResult<T>;
  children: (data: T) => React.ReactNode;
  empty?: React.ReactNode;
  isEmpty?: (data: T) => boolean;
  loading?: React.ReactNode;
}) {
  if (query.isPending) return <>{loading ?? <LoadingState />}</>;
  if (query.isError)
    return <ErrorState error={query.error} onRetry={() => query.refetch()} />;
  const data = query.data as T;
  const emptyCheck =
    isEmpty ??
    ((d: T) =>
      Array.isArray(d)
        ? d.length === 0
        : d && typeof d === "object" && "items" in d
          ? (d as { items: unknown[] }).items.length === 0
          : false);
  if (emptyCheck(data)) return <>{empty ?? <EmptyState />}</>;
  return <>{children(data)}</>;
}
