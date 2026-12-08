"use client";

import { useQuery } from "@tanstack/react-query";
import { Activity } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import { BarChart } from "@/components/app/bar-chart";
import {
  DataTable,
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { AiBadge, ClientSelect, PagedFooter } from "@/components/app/kp";
import {
  PageHeader,
  Panel,
  ProgressBar,
  Stat,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { UrlTabs, useTab } from "@/components/app/url-tabs";
import { api, type S } from "@/lib/api";
import { fmtDateTime, money, number, percent } from "@/lib/format";
import { AI_KIND, AI_OUTCOME } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ListAIAuditRow">;
const microToCents = (m: number) => m / 1_000_000;

function subjectLink(r: Row) {
  switch (r.subject_type) {
    case "document":
      return `/belege/${r.subject_id}`;
    case "letter_draft":
      return `/schreiben/${r.subject_id}`;
    case "assessment":
      return `/bescheide/${r.subject_id}`;
    default:
      return null;
  }
}

function Audit() {
  const lp = useListParams();
  const list = useList<Row>("ai-audit", "/ai/audit", {
    page: lp.page,
    per_page: 25,
    kind: lp.get("kind"),
    outcome: lp.get("outcome"),
    client_id: lp.get("client_id"),
  });
  return (
    <>
      <Toolbar>
        <FilterSelect
          label="Art"
          emptyLabel="Alle Arten"
          value={lp.get("kind")}
          onChange={(v) => lp.set({ kind: v })}
          options={Object.entries(AI_KIND).map(([value, label]) => ({
            value,
            label,
          }))}
        />
        <FilterSelect
          label="Ergebnis"
          emptyLabel="Alle Ergebnisse"
          value={lp.get("outcome")}
          onChange={(v) => lp.set({ outcome: v })}
          options={Object.entries(AI_OUTCOME).map(([value, s]) => ({
            value,
            label: s.label,
          }))}
        />
        <div className="sm:w-64">
          <ClientSelect
            allowAll
            value={lp.get("client_id")}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={Activity} title="Keine Einträge" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="KI-Protokoll"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              columns={[
                {
                  key: "t",
                  header: "Zeit",
                  cell: (r) => (
                    <span className="tabular">{fmtDateTime(r.created_at)}</span>
                  ),
                },
                {
                  key: "s",
                  header: "Vorgang",
                  primary: true,
                  cell: (r) => {
                    const href = subjectLink(r);
                    return (
                      <span className="flex flex-col">
                        <span className="flex items-center gap-1.5">
                          <AiBadge label={AI_KIND[r.kind] ?? r.kind} />
                          {href ? (
                            <Link
                              href={href}
                              className="truncate hover:underline"
                            >
                              {r.summary}
                            </Link>
                          ) : (
                            <span className="truncate">{r.summary}</span>
                          )}
                        </span>
                        <span className="text-xs text-muted-foreground">
                          {r.client_name || "Kanzlei"}
                        </span>
                      </span>
                    );
                  },
                },
                {
                  key: "m",
                  header: "Modell",
                  hideOnMobile: true,
                  cell: (r) => (
                    <span className="text-xs text-muted-foreground">
                      {r.provider} · {r.model}
                    </span>
                  ),
                },
                {
                  key: "c",
                  header: "Sicherheit",
                  align: "right",
                  cell: (r) =>
                    r.confidence != null ? percent(r.confidence) : "–",
                },
                {
                  key: "o",
                  header: "Ergebnis",
                  cell: (r) => (
                    <span className="flex flex-col gap-0.5">
                      <StatusBadge map={AI_OUTCOME} value={r.outcome} />
                      {r.decided_by_name && (
                        <span className="text-xs text-muted-foreground">
                          {r.decided_by_name}
                        </span>
                      )}
                    </span>
                  ),
                },
              ]}
            />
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

function Insights() {
  const q = useQuery({
    queryKey: ["ai-insights"],
    queryFn: () =>
      api<S<"AIInsights">>("/ai/insights", { query: { days: 30 } }),
  });
  return (
    <QueryView query={q}>
      {(d) => {
        const days = new Map<string, number>();
        let calls = 0;
        let tokens = 0;
        for (const r of d.daily ?? []) {
          const k = r.day.slice(0, 10);
          days.set(k, (days.get(k) ?? 0) + microToCents(r.cost_microcents));
          calls += r.calls;
          tokens += r.input_tokens + r.output_tokens;
        }
        const total = [...days.values()].reduce((a, b) => a + b, 0);
        const chart = [...days.entries()]
          .sort()
          .map(([k, v]) => ({
            label: new Date(k).toLocaleDateString("de-DE"),
            short: new Date(k).toLocaleDateString("de-DE", {
              day: "2-digit",
              month: "2-digit",
            }),
            value: v,
          }));
        const quality = d.quality ?? [];
        return (
          <div className="space-y-6">
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
              <Stat
                label="Übernahmequote"
                value={percent(d.acceptance_rate)}
                hint="ohne Korrektur übernommen"
                tone="success"
              />
              <Stat label="Modellaufrufe 30 Tage" value={number(calls)} />
              <Stat label="Tokens 30 Tage" value={number(tokens)} />
              <Stat label="Kosten 30 Tage" value={money(total)} />
            </div>
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.4fr_1fr]">
              <Panel
                title="Kosten pro Tag"
                description="Externe Sprachmodelle; lokale Erkennung und Regeln kosten nichts."
              >
                {chart.length ? (
                  <BarChart
                    data={chart}
                    format={(v) => money(v)}
                    title="KI-Kosten pro Tag"
                    valueLabel="Kosten"
                  />
                ) : (
                  <EmptyState
                    title="Keine Modellaufrufe"
                    hint="Im Demo-Betrieb läuft alles lokal ohne Sprachmodell."
                  />
                )}
              </Panel>
              <Panel title="Budget heute">
                <p className="mb-2 text-sm">
                  <b className="tabular">{money(d.budget.spent_cents)}</b> von{" "}
                  {money(d.budget.budget_cents)}
                </p>
                <ProgressBar
                  value={
                    d.budget.budget_cents
                      ? d.budget.spent_cents / d.budget.budget_cents
                      : 0
                  }
                  label="KI-Budget"
                />
                <p className="mt-3 text-sm text-muted-foreground">
                  {d.budget.allowed
                    ? "Modellaufrufe erlaubt."
                    : (d.budget.reason ?? "Pausiert.")}{" "}
                  Automatische Verarbeitung:{" "}
                  {d.budget.auto_processing ? "an" : "aus"}.
                </p>
                {(d.by_operation ?? []).length > 0 && (
                  <ul className="mt-4 divide-y border-t text-sm">
                    {(d.by_operation ?? []).map((o) => (
                      <li
                        key={o.operation}
                        className="flex justify-between py-2"
                      >
                        <span>{o.operation}</span>
                        <span className="tabular text-muted-foreground">
                          {number(o.calls)} ·{" "}
                          {money(microToCents(o.cost_microcents))}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </Panel>
            </div>
            <Panel
              title="Qualität je Vorgang"
              description="Wie oft Menschen KI-Ergebnisse übernehmen, korrigieren oder verwerfen."
              bodyClassName="p-0"
            >
              {quality.length ? (
                <ul className="divide-y text-sm">
                  {quality.map((r) => (
                    <li
                      key={`${r.kind}-${r.outcome}`}
                      className="flex flex-wrap items-center justify-between gap-2 px-5 py-2.5"
                    >
                      <span className="flex items-center gap-2">
                        {AI_KIND[r.kind] ?? r.kind}{" "}
                        <StatusBadge map={AI_OUTCOME} value={r.outcome} />
                      </span>
                      <span className="flex items-center gap-3 text-muted-foreground tabular">
                        {number(r.n)}{" "}
                        <ToneBadge tone="neutral">
                          Ø {percent(r.avg_confidence)}
                        </ToneBadge>
                      </span>
                    </li>
                  ))}
                </ul>
              ) : (
                <EmptyState title="Noch keine Daten" className="m-5" />
              )}
            </Panel>
          </div>
        );
      }}
    </QueryView>
  );
}

function AiLog() {
  const can = useCan();
  const tab = useTab(["protokoll", "auswertung"]);
  if (!can("ai_audit.read")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="KI-Protokoll"
        description="Jede KI-Ausgabe mit Modell, Sicherheit und menschlicher Entscheidung. Nachvollziehbarkeit nach GoBD und EU AI Act."
      />
      <UrlTabs
        current={tab}
        tabs={[
          { value: "protokoll", label: "Protokoll" },
          { value: "auswertung", label: "Auswertung & Kosten" },
        ]}
      />
      {tab === "protokoll" ? <Audit /> : <Insights />}
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <AiLog />
    </Suspense>
  );
}
