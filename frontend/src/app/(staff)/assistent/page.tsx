"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Bot,
  FileSearch,
  Loader2,
  MessageSquarePlus,
  Send,
  Trash2,
  User,
} from "lucide-react";
import Link from "next/link";
import { Suspense, useEffect, useRef, useState } from "react";
import { NoTaxAdvice } from "@/components/app/brand";
import { useListParams } from "@/components/app/data-table";
import {
  Field,
  FormDialog,
  toastError,
  useAction,
} from "@/components/app/form";
import { AiBadge, ClientSelect } from "@/components/app/kp";
import { PageHeader, ToneBadge } from "@/components/app/page";
import {
  EmptyState,
  ForbiddenState,
  LoadingState,
  QueryView,
} from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, streamSSE, type S } from "@/lib/api";
import { relative } from "@/lib/format";
import { useCan } from "@/lib/session";
import { cn } from "@/lib/utils";

type Cite = {
  id: string;
  title: string;
  excerpt?: string;
  content?: string;
  document_id?: string | null;
  rank: number;
  score: number;
  message_id?: string;
};
type Msg = {
  id: string;
  role: string;
  content: string;
  ai_generated?: boolean;
  pending?: boolean;
  citations?: Cite[];
  mode?: string;
};

function NewSession({ onCreated }: { onCreated: (id: string) => void }) {
  const [client, setClient] = useState("");
  const [title, setTitle] = useState("");
  const create = useAction(
    () =>
      api<S<"ChatSession">>("/assistant/sessions", {
        method: "POST",
        body: { client_id: client || undefined, title: title || undefined },
      }),
    {
      invalidate: [["assistant"]],
      onSuccess: (s) => onCreated(s.id),
    },
  );
  return (
    <FormDialog
      trigger={
        <Button className="w-full">
          <MessageSquarePlus /> Neues Gespräch
        </Button>
      }
      title="Neues Gespräch"
      description="Mit Mandant: Antworten nur aus dessen Belegen und Notizen. Ohne Mandant: nur aus der Wissensbasis der Kanzlei."
      submitLabel="Starten"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
    >
      <Field label="Mandant (optional)" htmlFor="as-c">
        <ClientSelect id="as-c" allowAll value={client} onChange={setClient} />
      </Field>
      <Field label="Titel (optional)" htmlFor="as-t">
        <Input
          id="as-t"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="z. B. Fragen zur USt 2026"
        />
      </Field>
    </FormDialog>
  );
}

function Citations({ items }: { items: Cite[] }) {
  if (!items.length) return null;
  return (
    <div className="mt-3 space-y-1.5">
      <p className="text-xs font-medium text-muted-foreground">Quellen</p>
      <ol className="space-y-1.5">
        {items.map((c, i) => (
          <li
            key={c.id}
            className="rounded-lg border bg-card px-3 py-2 text-xs"
          >
            <span className="font-medium">
              [{i + 1}]{" "}
              {c.document_id ? (
                <Link
                  className="text-primary hover:underline"
                  href={`/belege/${c.document_id}`}
                >
                  {c.title}
                </Link>
              ) : (
                c.title
              )}
            </span>
            <span className="ml-2 text-muted-foreground tabular">
              Relevanz {Math.round(c.score * 100)} %
            </span>
            {(c.excerpt || c.content) && (
              <span className="mt-1 line-clamp-2 block text-muted-foreground">
                {c.excerpt || c.content}
              </span>
            )}
          </li>
        ))}
      </ol>
    </div>
  );
}

