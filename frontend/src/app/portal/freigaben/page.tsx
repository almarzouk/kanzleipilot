"use client";

import { useQuery } from "@tanstack/react-query";
import { Check, CheckCheck, X } from "lucide-react";
import Link from "next/link";
import { ActionDialog, useAction } from "@/components/app/form";
import { PageHeader, StatusBadge } from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { api, type S } from "@/lib/api";
import { fmtDateTime } from "@/lib/format";
import { APPROVAL_STATUS } from "@/lib/labels";

export default function PortalApprovals() {
  const q = useQuery({
    queryKey: ["approvals", "portal"],
    queryFn: () => api<S<"ListApprovalsRow">[] | null>("/approvals"),
  });
  const decide = useAction(
    ({
      id,
      approve,
      comment,
    }: {
      id: string;
      approve: boolean;
      comment: string;
    }) =>
      api(`/approvals/${id}/decide`, {
        method: "POST",
        body: { approve, comment },
      }),
    {
      success: "Danke, Ihre Entscheidung ist bei der Kanzlei.",
      invalidate: [["approvals"], ["portal"]],
    },
  );
  return (
    <>
      <PageHeader
        title="Freigaben"
        description="Ihre Kanzlei bittet Sie, Erklärungen und Unterlagen zu bestätigen, bevor sie eingereicht werden."
      />
      <QueryView
        query={q}
        empty={
          <EmptyState
            icon={CheckCheck}
            title="Keine Freigaben"
            hint="Zurzeit wartet nichts auf Ihre Bestätigung."
          />
        }
      >
        {(rows) => (
          <ul className="space-y-4">
            {(rows ?? []).map((a) => (
              <li
                key={a.id}
                className="rounded-2xl border bg-card p-5 shadow-[var(--shadow-card)]"
              >
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div>
                    <h2 className="font-semibold">{a.title}</h2>
                    <p className="text-xs text-muted-foreground">
                      angefragt am {fmtDateTime(a.created_at)}
                    </p>
                  </div>
                  <StatusBadge map={APPROVAL_STATUS} value={a.status} />
                </div>
                {a.description && (
                  <p className="mt-3 text-sm whitespace-pre-line">
                    {a.description}
                  </p>
                )}
                {a.document_id && (
                  <Link
                    href={`/portal/belege/${a.document_id}`}
                    className="mt-2 inline-block text-sm text-primary hover:underline"
                  >
                    Dokument ansehen
                  </Link>
                )}
                {a.status === "pending" ? (
                  <div className="mt-4 flex flex-wrap gap-2">
                    <ActionDialog
                      trigger={
                        <Button>
                          <Check /> Freigeben
                        </Button>
                      }
                      title="Freigeben?"
                      description="Sie bestätigen, dass die Angaben vollständig und richtig sind."
                      confirmLabel="Freigeben"
                      reason={{ label: "Anmerkung (optional)" }}
                      onConfirm={(comment) =>
                        decide.mutateAsync({ id: a.id, approve: true, comment })
                      }
                      pending={decide.isPending}
                    />
                    <ActionDialog
                      trigger={
                        <Button variant="outline">
                          <X /> Ablehnen
                        </Button>
                      }
                      title="Ablehnen"
                      description="Bitte sagen Sie uns, was nicht stimmt."
                      confirmLabel="Ablehnen"
                      destructive
                      reason={{ label: "Begründung", required: true }}
                      onConfirm={(comment) =>
                        decide.mutateAsync({
                          id: a.id,
                          approve: false,
                          comment,
                        })
                      }
                      pending={decide.isPending}
                    />
                  </div>
                ) : (
                  a.comment && (
                    <p className="mt-3 rounded-xl bg-muted/50 p-3 text-sm">
                      Ihre Anmerkung: {a.comment}
                    </p>
                  )
                )}
              </li>
            ))}
          </ul>
        )}
      </QueryView>
    </>
  );
}
