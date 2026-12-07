"use client";

import { Plus, Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import {
  Field,
  SubmitButton,
  selectClass,
  useAction,
} from "@/components/app/form";
import { ClientSelect } from "@/components/app/kp";
import { PageHeader, Panel } from "@/components/app/page";
import { ForbiddenState } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { addDaysIso } from "@/lib/format";
import { DOC_TYPE } from "@/lib/labels";
import { useCan } from "@/lib/session";

type Item = S<"DocumentRequestItemInput">;
const PRESET: Item[] = [
  { doc_type: "bank_statement", label: "Kontoauszüge", period_label: "" },
  {
    doc_type: "incoming_invoice",
    label: "Eingangsrechnungen",
    period_label: "",
  },
  {
    doc_type: "outgoing_invoice",
    label: "Ausgangsrechnungen",
    period_label: "",
  },
];

export default function NewRequest() {
  const can = useCan();
  const router = useRouter();
  const [v, setV] = useState({
    client_id: "",
    title: "Unterlagen für die Buchhaltung",
    message:
      "Bitte laden Sie die folgenden Unterlagen im Portal hoch. Vielen Dank!",
    due_on: addDaysIso(14),
  });
  const [items, setItems] = useState<Item[]>(PRESET);
  const create = useAction(
    () =>
      api<S<"DocumentRequestDetail">>("/document-requests", {
        method: "POST",
        body: { ...v, items },
      }),
    {
      success: "Anforderung an den Mandanten gesendet.",
      invalidate: [["requests"]],
      onSuccess: (d) => router.push(`/anforderungen/${d.request.id}`),
    },
  );
  if (!can("requests.manage")) return <ForbiddenState />;
  const setItem = (i: number, patch: Partial<Item>) =>
    setItems(items.map((x, j) => (j === i ? { ...x, ...patch } : x)));
  return (
    <form
      className="mx-auto max-w-3xl"
      onSubmit={(e) => {
        e.preventDefault();
        create.mutate();
      }}
    >
      <PageHeader
        title="Neue Anforderung"
        back={{ href: "/anforderungen", label: "Anforderungen" }}
        description="Der Mandant erhält eine Benachrichtigung und sieht die Checkliste im Portal."
      />
      <Panel className="mb-6">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Mandant" htmlFor="rq-c" required>
            <ClientSelect
              id="rq-c"
              value={v.client_id}
              onChange={(c) => setV({ ...v, client_id: c })}
              required
            />
          </Field>
          <Field label="Bis" htmlFor="rq-d">
            <Input
              id="rq-d"
              type="date"
              value={v.due_on}
              onChange={(e) => setV({ ...v, due_on: e.target.value })}
            />
          </Field>
          <Field
            label="Titel"
            htmlFor="rq-t"
            required
            className="sm:col-span-2"
          >
            <Input
              id="rq-t"
              value={v.title}
              onChange={(e) => setV({ ...v, title: e.target.value })}
            />
          </Field>
          <Field
            label="Nachricht an den Mandanten"
            htmlFor="rq-m"
            className="sm:col-span-2"
          >
            <Textarea
              id="rq-m"
              rows={3}
              value={v.message}
              onChange={(e) => setV({ ...v, message: e.target.value })}
            />
          </Field>
        </div>
      </Panel>
      <Panel
        title="Checkliste"
        actions={
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() =>
              setItems([
                ...items,
                { doc_type: "other", label: "", period_label: "" },
              ])
            }
            disabled={items.length >= 30}
          >
            <Plus /> Punkt
          </Button>
        }
      >
        <ol className="space-y-3">
          {items.map((it, i) => (
            <li
              key={i}
              className="grid gap-2 rounded-xl border p-3 sm:grid-cols-[1fr_12rem_8rem_auto] sm:items-end"
            >
              <Field label="Was" htmlFor={`it-l-${i}`}>
                <Input
                  id={`it-l-${i}`}
                  value={it.label}
                  onChange={(e) => setItem(i, { label: e.target.value })}
                  required
                />
              </Field>
              <Field label="Belegart" htmlFor={`it-t-${i}`}>
                <select
                  id={`it-t-${i}`}
                  className={selectClass}
                  value={it.doc_type}
                  onChange={(e) =>
                    setItem(i, { doc_type: e.target.value as Item["doc_type"] })
                  }
                >
                  {Object.entries(DOC_TYPE)
                    .filter(([k]) => k !== "unknown")
                    .map(([k, l]) => (
                      <option key={k} value={k}>
                        {l}
                      </option>
                    ))}
                </select>
              </Field>
              <Field label="Zeitraum" htmlFor={`it-p-${i}`}>
                <Input
                  id={`it-p-${i}`}
                  value={it.period_label}
                  onChange={(e) => setItem(i, { period_label: e.target.value })}
                  placeholder="11/2026"
                />
              </Field>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label={`Punkt ${i + 1} entfernen`}
                onClick={() => setItems(items.filter((_, j) => j !== i))}
                disabled={items.length === 1}
              >
                <Trash2 />
              </Button>
            </li>
          ))}
        </ol>
      </Panel>
      <div className="mt-6 flex justify-end">
        <SubmitButton
          pending={create.isPending}
          disabled={!v.client_id || items.some((x) => !x.label.trim())}
        >
          Anforderung senden
        </SubmitButton>
      </div>
    </form>
  );
}