function Chat({ id }: { id: string }) {
  const qc = useQueryClient();
  const t = useQuery({
    queryKey: ["assistant", "session", id],
    queryFn: () => api<S<"ChatTranscript">>(`/assistant/sessions/${id}`),
  });
  const [live, setLive] = useState<Msg[]>([]);
  const [question, setQuestion] = useState("");
  const [busy, setBusy] = useState<string | null>(null);
  const end = useRef<HTMLDivElement>(null);
  useEffect(() => {
    setLive([]);
  }, [id]);
  useEffect(
    () => {
      const box = end.current?.parentElement;
      if (box) box.scrollTop = box.scrollHeight;
    },
    [live, t.data],
  );

  const ask = async () => {
    const qtext = question.trim();
    if (qtext.length < 3 || busy) return;
    setQuestion("");
    setBusy("Suche in den Unterlagen …");
    const answer: Msg = {
      id: "live-a",
      role: "assistant",
      content: "",
      pending: true,
      ai_generated: true,
      citations: [],
    };
    setLive([{ id: "live-q", role: "user", content: qtext }, answer]);
    const patch = (p: Partial<Msg>) =>
      setLive((l) => l.map((m) => (m.id === "live-a" ? { ...m, ...p } : m)));
    let failed = "";
    try {
      await streamSSE(
        `/assistant/sessions/${id}/ask/stream`,
        { question: qtext },
        (ev, data) => {
          const d = data as Record<string, unknown>;
          if (ev === "status")
            setBusy(
              d.stage === "answering"
                ? "Formuliere Antwort …"
                : "Suche in den Unterlagen …",
            );
          else if (ev === "citations")
            patch({ citations: (d.citations as Cite[]) ?? [] });
          else if (ev === "delta")
            setLive((l) =>
              l.map((m) =>
                m.id === "live-a"
                  ? { ...m, content: m.content + String(d.text ?? "") }
                  : m,
              ),
            );
          else if (ev === "done") {
            const r = d.result as S<"AskResult">;
            patch({
              content: r.answer.content,
              pending: false,
              mode: r.mode,
              ai_generated: r.answer.ai_generated,
            });
          } else if (ev === "error")
            failed = String(d.detail ?? d.title ?? "Fehler");
        },
      );
      if (failed) throw new Error(failed);
      await qc.invalidateQueries({ queryKey: ["assistant"] });
      setLive([]);
    } catch (e) {
      toastError(e);
      patch({
        pending: false,
        content: "Die Frage konnte nicht beantwortet werden.",
      });
    } finally {
      setBusy(null);
    }
  };

  if (t.isPending) return <LoadingState className="p-6" />;
  if (!t.data) return null;
  const cites = t.data.citations ?? [];
  const msgs: Msg[] = [
    ...(t.data.messages ?? []).map((m) => ({
      ...m,
      citations: cites.filter((c) => c.message_id === m.id),
    })),
    ...live,
  ];
  return (
    <div className="flex h-full min-h-[60vh] flex-col">
      <div className="flex items-center justify-between gap-2 border-b px-5 py-3">
        <div className="min-w-0">
          <h2 className="truncate font-semibold">{t.data.session.title}</h2>
          <p className="text-xs text-muted-foreground">
            {t.data.session.client_id
              ? "Antworten nur aus den Unterlagen dieses Mandanten"
              : "Antworten aus der Wissensbasis der Kanzlei"}
          </p>
        </div>
        <AiBadge label="KI-Assistent" />
      </div>
      <div
        className="max-h-[65vh] flex-1 space-y-5 overflow-y-auto px-5 py-5 scrollbar-thin"
        aria-live="polite"
        tabIndex={0}
        role="log"
        aria-label="Gesprächsverlauf"
      >
        {!msgs.length && (
          <EmptyState
            icon={FileSearch}
            title="Stellen Sie eine Frage"
            hint="z. B. „Welche Telekom-Rechnungen gibt es 2026 und wie wurden sie kontiert?“"
          />
        )}
        {msgs.map((m) => (
          <div
            key={m.id}
            className={cn(
              "flex gap-3",
              m.role === "user" && "flex-row-reverse",
            )}
          >
            <span
              className={cn(
                "grid size-8 shrink-0 place-items-center rounded-full",
                m.role === "user"
                  ? "bg-primary text-primary-foreground"
                  : "bg-ai-soft text-ai",
              )}
            >
              {m.role === "user" ? (
                <User className="size-4" aria-label="Sie" />
              ) : (
                <Bot className="size-4" aria-label="Assistent" />
              )}
            </span>
            <div
              className={cn(
                "max-w-[85%] rounded-2xl px-4 py-3 text-sm",
                m.role === "user" ? "bg-primary-soft" : "border bg-muted/40",
              )}
            >
              {m.pending && !m.content ? (
                <span className="flex items-center gap-2 text-muted-foreground">
                  <Loader2 className="size-4 animate-spin" aria-hidden /> {busy}
                </span>
              ) : (
                <p className="leading-relaxed whitespace-pre-line">
                  {m.content}
                </p>
              )}
              {m.role !== "user" && m.mode === "extractive" && (
                <ToneBadge tone="neutral" className="mt-2">
                  Auszug aus Quellen, ohne Sprachmodell
                </ToneBadge>
              )}
              {m.role !== "user" && <Citations items={m.citations ?? []} />}
            </div>
          </div>
        ))}
        <div ref={end} />
      </div>
      <form
        className="border-t p-4"
        onSubmit={(e) => {
          e.preventDefault();
          ask();
        }}
      >
        <label htmlFor="ask" className="sr-only">
          Frage
        </label>
        <div className="flex items-end gap-2">
          <Textarea
            id="ask"
            rows={2}
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                ask();
              }
            }}
            placeholder="Frage zu Belegen, Buchungen oder Kanzleiwissen …"
            className="min-h-0 resize-none"
            maxLength={1000}
          />
          <Button
            type="submit"
            size="icon"
            disabled={!!busy || question.trim().length < 3}
            aria-label="Frage senden"
          >
            {busy ? <Loader2 className="animate-spin" /> : <Send />}
          </Button>
        </div>
        <NoTaxAdvice className="mt-2" />
      </form>
    </div>
  );
}

