"use client";

import { useQuery } from "@tanstack/react-query";
import {
  CalendarClock,
  ClipboardCheck,
  FileText,
  Inbox,
  ListTodo,
  Mail,
  ScrollText,
  Upload,
} from "lucide-react";
import Link from "next/link";
import { BarChart } from "@/components/app/bar-chart";
import { ConfidenceBar } from "@/components/app/kp";
import {
  Money,
  PageHeader,
  Panel,
  ProgressBar,
  Stat,
  StatusBadge,
} from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { api, type Paged, type S } from "@/lib/api";
import { fmtDate, money, number } from "@/lib/format";
import { DEADLINE_STATUS } from "@/lib/labels";
import { useCan, useSession } from "@/lib/session";

export default function Dashboard() {
  const me = useSession();
  const can = useCan();
  const dash = useQuery({
    queryKey: ["dashboard"],
    queryFn: () => api<S<"Dashboard">>("/dashboard"),
  });
  const review = useQuery({
    queryKey: ["review", "top"],
    queryFn: () =>
      api<Paged<S<"ReviewQueueRow">>>("/review-queue", {
        query: { per_page: 6, sort: "confidence" },
      }),
    enabled: can("review.decide"),
  });
  const deadlines = useQuery({
    queryKey: ["deadlines", "next"],
    queryFn: () =>
      api<Paged<S<"ListDeadlinesRow">>>("/deadlines", {
        query: { per_page: 6, status: "open" },
      }),
    enabled: can("deadlines.manage"),
  });
  const hour = new Date().getHours();
  const greet =
    hour < 11 ? "Guten Morgen" : hour < 18 ? "Guten Tag" : "Guten Abend";

  return (
    <>
      <PageHeader
        title={`${greet}, ${me.user.first_name}`}
        description={`${me.firm_name} · Stand ${fmtDate(new Date())}`}
      />
      <QueryView query={dash}>
        {(d) => {
          const c = d.counts;
          const days = (d.uploads_per_day ?? []).map((r) => ({
            label: fmtDate(r.day),
            short: new Date(r.day).toLocaleDateString("de-DE", {
              day: "2-digit",
              month: "2-digit",
            }),
            value: r.n,
          }));
          return (
            <div className="space-y-6">
              <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                {can("review.decide") && (
                  <Stat
                    label="Zu prüfen"
                    value={number(c.open_reviews)}
                    icon={ClipboardCheck}
                    tone="warning"
                    href="/pruefung"
                    hint="Kontierungsvorschläge"
                  />
                )}
                <Stat
                  label="Uploads heute"
                  value={number(c.uploads_today)}
                  icon={Upload}
                  tone="info"
                  href="/belege"
                />
                {can("deadlines.manage") && (
                  <Stat
                    label="Fristen 7 Tage"
                    value={number(c.deadlines_week)}
                    icon={CalendarClock}
                    tone="danger"
                    href="/fristen"
                  />
                )}
                {can("tasks.manage") && (
                  <Stat
                    label="Offene Aufgaben"
                    value={number(c.open_tasks)}
                    icon={ListTodo}
                    tone="primary"
                    href="/aufgaben"
                  />
                )}
                {can("messages.use") && (
                  <Stat
                    label="Ungelesene Nachrichten"
                    value={number(c.unread_messages)}
                    icon={Mail}
                    tone="promo"
                    href="/nachrichten"
                  />
                )}
                {can("letters.draft") && (
                  <Stat
                    label="Schreiben-Entwürfe"
                    value={number(c.drafts)}
                    icon={FileText}
                    tone="ai"
                    href="/schreiben?status=draft"
                  />
                )}
                {can("assessments.manage") && (
                  <Stat
                    label="Bescheide zu prüfen"
                    value={number(c.assessments_to_check)}
                    icon={ScrollText}
                    tone="warning"
                    href="/bescheide"
                  />
                )}
              </div>

              <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.4fr_1fr]">
                <Panel
                  title="Belegeingang"
                  description="Hochgeladene Belege der letzten 14 Tage"
                >
                  {days.length ? (
                    <BarChart
                      data={days}
                      format={(v) => `${number(v)} Belege`}
                      title="Belege pro Tag"
                      valueLabel="Belege"
                    />
                  ) : (
                    <EmptyState title="Keine Uploads" />
                  )}
                </Panel>
                <Panel
                  title="KI-Budget heute"
                  description="Tageslimit für externe Sprachmodelle"
                >
                  <div className="space-y-3">
                    <div className="flex items-baseline justify-between">
                      <span className="text-2xl font-semibold tabular">
                        {money(d.ai.spent_cents)}
                      </span>
                      <span className="text-sm text-muted-foreground">
                        von {money(d.ai.budget_cents)}
                      </span>
                    </div>
                    <ProgressBar
                      value={
                        d.ai.budget_cents
                          ? d.ai.spent_cents / d.ai.budget_cents
                          : 0
                      }
                      tone={
                        d.ai.spent_cents >= d.ai.budget_cents
                          ? "danger"
                          : d.ai.spent_cents > d.ai.budget_cents * 0.8
                            ? "warning"
                            : "primary"
                      }
                      label="Verbrauch KI-Budget"
                    />
                    <p className="text-sm text-muted-foreground">
                      {d.ai.allowed
                        ? "Modellaufrufe sind erlaubt."
                        : (d.ai.reason ?? "Modellaufrufe sind pausiert.")}{" "}
                      Belegerkennung und Regeln laufen immer lokal.
                    </p>
                    {d.queue && d.queue.length > 0 && (
                      <div className="flex flex-wrap gap-2 border-t pt-3 text-xs">
                        {d.queue.map((q) => (
                          <span
                            key={q.status}
                            className="rounded-full bg-muted px-2 py-0.5"
                          >
                            Warteschlange {q.status}:{" "}
                            <b className="tabular">{q.n}</b>
                          </span>
                        ))}
                      </div>
                    )}
                  </div>
                </Panel>
              </div>

              <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-2">
                {can("review.decide") && (
                  <Panel
                    title="Unsicherste Vorschläge"
                    actions={
                      <Link
                        className="text-sm text-primary hover:underline"
                        href="/pruefung"
                      >
                        Alle prüfen
                      </Link>
                    }
                    bodyClassName="p-0"
                  >
                    <QueryView
                      query={review}
                      empty={
                        <EmptyState
                          title="Alles geprüft"
                          hint="Keine offenen Kontierungsvorschläge."
                          icon={Inbox}
                          className="m-5"
                        />
                      }
                    >
                      {(p) => (
                        <ul className="divide-y">
                          {(p.items ?? []).map((r) => (
                            <li key={r.id}>
                              <Link
                                href={`/belege/${r.document_id}`}
                                className="flex items-center gap-3 px-5 py-3 hover:bg-accent"
                              >
                                <span className="min-w-0 flex-1">
                                  <span className="block truncate text-sm font-medium">
                                    {r.supplier || r.document_title}
                                  </span>
                                  <span className="block truncate text-xs text-muted-foreground">
                                    {r.client_name} · {r.account_number}{" "}
                                    {r.account_name}
                                  </span>
                                </span>
                                <Money
                                  cents={r.amount_cents}
                                  className="text-sm"
                                />
                                <ConfidenceBar value={r.confidence} />
                              </Link>
                            </li>
                          ))}
                        </ul>
                      )}
                    </QueryView>
                  </Panel>
                )}
                {can("deadlines.manage") && (
                  <Panel
                    title="Nächste Fristen"
                    actions={
                      <Link
                        className="text-sm text-primary hover:underline"
                        href="/fristen"
                      >
                        Alle Fristen
                      </Link>
                    }
                    bodyClassName="p-0"
                  >
                    <QueryView
                      query={deadlines}
                      empty={
                        <EmptyState
                          title="Keine offenen Fristen"
                          className="m-5"
                        />
                      }
                    >
                      {(p) => (
                        <ul className="divide-y">
                          {(p.items ?? []).map((f) => (
                            <li
                              key={f.id}
                              className="flex items-center gap-3 px-5 py-3"
                            >
                              <span className="w-20 shrink-0 text-sm font-medium tabular sm:w-24">
                                {fmtDate(f.due_on)}
                              </span>
                              <span className="min-w-0 flex-1">
                                <span className="block truncate text-sm">
                                  {f.title}
                                </span>
                                <span className="block truncate text-xs text-muted-foreground">
                                  {f.client_name} · {f.period_label}
                                </span>
                              </span>
                              <StatusBadge
                                map={DEADLINE_STATUS}
                                value={f.status}
                              />
                            </li>
                          ))}
                        </ul>
                      )}
                    </QueryView>
                  </Panel>
                )}
              </div>
            </div>
          );
        }}
      </QueryView>
    </>
  );
}
