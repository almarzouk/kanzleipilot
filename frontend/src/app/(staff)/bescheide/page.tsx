"use client";

import { Plus, ScrollText } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import {
  DataTable,
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader, StatusBadge, ToneBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import type { S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { ASSESSMENT_STATUS, TAX_TYPE } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ListAssessmentsRow">;

function Assessments() {
  const can = useCan();
  const lp = useListParams();
  const list = useList<Row>("assessments", "/assessments", {
    page: lp.page,
    per_page: 25,
    status: lp.get("status"),
    client_id: lp.get("client_id"),
  });
  if (!can("assessments.manage")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Steuerbescheide"
        description="Bescheide werden automatisch mit der Erklärung verglichen. Die Einspruchsfrist beträgt einen Monat ab Bekanntgabe."
        actions={
          <Button asChild>
            <Link href="/bescheide/neu">
              <Plus /> Bescheid erfassen
            </Link>
          </Button>
        }
      />
      <Toolbar>
        <FilterSelect
          label="Status"
          emptyLabel="Alle Status"
          value={lp.get("status")}
          onChange={(v) => lp.set({ status: v })}
          options={Object.entries(ASSESSMENT_STATUS).map(([value, s]) => ({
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
        empty={<EmptyState icon={ScrollText} title="Keine Bescheide" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="Steuerbescheide"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              href={(r) => `/bescheide/${r.id}`}
              columns={[
                {
                  key: "c",
                  header: "Bescheid",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>
                        {TAX_TYPE[r.tax_type] ?? r.tax_type} {r.tax_year}
                      </span>
                      <span className="text-xs font-normal text-muted-foreground">
                        {r.client_name}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "i",
                  header: "Bescheid vom",
                  cell: (r) => fmtDate(r.issued_on),
                },
                {
                  key: "o",
                  header: "Einspruch bis",
                  cell: (r) => (
                    <span
                      className={
                        new Date(r.objection_due) < new Date()
                          ? "text-muted-foreground"
                          : "font-medium"
                      }
                    >
                      {fmtDate(r.objection_due)}
                    </span>
                  ),
                },
                {
                  key: "d",
                  header: "Abweichungen",
                  align: "right",
                  cell: (r) =>
                    r.diff_count ? (
                      <ToneBadge tone="warning">{r.diff_count}</ToneBadge>
                    ) : (
                      <ToneBadge tone="success">keine</ToneBadge>
                    ),
                },
                {
                  key: "s",
                  header: "Status",
                  cell: (r) => (
                    <StatusBadge map={ASSESSMENT_STATUS} value={r.status} />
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
      <Assessments />
    </Suspense>
  );
}
