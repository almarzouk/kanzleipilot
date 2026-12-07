"use client";

import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Circle } from "lucide-react";
import { use, useState } from "react";
import {
  PageHeader,
  Panel,
  ProgressBar,
  StatusBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { UploadBox } from "@/components/documents/documents";
import { Button } from "@/components/ui/button";
import { api, type S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { DOC_TYPE, REQUEST_STATUS } from "@/lib/labels";

export default function PortalRequest({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const [active, setActive] = useState<string | null>(null);
  const q = useQuery({
    queryKey: ["portal", "request", id],
    queryFn: () => api<S<"DocumentRequestDetail">>(`/document-requests/${id}`),
  });
  return (
    <QueryView query={q}>
      {(d) => {
        const items = d.items ?? [];
        const done = items.filter((i) => i.fulfilled_at).length;
        return (
          <>
            <PageHeader
              title={d.request.title}
              back={{ href: "/portal/aufgaben", label: "Meine Aufgaben" }}
              meta={
                <>
                  <StatusBadge map={REQUEST_STATUS} value={d.request.status} />
                  {d.request.due_on && (
                    <span className="text-sm text-muted-foreground">
                      bis {fmtDate(d.request.due_on)}
                    </span>
                  )}
                </>
              }
            />
            {d.request.message && (
              <p className="mb-6 max-w-2xl rounded-2xl border bg-card p-4 text-sm whitespace-pre-line">
                {d.request.message}
              </p>
            )}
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
                  <li key={i.id} className="py-3">
                    <div className="flex items-start gap-3 text-sm">
                      {i.fulfilled_at ? (
                        <CheckCircle2
                          className="mt-0.5 size-5 text-success"
                          aria-label="erledigt"
                        />
                      ) : (
                        <Circle
                          className="mt-0.5 size-5 text-muted-foreground"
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
                          {i.fulfilled_at
                            ? `hochgeladen am ${fmtDate(i.fulfilled_at)}`
                            : (DOC_TYPE[i.doc_type] ?? i.doc_type)}
                        </span>
                      </span>
                      {!i.fulfilled_at && d.request.status === "open" && (
                        <Button
                          size="sm"
                          variant={active === i.id ? "secondary" : "outline"}
                          onClick={() =>
                            setActive(active === i.id ? null : i.id)
                          }
                          aria-expanded={active === i.id}
                        >
                          Hochladen
                        </Button>
                      )}
                    </div>
                    {active === i.id && (
                      <div className="mt-3">
                        <UploadBox
                          portal
                          requestItemId={i.id}
                          onDone={() => {
                            setActive(null);
                            q.refetch();
                          }}
                        />
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            </Panel>
          </>
        );
      }}
    </QueryView>
  );
}
