"use client";

import { useQuery } from "@tanstack/react-query";
import {
  AlertTriangle,
  Copy,
  PencilLine,
  RotateCw,
  Save,
  XCircle,
} from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import {
  ActionDialog,
  Field,
  SubmitButton,
  selectClass,
  useAction,
} from "@/components/app/form";
import { AiBadge, ConfidenceBadge } from "@/components/app/kp";
import {
  KeyValues,
  PageHeader,
  Panel,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { DocumentPreview } from "@/components/documents/preview";
import { SuggestionCard } from "@/components/documents/suggestion";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import {
  centsToInput,
  fmtDate,
  fmtDateTime,
  money,
  parseEuro,
} from "@/lib/format";
import { DOC_STATUS, DOC_TYPE, FIELD_LABEL, FIELD_SOURCE } from "@/lib/labels";
import { useCan } from "@/lib/session";

const EDITABLE = [
  "supplier",
  "supplier_vat_id",
  "invoice_no",
  "invoice_date",
  "net_cents",
  "vat_cents",
  "gross_cents",
  "vat_rate",
  "iban",
  "description",
];
const isCents = (f: string) => f.endsWith("_cents");

function showValue(field: string, value: string) {
  if (!value) return "–";
  if (isCents(field)) return money(Number(value));
  if (field.endsWith("_date")) return fmtDate(value);
  return value;
}

function FieldsPanel({
  d,
  canEdit,
}: {
  d: S<"DocumentDetail">;
  canEdit: boolean;
}) {
  const fields = d.fields ?? [];
  const byName = Object.fromEntries(fields.map((f) => [f.field, f]));
  const [edit, setEdit] = useState(false);
  const [vals, setVals] = useState<Record<string, string>>({});
  const save = useAction(
    () => {
      const changes = Object.entries(vals)
        .map(([field, v]) => ({
          field,
          value: isCents(field) ? String(parseEuro(v) ?? "") : v.trim(),
        }))
        .filter((c) => c.value !== (byName[c.field]?.value ?? ""));
      return api<S<"DocumentDetail">>(`/documents/${d.document.id}/fields`, {
        method: "PUT",
        body: changes,
      });
    },
    {
      success: "Felder gespeichert, Vorschlag neu berechnet.",
      invalidate: [["documents"], ["review"]],
      onSuccess: () => setEdit(false),
    },
  );
  const order = [
    ...EDITABLE,
    ...fields.map((f) => f.field).filter((f) => !EDITABLE.includes(f)),
  ];
  const shown = edit ? EDITABLE : order.filter((f) => byName[f]);
  return (
    <Panel
      title="Erkannte Felder"
      description="Quelle und Sicherheit je Feld. Manuelle Korrekturen haben immer Vorrang."
      actions={
        canEdit &&
        !edit &&
        !d.document.locked_at && (
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setVals(
                Object.fromEntries(
                  EDITABLE.map((f) => [
                    f,
                    isCents(f)
                      ? centsToInput(
                          byName[f] ? Number(byName[f]!.value) : null,
                        )
                      : (byName[f]?.value ?? ""),
                  ]),
                ),
              );
              setEdit(true);
            }}
          >
            <PencilLine /> Bearbeiten
          </Button>
        )
      }
    >
      {shown.length === 0 ? (
        <EmptyState
          title="Noch keine Felder"
          hint="Die Erkennung läuft oder der Beleg enthält keinen lesbaren Text."
          className="py-6"
        />
      ) : edit ? (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate();
          }}
          className="grid gap-3 sm:grid-cols-2"
        >
          {shown.map((f) => (
            <Field key={f} label={FIELD_LABEL[f] ?? f} htmlFor={`f-${f}`}>
              <Input
                id={`f-${f}`}
                value={vals[f] ?? ""}
                type={f.endsWith("_date") ? "date" : "text"}
                inputMode={isCents(f) ? "decimal" : undefined}
                onChange={(e) =>
                  setVals((s) => ({ ...s, [f]: e.target.value }))
                }
              />
            </Field>
          ))}
          <div className="flex gap-2 sm:col-span-2">
            <SubmitButton pending={save.isPending}>
              <Save /> Speichern
            </SubmitButton>
            <Button
              type="button"
              variant="ghost"
              onClick={() => setEdit(false)}
            >
              Abbrechen
            </Button>
          </div>
        </form>
      ) : (
        <dl className="divide-y text-sm">
          {shown.map((f) => {
            const x = byName[f]!;
            return (
              <div
                key={f}
                className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2"
              >
                <dt className="w-36 shrink-0 text-muted-foreground">
                  {FIELD_LABEL[f] ?? f}
                </dt>
                <dd className="min-w-0 flex-1 font-medium break-words">
                  {showValue(f, x.value)}
                </dd>
                <dd className="flex items-center gap-1.5">
                  {x.source === "llm" ? (
                    <AiBadge />
                  ) : (
                    <ToneBadge
                      tone={x.source === "manual" ? "primary" : "neutral"}
                    >
                      {FIELD_SOURCE[x.source] ?? x.source}
                    </ToneBadge>
                  )}
                  {x.source !== "manual" && (
                    <ConfidenceBadge value={x.confidence} />
                  )}
                </dd>
              </div>
            );
          })}
        </dl>
      )}
    </Panel>
  );
}

