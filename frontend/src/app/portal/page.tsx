"use client";

import { useQuery } from "@tanstack/react-query";
import {
  CalendarClock,
  CheckCheck,
  FileInput,
  Inbox,
  ListChecks,
  Mail,
} from "lucide-react";
import Link from "next/link";
import { NoTaxAdvice } from "@/components/app/brand";
import {
  PageHeader,
  Panel,
  Stat,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { UploadBox } from "@/components/documents/documents";
import { api, type S } from "@/lib/api";
import { fmtDate, number } from "@/lib/format";
import { PRIORITY } from "@/lib/labels";
import { useSession } from "@/lib/session";

export default function PortalHome() {
  const me = useSession();
  const q = useQuery({
    queryKey: ["portal", "home"],
    queryFn: () => api<S<"PortalHome">>("/portal/home"),
  });
  return (
    <QueryView query={q}>
      {(h) => (
        <>
          <PageHeader
            title={`Willkommen, ${me.user.first_name}`}
            description={
              <>
                {h.client_name} · Mandantennummer {h.client_no}
                {h.advisor && (
                  <>
                    {" "}
                    · Ihre Ansprechpartnerin / Ihr Ansprechpartner: {h.advisor}
                  </>
                )}
              </>
            }
          />
          <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-5">
            <Stat
              label="Offene Anforderungen"
              value={number(h.counts.open_requests)}
              icon={FileInput}
              tone="warning"
              href="/portal/aufgaben"
            />
            <Stat
              label="Freigaben"
              value={number(h.counts.pending_approvals)}
              icon={CheckCheck}
              tone="primary"
              href="/portal/freigaben"
            />
            <Stat
              label="Ungelesene Nachrichten"
              value={number(h.counts.unread_messages)}
              icon={Mail}
              tone="promo"
              href="/portal/nachrichten"
            />
            <Stat
              label="In Bearbeitung"
              value={number(h.counts.documents_in_progress)}
              icon={Inbox}
              tone="info"
              href="/portal/belege"
            />
            <Stat
              label="Belege dieses Jahr"
              value={number(h.counts.documents_this_year)}
              icon={Inbox}
              href="/portal/belege"
            />
          </div>
          <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.3fr_1fr]">
            <div className="space-y-6">
              <Panel
                title="Belege hochladen"
                description="Rechnungen, Quittungen, Kontoauszüge oder E-Rechnungen. Auf dem Handy direkt mit der Kamera."
              >
                <UploadBox portal />
              </Panel>
              <Panel
                title="Was wir von Ihnen brauchen"
                bodyClassName="p-0"
                actions={
                  <Link
                    className="text-sm text-primary hover:underline"
                    href="/portal/aufgaben"
                  >
                    Alle ansehen
                  </Link>
                }
              >
                {(h.requests ?? []).length || (h.tasks ?? []).length ? (
                  <ul className="divide-y">
                    {(h.requests ?? []).map((r) => (
                      <li key={r.id}>
                        <Link
                          href={`/portal/anforderungen/${r.id}`}
                          className="flex items-center justify-between gap-3 px-5 py-3 hover:bg-accent"
                        >
                          <span className="flex items-center gap-3">
                            <FileInput
                              className="size-4 text-warning"
                              aria-hidden
                            />
                            <span>
                              <span className="block text-sm font-medium">
                                {r.title}
                              </span>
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
                    {(h.tasks ?? []).map((t) => (
                      <li
                        key={t.id}
                        className="flex items-center justify-between gap-3 px-5 py-3"
                      >
                        <span className="flex items-center gap-3">
                          <ListChecks
                            className="size-4 text-primary"
                            aria-hidden
                          />
                          <span>
                            <span className="block text-sm font-medium">
                              {t.title}
                            </span>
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
                  <EmptyState
                    title="Alles erledigt"
                    hint="Aktuell brauchen wir nichts von Ihnen. Danke!"
                    className="m-5"
                  />
                )}
              </Panel>
            </div>
            <div className="space-y-6">
              <Panel title="Ihre nächsten Steuertermine" bodyClassName="p-0">
                {(h.deadlines ?? []).length ? (
                  <ul className="divide-y">
                    {(h.deadlines ?? []).map((d) => (
                      <li
                        key={d.id}
                        className="flex items-center gap-3 px-5 py-3 text-sm"
                      >
                        <CalendarClock
                          className="size-4 shrink-0 text-muted-foreground"
                          aria-hidden
                        />
                        <span className="w-24 shrink-0 font-medium tabular">
                          {fmtDate(d.due_on)}
                        </span>
                        <span className="min-w-0 truncate">
                          {d.title}{" "}
                          {d.period_label && (
                            <span className="text-muted-foreground">
                              · {d.period_label}
                            </span>
                          )}
                        </span>
                      </li>
                    ))}
                  </ul>
                ) : (
                  <EmptyState
                    title="Keine Termine in nächster Zeit"
                    className="m-5"
                  />
                )}
              </Panel>
              <Panel title="So arbeiten wir mit KI">
                <p className="text-sm text-muted-foreground">
                  Ihre Belege werden automatisch gelesen und vorkontiert. Jede
                  Buchung prüft und gibt ein Mensch in der Kanzlei frei, bevor
                  sie an DATEV geht.
                </p>
                <NoTaxAdvice className="mt-2" />
                <Link
                  href="/ki-hinweise"
                  className="mt-2 inline-block text-sm text-primary hover:underline"
                >
                  Mehr zu KI und Datenschutz
                </Link>
              </Panel>
            </div>
          </div>
        </>
      )}
    </QueryView>
  );
}