function Assistant() {
  const can = useCan();
  const lp = useListParams();
  const sessions = useQuery({
    queryKey: ["assistant", "sessions"],
    queryFn: () =>
      api<S<"ListChatSessionsRow">[] | null>("/assistant/sessions"),
  });
  const current = lp.get("s") || sessions.data?.[0]?.id || "";
  const del = useAction(
    (id: string) => api(`/assistant/sessions/${id}`, { method: "DELETE" }),
    {
      success: "Gespräch gelöscht.",
      invalidate: [["assistant"]],
      onSuccess: () => lp.set({ s: "" }),
    },
  );
  if (!can("assistant.use")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Assistent"
        description="Fragen an die eigenen Unterlagen. Jede Antwort nennt ihre Quellen; ohne passende Quelle sagt der Assistent das."
      />
      <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[18rem_1fr]">
        <aside className="space-y-3">
          <NewSession onCreated={(id) => lp.set({ s: id })} />
          <QueryView
            query={sessions}
            empty={
              <p className="px-1 text-sm text-muted-foreground">
                Noch keine Gespräche.
              </p>
            }
          >
            {(rows) => (
              <ul className="space-y-1">
                {(rows ?? []).map((s) => (
                  <li key={s.id} className="group flex items-center gap-1">
                    <button
                      type="button"
                      onClick={() => lp.set({ s: s.id })}
                      aria-current={s.id === current ? "true" : undefined}
                      className={cn(
                        "min-w-0 flex-1 rounded-xl px-3 py-2 text-left text-sm hover:bg-accent",
                        s.id === current && "bg-primary-soft text-primary",
                      )}
                    >
                      <span className="block truncate font-medium">
                        {s.title}
                      </span>
                      <span className="block truncate text-xs text-muted-foreground">
                        {s.client_name || "Kanzleiwissen"} ·{" "}
                        {relative(s.updated_at)}
                      </span>
                    </button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="opacity-60 group-hover:opacity-100"
                      aria-label={`${s.title} löschen`}
                      onClick={() => del.mutate(s.id)}
                    >
                      <Trash2 />
                    </Button>
                  </li>
                ))}
              </ul>
            )}
          </QueryView>
        </aside>
        <section className="min-w-0 overflow-hidden rounded-2xl border bg-card shadow-[var(--shadow-card)]">
          {current ? (
            <Chat id={current} />
          ) : (
            <EmptyState
              icon={Bot}
              title="Kein Gespräch gewählt"
              hint="Starten Sie ein neues Gespräch."
              className="m-6"
            />
          )}
        </section>
      </div>
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <Assistant />
    </Suspense>
  );
}