export function DocumentDetailView({ id, base }: { id: string; base: string }) {
  const can = useCan();
  const q = useQuery({
    queryKey: ["documents", "one", id],
    queryFn: () => api<S<"DocumentDetail">>(`/documents/${id}`),
    refetchInterval: (qq) =>
      qq.state.data?.document.status === "processing" ||
      qq.state.data?.document.status === "uploaded"
        ? 3000
        : false,
  });
  const client = useQuery({
    queryKey: ["clients", "one", q.data?.document.client_id],
    queryFn: () =>
      api<S<"ClientDetail">>(`/clients/${q.data!.document.client_id}`),
    enabled: !!q.data && can("clients.read"),
  });
  const reprocess = useAction(
    () => api(`/documents/${id}/reprocess`, { method: "POST" }),
    { success: "Erkennung neu gestartet.", invalidate: [["documents"]] },
  );
  const reject = useAction(
    (reason: string) =>
      api(`/documents/${id}/reject`, { method: "POST", body: { reason } }),
    { success: "Beleg abgelehnt.", invalidate: [["documents"], ["review"]] },
  );
  const dup = useAction(
    (keep: boolean) =>
      api(`/documents/${id}/duplicate`, { method: "POST", body: { keep } }),
    { success: "Duplikat geklärt.", invalidate: [["documents"]] },
  );
  const [meta, setMeta] = useState<string | null>(null);
  const saveMeta = useAction(
    (doc_type: string) =>
      api(`/documents/${id}`, {
        method: "PATCH",
        body: {
          title: q.data!.document.title,
          doc_type,
          tax_year: q.data!.document.tax_year ?? undefined,
        },
      }),
    {
      success: "Belegart geändert.",
      invalidate: [["documents"], ["review"]],
      onSuccess: () => setMeta(null),
    },
  );

  return (
    <QueryView query={q}>
      {(d) => {
        const doc = d.document;
        const open = (d.suggestions ?? []).filter((s) => s.status === "open");
        const past = (d.suggestions ?? [])
          .filter((s) => s.status !== "open")
          .slice(0, 3);
        const chart = client.data?.client.chart ?? "SKR03";
        const editable = can("documents.edit") && !doc.locked_at;
        const unresolvedDup = (d.duplicates ?? []).filter((x) => !x.resolved);
        return (
          <>
            <PageHeader
              title={doc.title}
              back={{ href: base, label: "Belege" }}
              meta={
                <>
                  <StatusBadge map={DOC_STATUS} value={doc.status} />
                  <ToneBadge tone="neutral">
                    {DOC_TYPE[doc.doc_type] ?? doc.doc_type}
                  </ToneBadge>
                  {can("clients.read") ? (
                    <Link
                      href={`/mandanten/${doc.client_id}`}
                      className="text-sm text-primary hover:underline"
                    >
                      {doc.client_no} · {doc.client_name}
                    </Link>
                  ) : (
                    <span className="text-sm text-muted-foreground">
                      {doc.client_name}
                    </span>
                  )}
                  {doc.locked_at && (
                    <ToneBadge tone="primary">
                      Festgeschrieben {fmtDate(doc.locked_at)}
                    </ToneBadge>
                  )}
                </>
              }
              actions={
                editable && (
                  <>
                    <Button
                      variant="outline"
                      onClick={() => reprocess.mutate()}
                      disabled={reprocess.isPending}
                    >
                      <RotateCw /> Neu erkennen
                    </Button>
                    <ActionDialog
                      trigger={
                        <Button variant="ghost">
                          <XCircle /> Ablehnen
                        </Button>
                      }
                      title="Beleg ablehnen"
                      description="Der Beleg wird nicht gebucht. Der Mandant sieht den Grund im Portal."
                      confirmLabel="Ablehnen"
                      destructive
                      reason={{
                        label: "Grund",
                        required: true,
                        placeholder: "z. B. unleserlich, bitte neu hochladen",
                      }}
                      onConfirm={(r) => reject.mutateAsync(r)}
                      pending={reject.isPending}
                    />
                  </>
                )
              }
            />
            {unresolvedDup.length > 0 && (
              <div
                role="alert"
                className="mb-6 flex flex-col gap-3 rounded-2xl border border-warning/30 bg-warning-soft p-4 sm:flex-row sm:items-center"
              >
                <Copy className="size-5 shrink-0 text-warning" aria-hidden />
                <div className="flex-1 text-sm">
                  <p className="font-medium">Mögliches Duplikat</p>
                  {unresolvedDup.map((x) => (
                    <p key={x.duplicate_of}>
                      Gleiche Rechnungsnummer wie{" "}
                      <Link
                        className="text-primary underline"
                        href={`${base}/${x.duplicate_of}`}
                      >
                        {x.other_title}
                      </Link>{" "}
                      vom {fmtDate(x.other_created_at)}.
                    </p>
                  ))}
                </div>
                {editable && (
                  <div className="flex gap-2">
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => dup.mutate(true)}
                    >
                      Kein Duplikat
                    </Button>
                    <Button
                      size="sm"
                      variant="destructive"
                      onClick={() => dup.mutate(false)}
                    >
                      Als Duplikat ablegen
                    </Button>
                  </div>
                )}
              </div>
            )}
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 xl:grid-cols-[minmax(0,1.05fr)_minmax(0,1fr)]">
              <div className="space-y-6 xl:sticky xl:top-[calc(var(--banner-h)+4.5rem)] xl:self-start">
                <DocumentPreview
                  path={`/documents/${doc.id}/file`}
                  mime={doc.mime_type}
                  title={doc.title}
                />
              </div>
              <div className="space-y-6">
                {doc.status === "processing" || doc.status === "uploaded" ? (
                  <Panel>
                    <p className="flex items-center gap-2 text-sm">
                      <RotateCw
                        className="size-4 animate-spin text-info"
                        aria-hidden
                      />{" "}
                      Der Beleg wird gerade gelesen. Diese Ansicht aktualisiert
                      sich automatisch.
                    </p>
                  </Panel>
                ) : null}
                {open.map((s) => (
                  <SuggestionCard
                    key={s.id}
                    s={s}
                    chart={chart}
                    canDecide={can("review.decide") && !doc.locked_at}
                  />
                ))}
                {doc.status === "failed" && (
                  <Panel>
                    <p className="flex items-center gap-2 text-sm text-destructive">
                      <AlertTriangle className="size-4" aria-hidden /> Die
                      Erkennung ist fehlgeschlagen:{" "}
                      {(d.jobs ?? [])[0]?.error || "unbekannter Fehler"}
                    </p>
                  </Panel>
                )}
                <FieldsPanel d={d} canEdit={editable} />
                <Panel title="Beleginformationen">
                  <KeyValues
                    items={[
                      [
                        "Belegart",
                        meta !== null ? (
                          <span className="flex gap-2">
                            <select
                              aria-label="Belegart"
                              className={selectClass}
                              value={meta}
                              onChange={(e) => setMeta(e.target.value)}
                            >
                              {Object.entries(DOC_TYPE).map(([k, l]) => (
                                <option key={k} value={k}>
                                  {l}
                                </option>
                              ))}
                            </select>
                            <Button
                              size="sm"
                              onClick={() => saveMeta.mutate(meta)}
                            >
                              OK
                            </Button>
                          </span>
                        ) : (
                          <span className="flex items-center gap-2">
                            {DOC_TYPE[doc.doc_type]}
                            {editable && (
                              <button
                                type="button"
                                className="text-xs text-primary hover:underline"
                                onClick={() => setMeta(doc.doc_type)}
                              >
                                ändern
                              </button>
                            )}
                          </span>
                        ),
                      ],
                      ["Steuerjahr", doc.tax_year ?? "–"],
                      ["Eingang", fmtDateTime(doc.created_at)],
                      [
                        "Herkunft",
                        {
                          upload: "Upload",
                          e_invoice: "E-Rechnung",
                          camera: "Kamera",
                          office: "Kanzlei",
                        }[doc.source] ?? doc.source,
                      ],
                      ["Aufbewahrung bis", fmtDate(doc.retention_until)],
                      [
                        "SHA-256",
                        <code key="h" className="text-xs break-all">
                          {doc.sha256}
                        </code>,
                      ],
                    ]}
                  />
                </Panel>
                {(past.length > 0 || (d.decisions ?? []).length > 0) && (
                  <Panel title="Verlauf">
                    <ol className="space-y-3 text-sm">
                      {(d.decisions ?? []).map((x) => (
                        <li key={x.id} className="flex gap-3">
                          <span
                            className="mt-1.5 size-2 shrink-0 rounded-full bg-primary"
                            aria-hidden
                          />
                          <span>
                            <b>{x.decided_by_name}</b>{" "}
                            {x.decision === "confirmed"
                              ? "hat bestätigt"
                              : x.decision === "corrected"
                                ? `hat korrigiert: ${x.old_account} → ${x.new_account}`
                                : "hat abgelehnt"}
                            {x.rule_created && " und eine Regel angelegt"}
                            {x.comment && (
                              <span className="text-muted-foreground">
                                {" "}
                                · „{x.comment}“
                              </span>
                            )}
                            <span className="block text-xs text-muted-foreground">
                              {fmtDateTime(x.created_at)}
                            </span>
                          </span>
                        </li>
                      ))}
                      {(d.jobs ?? []).map((j) => (
                        <li
                          key={j.id}
                          className="flex gap-3 text-muted-foreground"
                        >
                          <span
                            className="mt-1.5 size-2 shrink-0 rounded-full bg-muted-foreground/40"
                            aria-hidden
                          />
                          <span>
                            Erkennung{" "}
                            {j.status === "done" ? "abgeschlossen" : j.status} (
                            {j.worker || "Warteschlange"})
                            <span className="block text-xs">
                              {fmtDateTime(j.finished_at ?? j.queued_at)}
                            </span>
                          </span>
                        </li>
                      ))}
                    </ol>
                  </Panel>
                )}
                {(d.pages ?? []).some((p) => p.text_content) && (
                  <Panel title="Erkannter Text">
                    <details>
                      <summary className="cursor-pointer text-sm text-primary">
                        Text anzeigen
                      </summary>
                      <pre className="mt-3 max-h-80 overflow-auto rounded-xl bg-muted p-3 text-xs whitespace-pre-wrap scrollbar-thin">
                        {(d.pages ?? [])
                          .map((p) => p.text_content)
                          .join("\n\n")}
                      </pre>
                    </details>
                  </Panel>
                )}
              </div>
            </div>
          </>
        );
      }}
    </QueryView>
  );
}
