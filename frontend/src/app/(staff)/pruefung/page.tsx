"use client";

import { ClipboardCheck, ExternalLink } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import {
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { MimeIcon } from "@/components/documents/documents";
import { SuggestionCard } from "@/components/documents/suggestion";
import type { S } from "@/lib/api";
import { fmtDate, number } from "@/lib/format";
import { DOC_TYPE } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ReviewQueueRow">;

function Review() {
  const can = useCan();
  const lp = useListParams({ sort: "oldest" });
  const q = {
    page: lp.page,
    per_page: 10,
    client_id: lp.get("client_id"),
    sort: lp.get("sort"),
    max_confidence: lp.get("max") || undefined,
  };
  const list = useList<Row>("review", "/review-queue", q);
  if (!can("review.decide"))
    return (
      <ForbiddenState hint="Die Prüfung ist Sachbearbeitung und Beratern vorbehalten." />
    );
  return (
    <>
      <PageHeader
        title="Prüfung"
        description={
          <>
            Jeder Kontierungsvorschlag braucht eine menschliche Freigabe. Erst
            freigegebene Buchungen können nach DATEV exportiert werden.
            {list.data && (
              <span className="ml-1 font-medium text-foreground">
                {number(list.data.total)} offen.
              </span>
            )}
          </>
        }
      />
      <Toolbar>
        <div className="sm:w-72">
          <ClientSelect
            allowAll
            value={lp.get("client_id")}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
        <FilterSelect
          label="Sortierung"
          emptyLabel="Älteste zuerst"
          value={lp.get("sort") === "oldest" ? "" : lp.get("sort")}
          onChange={(v) => lp.set({ sort: v || "oldest" })}
          options={[{ value: "confidence", label: "Unsicherste zuerst" }]}
        />
        <FilterSelect
          label="Sicherheit"
          emptyLabel="Jede Sicherheit"
          value={lp.get("max")}
          onChange={(v) => lp.set({ max: v })}
          options={[
            { value: "0.6", label: "unter 60 %" },
            { value: "0.85", label: "unter 85 %" },
          ]}
        />
      </Toolbar>
      <QueryView
        query={list}
        empty={
          <EmptyState
            icon={ClipboardCheck}
            title="Alles geprüft"
            hint="Für diese Auswahl gibt es keine offenen Vorschläge."
          />
        }
      >
        {(p) => (
          <>
            <ol className="space-y-4">
              {(p.items ?? []).map((r) => (
                <li
                  key={r.id}
                  className="rounded-2xl border bg-card p-4 shadow-[var(--shadow-card)] sm:p-5"
                >
                  <div className="mb-3 flex flex-wrap items-start justify-between gap-2">
                    <div className="flex min-w-0 items-start gap-2">
                      <MimeIcon mime={r.mime_type} />
                      <div className="min-w-0">
                        <p className="truncate font-medium">
                          {r.supplier || r.document_title}
                        </p>
                        <p className="text-xs text-muted-foreground">
                          {r.client_no} · {r.client_name} ·{" "}
                          {DOC_TYPE[r.doc_type] ?? r.doc_type} · eingegangen{" "}
                          {fmtDate(r.document_created_at)}
                        </p>
                      </div>
                    </div>
                    <Link
                      href={`/belege/${r.document_id}`}
                      className="inline-flex items-center gap-1 text-sm text-primary hover:underline"
                    >
                      Beleg öffnen{" "}
                      <ExternalLink className="size-3.5" aria-hidden />
                    </Link>
                  </div>
                  <SuggestionCard s={r} chart={r.chart} canDecide compact />
                </li>
              ))}
            </ol>
            <PagedFooter
              data={p}
              page={lp.page}
              onPage={(n) => lp.set({ page: n }, false)}
            />
          </>
        )}
      </QueryView>
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <Review />
    </Suspense>
  );
}
