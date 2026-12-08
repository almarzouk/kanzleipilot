"use client";

import { useQuery } from "@tanstack/react-query";
import { Save, Send, Trash2 } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useEffect, useState } from "react";
import { NoTaxAdvice } from "@/components/app/brand";
import { ActionDialog, Field, useAction } from "@/components/app/form";
import { AiBadge } from "@/components/app/kp";
import {
  KeyValues,
  PageHeader,
  Panel,
  StatusBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { fmtDateTime } from "@/lib/format";
import { LETTER_KIND, LETTER_STATUS } from "@/lib/labels";
import { useCan } from "@/lib/session";

export default function LetterEditor({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const can = useCan();
  const router = useRouter();
  const q = useQuery({
    queryKey: ["letters", "one", id],
    queryFn: () => api<S<"GetLetterDraftRow">>(`/letters/${id}`),
  });
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  useEffect(() => {
    if (q.data) {
      setSubject(q.data.subject);
      setBody(q.data.body);
    }
  }, [q.data]);
  const save = useAction(
    () => api(`/letters/${id}`, { method: "PUT", body: { subject, body } }),
    { success: "Entwurf gespeichert.", invalidate: [["letters"]] },
  );
  const approve = useAction(
    async () => {
      if (q.data && (subject !== q.data.subject || body !== q.data.body))
        await api(`/letters/${id}`, { method: "PUT", body: { subject, body } });
      return api<S<"LetterDraft">>(`/letters/${id}/approve`, {
        method: "POST",
      });
    },
    {
      success: (l) =>
        l.status === "sent"
          ? "Freigegeben und sicher an den Mandanten gesendet."
          : "Einspruch freigegeben.",
      invalidate: [["letters"], ["messages"], ["assessments"], ["dashboard"]],
    },
  );
  const discard = useAction(
    () => api(`/letters/${id}/discard`, { method: "POST" }),
    {
      success: "Entwurf verworfen.",
      invalidate: [["letters"]],
      onSuccess: () => router.push("/schreiben"),
    },
  );
  return (
    <QueryView query={q}>
      {(l) => {
        const draft = l.status === "draft";
        const canApprove =
          l.kind === "objection"
            ? can("objections.approve")
            : can("letters.approve");
        return (
          <>
            <PageHeader
              title={l.subject}
              back={{ href: "/schreiben", label: "Schreiben" }}
              meta={
                <>
                  <StatusBadge map={LETTER_STATUS} value={l.status} />
                  <span className="text-sm text-muted-foreground">
                    {LETTER_KIND[l.kind] ?? l.kind}
                  </span>
                  {l.ai_generated && <AiBadge label="KI-Entwurf" />}
                </>
              }
              actions={
                draft && (
                  <>
                    <ActionDialog
                      trigger={
                        <Button variant="ghost">
                          <Trash2 /> Verwerfen
                        </Button>
                      }
                      title="Entwurf verwerfen?"
                      confirmLabel="Verwerfen"
                      destructive
                      onConfirm={() => discard.mutateAsync()}
                      pending={discard.isPending}
                    />
                    <Button
                      variant="outline"
                      onClick={() => save.mutate()}
                      disabled={save.isPending}
                    >
                      <Save /> Speichern
                    </Button>
                    {canApprove && (
                      <ActionDialog
                        trigger={
                          <Button>
                            <Send />{" "}
                            {l.kind === "objection"
                              ? "Einspruch freigeben"
                              : "Freigeben und senden"}
                          </Button>
                        }
                        title={
                          l.kind === "objection"
                            ? "Einspruch freigeben?"
                            : "Schreiben freigeben und senden?"
                        }
                        description={
                          l.kind === "objection"
                            ? "Der Einspruch wird als freigegeben markiert und kann beim Finanzamt eingereicht werden."
                            : `Das Schreiben geht als sichere Nachricht an ${l.client_name}. Das lässt sich nicht zurücknehmen.`
                        }
                        confirmLabel="Freigeben"
                        onConfirm={() => approve.mutateAsync()}
                        pending={approve.isPending}
                      />
                    )}
                  </>
                )
              }
            />
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1fr_20rem]">
              <Panel>
                <div className="space-y-4">
                  <Field label="Betreff" htmlFor="lt-s">
                    <Input
                      id="lt-s"
                      value={subject}
                      onChange={(e) => setSubject(e.target.value)}
                      readOnly={!draft}
                    />
                  </Field>
                  <Field label="Text" htmlFor="lt-b">
                    <Textarea
                      id="lt-b"
                      rows={18}
                      className="font-[inherit] leading-relaxed"
                      value={body}
                      onChange={(e) => setBody(e.target.value)}
                      readOnly={!draft}
                    />
                  </Field>
                </div>
              </Panel>
              <div className="space-y-6">
                <Panel title="Angaben">
                  <KeyValues
                    className="sm:grid-cols-1"
                    items={[
                      [
                        "Mandant",
                        <Link
                          key="c"
                          className="text-primary hover:underline"
                          href={`/mandanten/${l.client_id}`}
                        >
                          {l.client_name}
                        </Link>,
                      ],
                      ["Erstellt", fmtDateTime(l.created_at)],
                      ["Freigegeben", fmtDateTime(l.approved_at)],
                      ["Versendet", fmtDateTime(l.sent_at)],
                    ]}
                  />
                  {l.assessment_id && (
                    <Link
                      className="mt-4 inline-block text-sm text-primary hover:underline"
                      href={`/bescheide/${l.assessment_id}`}
                    >
                      Zum Bescheid
                    </Link>
                  )}
                </Panel>
                {l.ai_generated && (
                  <Panel title="KI-Hinweis">
                    <p className="text-sm text-muted-foreground">
                      Dieser Text wurde von einem Sprachmodell vorformuliert.
                      Bitte Inhalt, Zahlen und Fristen prüfen.
                    </p>
                    <NoTaxAdvice className="mt-2" />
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
