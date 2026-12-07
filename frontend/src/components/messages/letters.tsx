"use client";

import { Plus } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { DataTable } from "@/components/app/data-table";
import {
  Field,
  FormDialog,
  selectClass,
  useAction,
} from "@/components/app/form";
import { AiBadge, ClientSelect } from "@/components/app/kp";
import { StatusBadge } from "@/components/app/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { fmtDateTime } from "@/lib/format";
import { LETTER_KIND, LETTER_STATUS } from "@/lib/labels";

export type LetterRow = S<"ListLetterDraftsRow">;

export function LettersTable({ rows }: { rows: LetterRow[] }) {
  return (
    <DataTable<LetterRow>
      caption="Schreiben"
      rows={rows}
      rowKey={(r) => r.id}
      href={(r) => `/schreiben/${r.id}`}
      columns={[
        {
          key: "s",
          header: "Betreff",
          primary: true,
          cell: (r) => (
            <span className="flex flex-col">
              <span>{r.subject}</span>
              <span className="text-xs font-normal text-muted-foreground">
                {r.client_name}
              </span>
            </span>
          ),
        },
        {
          key: "k",
          header: "Art",
          cell: (r) => (
            <span className="flex items-center gap-1.5">
              {LETTER_KIND[r.kind] ?? r.kind}
              {r.ai_generated && <AiBadge />}
            </span>
          ),
        },
        {
          key: "by",
          header: "Erstellt",
          hideOnMobile: true,
          cell: (r) =>
            `${r.created_by_name || "System"} · ${fmtDateTime(r.created_at)}`,
        },
        {
          key: "st",
          header: "Status",
          cell: (r) => <StatusBadge map={LETTER_STATUS} value={r.status} />,
        },
      ]}
    />
  );
}

const TEMPLATES = [
  {
    key: "client_letter",
    label: "Mandantenschreiben",
    facts: [{ k: "text", l: "Inhalt (Stichpunkte genügen)", long: true }],
  },
  {
    key: "document_request",
    label: "Unterlagenanforderung",
    facts: [
      { k: "unterlagen", l: "Benötigte Unterlagen", long: true },
      { k: "frist", l: "Bis wann (z. B. 15.01.2027)" },
    ],
  },
  {
    key: "reminder",
    label: "Erinnerung",
    facts: [{ k: "frist", l: "Frist (z. B. 15.01.2027)" }],
  },
] as const;

export function NewLetter() {
  const router = useRouter();
  const [client, setClient] = useState("");
  const [tpl, setTpl] =
    useState<(typeof TEMPLATES)[number]["key"]>("client_letter");
  const [facts, setFacts] = useState<Record<string, string>>({});
  const t = TEMPLATES.find((x) => x.key === tpl)!;
  const create = useAction(
    () =>
      api<S<"LetterDraft">>("/letters", {
        method: "POST",
        body: { client_id: client, template_key: tpl, facts },
      }),
    {
      success: "Entwurf erstellt.",
      invalidate: [["letters"]],
      onSuccess: (l) => router.push(`/schreiben/${l.id}`),
    },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Neues Schreiben
        </Button>
      }
      title="Schreiben entwerfen"
      description="Der Entwurf entsteht aus einer Kanzleivorlage, auf Wunsch sprachlich von der KI überarbeitet. Nichts geht ohne Ihre Freigabe an den Mandanten."
      submitLabel="Entwurf erstellen"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={!client}
      wide
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="Mandant" htmlFor="lt-c" required>
          <ClientSelect id="lt-c" value={client} onChange={setClient} />
        </Field>
        <Field label="Vorlage" htmlFor="lt-t">
          <select
            id="lt-t"
            className={selectClass}
            value={tpl}
            onChange={(e) => setTpl(e.target.value as typeof tpl)}
          >
            {TEMPLATES.map((x) => (
              <option key={x.key} value={x.key}>
                {x.label}
              </option>
            ))}
          </select>
        </Field>
      </div>
      {t.facts.map((f) => (
        <Field key={f.k} label={f.l} htmlFor={`lt-${f.k}`}>
          {"long" in f && f.long ? (
            <Textarea
              id={`lt-${f.k}`}
              rows={3}
              value={facts[f.k] ?? ""}
              onChange={(e) => setFacts({ ...facts, [f.k]: e.target.value })}
            />
          ) : (
            <Input
              id={`lt-${f.k}`}
              value={facts[f.k] ?? ""}
              onChange={(e) => setFacts({ ...facts, [f.k]: e.target.value })}
            />
          )}
        </Field>
      ))}
    </FormDialog>
  );
}
