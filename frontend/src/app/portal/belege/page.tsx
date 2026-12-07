"use client";

import { Inbox } from "lucide-react";
import { Suspense } from "react";
import { SearchBox, Toolbar, useListParams } from "@/components/app/data-table";
import { PagedFooter } from "@/components/app/kp";
import { PageHeader, Panel } from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import {
  DocumentsTable,
  UploadBox,
  type DocRow,
} from "@/components/documents/documents";
import { useList } from "@/lib/queries";

function MyDocuments() {
  const lp = useListParams();
  const list = useList<DocRow>("documents", "/documents", {
    page: lp.page,
    per_page: 20,
    q: lp.get("q"),
  });
  return (
    <>
      <PageHeader
        title="Meine Belege"
        description="Alles, was Sie uns geschickt haben, mit aktuellem Bearbeitungsstand."
      />
      <Panel className="mb-6">
        <UploadBox portal />
      </Panel>
      <Toolbar>
        <SearchBox
          value={lp.get("q")}
          onChange={(v) => lp.set({ q: v })}
          placeholder="Lieferant oder Titel …"
        />
      </Toolbar>
      <QueryView
        query={list}
        empty={
          <EmptyState
            icon={Inbox}
            title="Noch keine Belege"
            hint="Laden Sie oben Ihre ersten Belege hoch."
          />
        }
      >
        {(p) => (
          <>
            <DocumentsTable
              rows={p.items ?? []}
              base="/portal/belege"
              showClient={false}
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
      <MyDocuments />
    </Suspense>
  );
}
