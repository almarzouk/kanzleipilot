"use client";

import { useQuery } from "@tanstack/react-query";
import { AlertTriangle, FileSpreadsheet } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { DataTable } from "@/components/app/data-table";
import { Field, useAction } from "@/components/app/form";
import { ClientSelect } from "@/components/app/kp";
import { Money, PageHeader, Panel } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import { fmtDate, number } from "@/lib/format";
import { useCan } from "@/lib/session";

function monthBounds() {
  const d = new Date();
  const first = new Date(Date.UTC(d.getFullYear(), d.getMonth() - 1, 1));
  const last = new Date(Date.UTC(d.getFullYear(), d.getMonth(), 0));
  return [
    first.toISOString().slice(0, 10),
    last.toISOString().slice(0, 10),
  ] as const;
}

export default function NewExport() {
  const can = useCan();
  const router = useRouter();
  const [b0, b1] = monthBounds();
  const [client, setClient] = useState("");
  const [from, setFrom] = useState(b0);
  const [to, setTo] = useState(b1);
  const preview = useQuery({
    queryKey: ["exports", "preview", client, from, to],
    queryFn: () =>
      api<S<"ExportPreview">>("/exports/preview", {
        query: { client_id: client, period_from: from, period_to: to },
      }),
    enabled: !!client && !!from && !!to,
  });
  const create = useAction(
    () =>
      api<S<"DatevExport">>("/exports", {
        method: "POST",
        body: { client_id: client, period_from: from, period_to: to },
      }),
    {
      success: "Export erstellt und festgeschrieben.",
      invalidate: [["exports"], ["bookings"], ["documents"]],
      onSuccess: (e) => router.push(`/export/${e.id}`),
    },
  );
  if (!can("datev.export")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Neuer DATEV-Export"
        back={{ href: "/export", label: "DATEV-Export" }}
        description="Es werden nur freigegebene, noch nicht exportierte Buchungen übernommen."
      />
      <Panel className="mb-6">
        <div className="grid gap-4 sm:grid-cols-3">
          <Field label="Mandant" htmlFor="ex-c" required>
            <ClientSelect id="ex-c" value={client} onChange={setClient} />
          </Field>
          <Field label="Von" htmlFor="ex-f" required>
            <Input
              id="ex-f"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
            />
          </Field>
          <Field label="Bis" htmlFor="ex-t" required>
            <Input
              id="ex-t"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
            />
          </Field>
        </div>
      </Panel>
      {!client ? (
        <EmptyState
          icon={FileSpreadsheet}
          title="Mandant wählen"
          hint="Danach sehen Sie eine Vorschau der Buchungen."
        />
      ) : (
        <QueryView query={preview}>
          {(p) => (
            <div className="space-y-4">
              {p.open_reviews > 0 && (
                <div
                  role="status"
                  className="flex items-start gap-3 rounded-2xl border border-warning/30 bg-warning-soft p-4 text-sm"
                >
                  <AlertTriangle
                    className="mt-0.5 size-4 shrink-0 text-warning"
                    aria-hidden
                  />
                  <p>
                    {number(p.open_reviews)} Vorschläge dieses Mandanten sind
                    noch nicht geprüft und fehlen im Export.{" "}
                    <Link
                      className="font-medium underline"
                      href={`/pruefung?client_id=${client}`}
                    >
                      Zur Prüfung
                    </Link>
                  </p>
                </div>
              )}
              <div className="flex flex-col gap-3 rounded-2xl border bg-card p-4 sm:flex-row sm:items-center sm:justify-between">
                <p className="text-sm">
                  <b className="tabular">{number(p.entries?.length ?? 0)}</b>{" "}
                  Buchungen · Summe <Money cents={p.total_cents} strong />
                </p>
                <Button
                  onClick={() => create.mutate()}
                  disabled={!p.entries?.length || create.isPending}
                >
                  <FileSpreadsheet /> Export erstellen und festschreiben
                </Button>
              </div>
              {p.entries?.length ? (
                <DataTable<S<"BookingEntry">>
                  caption="Vorschau"
                  dense
                  rows={p.entries}
                  rowKey={(r) => r.id}
                  columns={[
                    {
                      key: "d",
                      header: "Datum",
                      cell: (r) => fmtDate(r.booking_date),
                    },
                    {
                      key: "t",
                      header: "Buchungstext",
                      primary: true,
                      cell: (r) => r.booking_text,
                    },
                    {
                      key: "k",
                      header: "Konto",
                      cell: (r) => r.account_number,
                    },
                    {
                      key: "g",
                      header: "Gegenkonto",
                      cell: (r) => r.contra_account,
                    },
                    { key: "bu", header: "BU", cell: (r) => r.tax_key },
                    {
                      key: "a",
                      header: "Betrag",
                      align: "right",
                      cell: (r) => <Money cents={r.amount_cents} />,
                    },
                  ]}
                />
              ) : (
                <EmptyState
                  title="Keine exportierbaren Buchungen"
                  hint="Im Zeitraum gibt es keine freigegebenen, offenen Buchungen."
                />
              )}
            </div>
          )}
        </QueryView>
      )}
    </>
  );
}
