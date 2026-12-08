"use client";

import { useQuery } from "@tanstack/react-query";
import { FileText, RotateCw, Sparkles } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use } from "react";
import { NoTaxAdvice } from "@/components/app/brand";
import { selectClass, useAction } from "@/components/app/form";
import {
  KeyValues,
  Money,
  PageHeader,
  Panel,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { api, type S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { ASSESSMENT_STATUS, SEVERITY, TAX_TYPE } from "@/lib/labels";
import { useCan } from "@/lib/session";
import { cn } from "@/lib/utils";

export default function AssessmentDetail({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const can = useCan();
  const router = useRouter();
  const q = useQuery({
    queryKey: ["assessments", "one", id],
    queryFn: () => api<S<"AssessmentDetail">>(`/assessments/${id}`),
  });
  const recheck = useAction(
    () => api(`/assessments/${id}/recheck`, { method: "POST" }),
    { success: "Erneut verglichen.", invalidate: [["assessments"]] },
  );
  const status = useAction(
    (s: string) =>
      api(`/assessments/${id}/status`, { method: "PUT", body: { status: s } }),
    {
      success: "Status gespeichert.",
      invalidate: [["assessments"], ["dashboard"]],
    },
  );
  const objection = useAction(
    () =>
      api<S<"LetterDraft">>(`/assessments/${id}/objection`, { method: "POST" }),
    {
      success: "Einspruchsentwurf erstellt. Bitte prüfen und freigeben.",
      invalidate: [["assessments"], ["letters"]],
      onSuccess: (l) => router.push(`/schreiben/${l.id}`),
    },
  );
  return (
    <QueryView query={q}>
      {(d) => {
        const a = d.assessment;
        const assessed = (a.assessed ?? {}) as Record<string, number>;
        const declared = (d.declared ?? {}) as Record<string, number>;
        const diffs = Object.fromEntries(
          (d.diffs ?? []).map((x) => [x.field, x]),
        );
        const due = new Date(a.objection_due);
        const daysLeft = Math.ceil((due.getTime() - Date.now()) / 86400_000);
        return (
          <>
            <PageHeader
              title={`${TAX_TYPE[a.tax_type] ?? a.tax_type} ${a.tax_year}`}
              back={{ href: "/bescheide", label: "Steuerbescheide" }}
              meta={
                <>
                  <StatusBadge map={ASSESSMENT_STATUS} value={a.status} />
                  <Link
                    className="text-sm text-primary hover:underline"
                    href={`/mandanten/${a.client_id}`}
                  >
                    {a.client_no} · {a.client_name}
                  </Link>
                  {a.document_id && (
                    <Link
                      className="text-sm text-primary hover:underline"
                      href={`/belege/${a.document_id}`}
                    >
                      Bescheid-Beleg
                    </Link>
                  )}
                </>
              }
              actions={
                <>
                  <Button
                    variant="outline"
                    onClick={() => recheck.mutate()}
                    disabled={recheck.isPending}
                  >
                    <RotateCw /> Neu vergleichen
                  </Button>
                  {(d.diffs ?? []).length > 0 &&
                    a.status === "to_check" &&
                    can("letters.draft") && (
                      <Button
                        onClick={() => objection.mutate()}
                        disabled={objection.isPending}
                      >
                        <Sparkles /> Einspruch entwerfen
                      </Button>
                    )}
                </>
              }
            />
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.6fr_1fr]">
              <Panel
                title="Erklärung und Bescheid im Vergleich"
                bodyClassName="p-0"
              >
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <caption className="sr-only">Vergleich der Werte</caption>
                    <thead>
                      <tr className="border-b bg-muted/50 text-xs text-muted-foreground uppercase">
                        <th
                          scope="col"
                          className="px-5 py-2 text-left font-medium"
                        >
                          Wert
                        </th>
                        <th
                          scope="col"
                          className="px-3 py-2 text-right font-medium"
                        >
                          Erklärt
                        </th>
                        <th
                          scope="col"
                          className="px-3 py-2 text-right font-medium"
                        >
                          Festgesetzt
                        </th>
                        <th
                          scope="col"
                          className="px-5 py-2 text-right font-medium"
                        >
                          Differenz
                        </th>
                      </tr>
                    </thead>
                    <tbody className="divide-y">
                      {(d.fields ?? []).map((f) => {
                        const diff = diffs[f.key];
                        return (
                          <tr
                            key={f.key}
                            className={cn(
                              diff &&
                                (diff.severity === "critical"
                                  ? "bg-destructive-soft/50"
                                  : "bg-warning-soft/50"),
                            )}
                          >
                            <th
                              scope="row"
                              className="px-5 py-2.5 text-left font-normal"
                            >
                              {f.label}
                              {diff && (
                                <StatusBadge
                                  className="ml-2"
                                  map={SEVERITY}
                                  value={diff.severity}
                                />
                              )}
                            </th>
                            <td className="px-3 py-2.5 text-right">
                              {declared[f.key] != null ? (
                                <Money cents={declared[f.key]} />
                              ) : (
                                "–"
                              )}
                            </td>
                            <td className="px-3 py-2.5 text-right">
                              {assessed[f.key] != null ? (
                                <Money cents={assessed[f.key]} />
                              ) : (
                                "–"
                              )}
                            </td>
                            <td className="px-5 py-2.5 text-right">
                              {diff ? (
                                <Money cents={diff.diff_cents} strong />
                              ) : (
                                <span className="text-muted-foreground">–</span>
                              )}
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              </Panel>
              <div className="space-y-6">
                <Panel title="Fristen">
                  <KeyValues
                    className="sm:grid-cols-1"
                    items={[
                      ["Bescheid vom", fmtDate(a.issued_on)],
                      ["Bekanntgabe", fmtDate(a.notified_on)],
                      [
                        "Einspruch bis",
                        <span key="d" className="flex items-center gap-2">
                          {fmtDate(a.objection_due)}
                          {daysLeft >= 0 ? (
                            <ToneBadge
                              tone={daysLeft <= 7 ? "danger" : "warning"}
                            >
                              noch {daysLeft} Tage
                            </ToneBadge>
                          ) : (
                            <ToneBadge tone="neutral">abgelaufen</ToneBadge>
                          )}
                        </span>,
                      ],
                    ]}
                  />
                </Panel>
                <Panel title="Bearbeitung">
                  <label
                    htmlFor="as-st"
                    className="mb-1.5 block text-sm font-medium"
                  >
                    Status
                  </label>
                  <select
                    id="as-st"
                    className={selectClass}
                    value={a.status}
                    onChange={(e) => status.mutate(e.target.value)}
                  >
                    {Object.entries(ASSESSMENT_STATUS).map(([k, s]) => (
                      <option key={k} value={k}>
                        {s.label}
                      </option>
                    ))}
                  </select>
                  <p className="mt-3 flex items-start gap-2 text-sm text-muted-foreground">
                    <FileText className="mt-0.5 size-4 shrink-0" aria-hidden />
                    Ein Einspruch wird als Entwurf erstellt und erst nach
                    Freigabe durch einen Menschen versendet.
                  </p>
                  <NoTaxAdvice className="mt-3" />
                </Panel>
              </div>
            </div>
          </>
        );
      }}
    </QueryView>
  );
}
