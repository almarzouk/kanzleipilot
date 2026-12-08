"use client";

import { useQuery } from "@tanstack/react-query";
import { FileInput, ListChecks } from "lucide-react";
import Link from "next/link";
import {
  PageHeader,
  Panel,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { api, type S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { PRIORITY } from "@/lib/labels";

export default function PortalTasks() {
  const q = useQuery({
    queryKey: ["portal", "home"],
    queryFn: () => api<S<"PortalHome">>("/portal/home"),
  });
  return (
    <>
      <PageHeader
        title="Meine Aufgaben"
        description="Unterlagen, die wir benötigen, und Aufgaben Ihrer Kanzlei für Sie."
      />
      <QueryView query={q}>
        {(h) => (
          <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-2">
            <Panel title="Unterlagen-Anforderungen" bodyClassName="p-0">
              {(h.requests ?? []).length ? (
                <ul className="divide-y">
                  {(h.requests ?? []).map((r) => (
                    <li key={r.id}>
                      <Link
                        href={`/portal/anforderungen/${r.id}`}
                        className="flex items-center justify-between gap-3 px-5 py-4 hover:bg-accent"
                      >
                        <span className="flex items-center gap-3">
                          <FileInput
                            className="size-4 text-warning"
                            aria-hidden
                          />
                          <span>
                            <span className="block font-medium">{r.title}</span>
                            <span className="text-xs text-muted-foreground">
                              {r.due_on
                                ? `bis ${fmtDate(r.due_on)}`
                                : "ohne Frist"}
                            </span>
                          </span>
                        </span>
                        <ToneBadge tone="warning">
                          {r.open_items} offen
                        </ToneBadge>
                      </Link>
                    </li>
                  ))}
                </ul>
              ) : (
                <EmptyState
                  title="Keine offenen Anforderungen"
                  className="m-5"
                />
              )}
            </Panel>
            <Panel title="Aufgaben" bodyClassName="p-0">
              {(h.tasks ?? []).length ? (
                <ul className="divide-y">
                  {(h.tasks ?? []).map((t) => (
                    <li
                      key={t.id}
                      className="flex items-start justify-between gap-3 px-5 py-4"
                    >
                      <span className="flex items-start gap-3">
                        <ListChecks
                          className="mt-0.5 size-4 text-primary"
                          aria-hidden
                        />
                        <span>
                          <span className="block font-medium">{t.title}</span>
                          {t.description && (
                            <span className="block text-sm text-muted-foreground">
                              {t.description}
                            </span>
                          )}
                          <span className="text-xs text-muted-foreground">
                            {t.due_on
                              ? `bis ${fmtDate(t.due_on)}`
                              : "ohne Frist"}
                          </span>
                        </span>
                      </span>
                      <StatusBadge map={PRIORITY} value={t.priority} />
                    </li>
                  ))}
                </ul>
              ) : (
                <EmptyState title="Keine offenen Aufgaben" className="m-5" />
              )}
            </Panel>
          </div>
        )}
      </QueryView>
    </>
  );
}
