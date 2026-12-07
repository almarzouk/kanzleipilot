"use client";

import { useQuery } from "@tanstack/react-query";
import { BookOpenText, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { DataTable } from "@/components/app/data-table";
import { Field, FormDialog, useAction } from "@/components/app/form";
import { PageHeader, ToneBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { fmtDate, number } from "@/lib/format";
import { useCan } from "@/lib/session";

type Row = S<"ListKnowledgeSourcesRow">;
const KIND: Record<string, string> = {
  note: "Notiz",
  document: "Beleg",
  letter: "Schreiben",
  template: "Vorlage",
};

function NewNote() {
  const [v, setV] = useState({ title: "", content: "" });
  const create = useAction(
    () => api("/knowledge", { method: "POST", body: v }),
    {
      success: "Notiz gespeichert und für den Assistenten aufbereitet.",
      invalidate: [["knowledge"]],
      onSuccess: () => setV({ title: "", content: "" }),
    },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Notiz
        </Button>
      }
      title="Kanzleiwissen ergänzen"
      description="Interne Arbeitsanweisungen oder Hinweise. Der Assistent nutzt sie als Quelle für Fragen ohne Mandantenbezug."
      submitLabel="Speichern"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={v.title.trim().length < 3 || v.content.trim().length < 20}
      wide
    >
      <Field label="Titel" htmlFor="kn-t" required>
        <Input
          id="kn-t"
          value={v.title}
          onChange={(e) => setV({ ...v, title: e.target.value })}
        />
      </Field>
      <Field
        label="Inhalt"
        htmlFor="kn-c"
        required
        hint="Mindestens 20 Zeichen"
      >
        <Textarea
          id="kn-c"
          rows={10}
          value={v.content}
          onChange={(e) => setV({ ...v, content: e.target.value })}
        />
      </Field>
    </FormDialog>
  );
}

export default function Knowledge() {
  const can = useCan();
  const q = useQuery({
    queryKey: ["knowledge"],
    queryFn: () => api<Row[] | null>("/knowledge"),
  });
  const del = useAction(
    (id: string) => api(`/knowledge/${id}`, { method: "DELETE" }),
    { success: "Quelle entfernt.", invalidate: [["knowledge"]] },
  );
  if (!can("assistant.use")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Wissensbasis"
        description="Quellen, aus denen der Assistent antwortet. Belege eines Mandanten sind nur in Gesprächen zu diesem Mandanten sichtbar."
        actions={can("knowledge.manage") && <NewNote />}
      />
      <QueryView
        query={q}
        empty={<EmptyState icon={BookOpenText} title="Noch keine Quellen" />}
      >
        {(rows) => (
          <DataTable<Row>
            caption="Wissensquellen"
            rows={rows ?? []}
            rowKey={(r) => r.id}
            columns={[
              {
                key: "t",
                header: "Quelle",
                primary: true,
                cell: (r) => r.title,
              },
              {
                key: "k",
                header: "Art",
                cell: (r) => (
                  <ToneBadge tone="neutral">{KIND[r.kind] ?? r.kind}</ToneBadge>
                ),
              },
              {
                key: "s",
                header: "Bereich",
                cell: (r) =>
                  r.client_id ? (
                    <ToneBadge tone="info">Mandant</ToneBadge>
                  ) : (
                    <ToneBadge tone="primary">Kanzlei</ToneBadge>
                  ),
              },
              {
                key: "c",
                header: "Abschnitte",
                align: "right",
                cell: (r) => number(r.chunk_count),
              },
              {
                key: "d",
                header: "Angelegt",
                hideOnMobile: true,
                cell: (r) => fmtDate(r.created_at),
              },
              {
                key: "x",
                header: <span className="sr-only">Aktion</span>,
                cell: (r) =>
                  can("knowledge.manage") &&
                  r.kind === "note" && (
                    <Button
                      variant="ghost"
                      size="sm"
                      aria-label={`${r.title} entfernen`}
                      onClick={() => del.mutate(r.id)}
                    >
                      <Trash2 />
                    </Button>
                  ),
              },
            ]}
          />
        )}
      </QueryView>
    </>
  );
}
