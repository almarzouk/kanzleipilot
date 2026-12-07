"use client";

import { Plus, Receipt } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import {
  DataTable,
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { Money, PageHeader, Stat, StatusBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import type { S } from "@/lib/api";
import { fmtDate, money } from "@/lib/format";
import { FEE_STATUS } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ListFeeInvoicesRow">;

function Fees() {
  const can = useCan();
  const lp = useListParams();
  const list = useList<Row>("fees", "/fee-invoices", {
    page: lp.page,
    per_page: 25,
    status: lp.get("status"),
    client_id: lp.get("client_id"),
  });
  if (!can("fees.manage"))
    return (
      <ForbiddenState hint="Honorarrechnungen erstellt die Mandatsleitung." />
    );
  return (
    <>
      <PageHeader
        title="Honorar"
        description="Rechnungen nach StBVV aus Pauschalen und erfassten Zeiten. Gestellte Rechnungen werden nicht geändert, sondern storniert."
        actions={
          <Button asChild>
            <Link href="/honorar/neu">
              <Plus /> Rechnung
            </Link>
          </Button>
        }
      />
      {list.data && (
        <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
          <Stat
            label="Offene Forderungen"
            value={money((list.data as S<"FeeInvoicePage">).outstanding_cents)}
            tone="warning"
            icon={Receipt}
          />
        </div>
      )}
      <Toolbar>
        <FilterSelect
          label="Status"
          emptyLabel="Alle Status"
          value={lp.get("status")}
          onChange={(v) => lp.set({ status: v })}
          options={Object.entries(FEE_STATUS).map(([value, s]) => ({
            value,
            label: s.label,
          }))}
        />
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
        empty={<EmptyState icon={Receipt} title="Keine Rechnungen" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="Honorarrechnungen"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              href={(r) => `/honorar/${r.id}`}
              columns={[
                {
                  key: "n",
                  header: "Rechnung",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span className="tabular">{r.invoice_no}</span>
                      <span className="text-xs font-normal text-muted-foreground">
                        {r.client_name}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "i",
                  header: "Datum",
                  cell: (r) => fmtDate(r.issued_on),
                },
                { key: "d", header: "Fällig", cell: (r) => fmtDate(r.due_on) },
                {
                  key: "g",
                  header: "Brutto",
                  align: "right",
                  cell: (r) => <Money cents={r.gross_cents} />,
                },
                {
                  key: "s",
                  header: "Status",
                  cell: (r) => (
                    <StatusBadge map={FEE_STATUS} value={r.status} />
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
      <Fees />
    </Suspense>
  );
}
