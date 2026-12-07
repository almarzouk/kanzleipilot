"use client";

import { FileSpreadsheet, Plus } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import { DataTable, Toolbar, useListParams } from "@/components/app/data-table";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { Money, PageHeader, ToneBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import type { S } from "@/lib/api";
import { fmtDate, fmtDateTime, number } from "@/lib/format";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ListDatevExportsRow">;

function Exports() {
  const can = useCan();
  const lp = useListParams();
  const list = useList<Row>("exports", "/exports", {
    page: lp.page,
    per_page: 25,
    client_id: lp.get("client_id"),
  });
  if (!can("datev.export")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="DATEV-Export"
        description="Buchungsstapel im DATEV-Format (EXTF). Ein Export ist unveränderlich; Korrekturen erzeugen einen neuen Export, der den alten ersetzt."
        actions={
          <Button asChild>
            <Link href="/export/neu">
              <Plus /> Neuer Export
            </Link>
          </Button>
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
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={FileSpreadsheet} title="Noch keine Exporte" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="DATEV-Exporte"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              href={(r) => `/export/${r.id}`}
              columns={[
                {
                  key: "client",
                  header: "Mandant",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.client_name}</span>
                      <span className="text-xs font-normal text-muted-foreground">
                        Nr. {r.client_no}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "period",
                  header: "Zeitraum",
                  cell: (r) =>
                    `${fmtDate(r.period_from)} – ${fmtDate(r.period_to)}`,
                },
                {
                  key: "n",
                  header: "Buchungen",
                  align: "right",
                  cell: (r) => number(r.entry_count),
                },
                {
                  key: "sum",
                  header: "Summe",
                  align: "right",
                  cell: (r) => <Money cents={r.total_cents} />,
                },
                {
                  key: "by",
                  header: "Erstellt",
                  hideOnMobile: true,
                  cell: (r) =>
                    `${r.created_by_name} · ${fmtDateTime(r.created_at)}`,
                },
                {
                  key: "s",
                  header: "Art",
                  cell: (r) =>
                    r.supersedes ? (
                      <ToneBadge tone="info">Korrektur</ToneBadge>
                    ) : (
                      <ToneBadge tone="neutral">Original</ToneBadge>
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

export default function Page() {
  return (
    <Suspense>
      <Exports />
    </Suspense>
  );
}
