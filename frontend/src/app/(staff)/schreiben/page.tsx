"use client";

import { FileText } from "lucide-react";
import { Suspense } from "react";
import {
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import {
  LettersTable,
  NewLetter,
  type LetterRow,
} from "@/components/messages/letters";
import { LETTER_KIND, LETTER_STATUS } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

function Letters() {
  const can = useCan();
  const lp = useListParams();
  const list = useList<LetterRow>("letters", "/letters", {
    page: lp.page,
    per_page: 25,
    status: lp.get("status"),
    kind: lp.get("kind"),
    client_id: lp.get("client_id"),
  });
  if (!can("letters.draft")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Schreiben"
        description="Entwürfe für Mandantenschreiben, Anforderungen und Einsprüche. Jeder Versand braucht eine Freigabe."
        actions={<NewLetter />}
      />
      <Toolbar>
        <FilterSelect
          label="Status"
          emptyLabel="Alle Status"
          value={lp.get("status")}
          onChange={(v) => lp.set({ status: v })}
          options={Object.entries(LETTER_STATUS).map(([value, s]) => ({
            value,
            label: s.label,
          }))}
        />
        <FilterSelect
          label="Art"
          emptyLabel="Alle Arten"
          value={lp.get("kind")}
          onChange={(v) => lp.set({ kind: v })}
          options={Object.entries(LETTER_KIND).map(([value, label]) => ({
            value,
            label,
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
        empty={<EmptyState icon={FileText} title="Keine Schreiben" />}
      >
        {(p) => (
          <>
            <LettersTable rows={p.items ?? []} />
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
      <Letters />
    </Suspense>
  );
}
