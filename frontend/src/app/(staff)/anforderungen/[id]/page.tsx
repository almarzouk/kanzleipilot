"use client";

import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Circle, XCircle } from "lucide-react";
import Link from "next/link";
import { use } from "react";
import { ActionDialog, useAction } from "@/components/app/form";
import {
  KeyValues,
  PageHeader,
  Panel,
  ProgressBar,
  StatusBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { api, type S } from "@/lib/api";
import { fmtDate, fmtDateTime } from "@/lib/format";
import { DOC_TYPE, REQUEST_STATUS } from "@/lib/labels";

export default function RequestDetail({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const q = useQuery({
    queryKey: ["requests", "one", id],
    queryFn: () => api<S<"DocumentRequestDetail">>(`/document-requests/${id}`),
  });
  const cancel = useAction(
    () => api(`/document-requests/${id}/cancel`, { method: "POST" }),
    { success: "Anforderung zurückgezogen.", invalidate: [["requests"]] },
  );
  return (
    <QueryView query={q}>
      {(d) => {
        const r = d.request;
        const items = d.items ?? [];
        const done = items.filter((i) => i.fulfilled_at).length;
        return (
          <>
            <PageHeader
              title={r.title}
              back={{ href: "/anforderungen", label: "Anforderungen" }}
              meta={
                <>
                  <StatusBadge map={REQUEST_STATUS} value={r.status} />
                  <Link
                    className="text-sm text-primary hover:underline"
                    href={`/mandanten/${r.client_id}`}
                  >
                    {r.client_name}
                  </Link>
                </>
              }
              actions={
                r.status === "open" && (
                  <ActionDialog
                    trigger={
                      <Button variant="outline">
                        <XCircle /> Zurückziehen
                      </Button>
                    }
                    title="Anforderung zurückziehen?"
                    description="Der Mandant sieht die Checkliste danach nicht mehr als offen."
                    confirmLabel="Zurückziehen"
                    destructive
                    onConfirm={() => cancel.mutateAsync()}
                    pending={cancel.isPending}
                  />
                )
              }
            />
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.5fr_1fr]">
              <Panel
                title="Checkliste"
                description={`${done} von ${items.length} erledigt`}
              >
                <ProgressBar
                  value={items.length ? done / items.length : 0}
                  label="Fortschritt"
                />
                <ul className="mt-4 divide-y">
                  {items.map((i) => (
                    <li
                      key={i.id}
                      className="flex items-start gap-3 py-3 text-sm"
                    >
                      {i.fulfilled_at ? (
                        <CheckCircle2
                          className="mt-0.5 size-4 text-success"
                          aria-label="erledigt"
                        />
                      ) : (
                        <Circle
                          className="mt-0.5 size-4 text-muted-foreground"
                          aria-label="offen"
                        />
                      )}
                      <span className="flex-1">
                        <span className="font-medium">{i.label}</span>
                        {i.period_label && (
                          <span className="text-muted-foreground">
                            {" "}
                            · {i.period_label}
                          </span>
                        )}
                        <span className="block text-xs text-muted-foreground">
                          {DOC_TYPE[i.doc_type] ?? i.doc_type}
                        </span>
                      </span>
                      {i.document_id && (
                        <Link
                          href={`/belege/${i.document_id}`}
                          className="text-xs text-primary hover:underline"
                        >
                          Beleg · {fmtDate(i.fulfilled_at)}
                        </Link>
                      )}
                    </li>
                  ))}
                </ul>
              </Panel>
              <Panel title="Details">
                <KeyValues
                  className="sm:grid-cols-1"
                  items={[
                    ["Angelegt", fmtDateTime(r.created_at)],
                    ["Bis", fmtDate(r.due_on)],
                    ["Vollständig seit", fmtDate(r.fulfilled_at)],
                  ]}
                />
                {r.message && (
                  <p className="mt-4 rounded-xl bg-muted/50 p-3 text-sm whitespace-pre-line">
                    {r.message}
                  </p>
                )}
              </Panel>
            </div>
          </>
        );
      }}
    </QueryView>
  );
}
