"use client";

import Link from "next/link";
import { usePathname, useSearchParams } from "next/navigation";
import { cn } from "@/lib/utils";

/** Reiter, deren Auswahl in der URL steht (?tab=…), damit Links und „Zurück“ funktionieren */
export function useTab(tabs: readonly string[], key = "tab") {
  const sp = useSearchParams();
  const t = sp.get(key);
  return t && tabs.includes(t) ? t : tabs[0]!;
}

export function UrlTabs({
  tabs,
  current,
  param = "tab",
  className,
}: {
  tabs: { value: string; label: string; count?: number }[];
  current: string;
  param?: string;
  className?: string;
}) {
  const pathname = usePathname();
  return (
    <nav
      aria-label="Ansicht"
      className={cn(
        "mb-5 inline-flex flex-wrap gap-1 rounded-xl border bg-card p-1",
        className,
      )}
    >
      {tabs.map((t, i) => (
        <Link
          key={t.value}
          href={i === 0 ? pathname : `${pathname}?${param}=${t.value}`}
          aria-current={t.value === current ? "page" : undefined}
          scroll={false}
          className={cn(
            "rounded-lg px-3 py-1.5 text-sm transition-colors",
            t.value === current
              ? "bg-primary-soft font-medium text-primary"
              : "text-muted-foreground hover:bg-accent hover:text-foreground",
          )}
        >
          {t.label}
          {t.count != null && (
            <span className="ml-1.5 text-xs tabular">{t.count}</span>
          )}
        </Link>
      ))}
    </nav>
  );
}
