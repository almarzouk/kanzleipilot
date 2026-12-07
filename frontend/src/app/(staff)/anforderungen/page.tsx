"use client";

import { FileInput, Plus } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import {
  DataTable,
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader, ProgressBar, StatusBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import type { S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { REQUEST_STATUS } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ListDocumentRequestsRow">;

function Requests() {
  const can = useCan();
  const lp = useListParams();
  const list = useList<Row>("requests", "/document-requests", {
    page: lp.page,
    per_page: 25,
    status: lp.get("status"),
    client_id: lp.get("client_id"),
  });
  if (!can("requests.manage")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Unterlagen-Anforderungen"
        description="Checklisten, die Mandanten im Portal abarbeiten. Jeder Upload hakt den passenden Punkt ab."
        actions={
          <Button asChild>
            <Link href="/anforderungen/neu">
              <Plus /> Anforderung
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
          options={Object.entries(REQUEST_STATUS).map(([value, s]) => ({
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
        empty={<EmptyState icon={FileInput} title="Keine Anforderungen" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="Anforderungen"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              href={(r) => `/anforderungen/${r.id}`}
              columns={[
                {
                  key: "t",
                  header: "Anforderung",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.title}</span>
                      <span className="text-xs font-normal text-muted-foreground">
                        {r.client_name}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "prog",
                  header: "Fortschritt",
                  cell: (r) => (
                    <span className="flex w-40 items-center gap-2">
                      <ProgressBar
                        value={
                          r.item_count ? r.fulfilled_count / r.item_count : 0
                        }
                        label={`${r.fulfilled_count} von ${r.item_count}`}
                      />
                      <span className="text-xs tabular text-muted-foreground">
                        {r.fulfilled_count}/{r.item_count}
                      </span>
                    </span>
                  ),
                },
                { key: "due", header: "Bis", cell: (r) => fmtDate(r.due_on) },
                {
                  key: "s",
                  header: "Status",
                  cell: (r) => (
                    <StatusBadge map={REQUEST_STATUS} value={r.status} />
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
      <Requests />
    </Suspense>
  );
}
