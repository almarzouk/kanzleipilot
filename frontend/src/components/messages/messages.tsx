"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ArrowDownLeft, ArrowUpRight, Mail, PenLine } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import {
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { Field, FormDialog, useAction } from "@/components/app/form";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { ToneBadge } from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { relative } from "@/lib/format";
import { useList } from "@/lib/queries";
import { cn } from "@/lib/utils";

type Row = S<"ListMessagesRow">;

export function ComposeMessage({
  portal,
  defaultClient = "",
}: {
  portal?: boolean;
  defaultClient?: string;
}) {
  const [v, setV] = useState({
    client_id: defaultClient,
    subject: "",
    body: "",
  });
  const send = useAction(
    () =>
      api("/messages", {
        method: "POST",
        body: {
          subject: v.subject,
          body: v.body,
          client_id: portal ? undefined : v.client_id,
        },
      }),
    {
      success: "Nachricht gesendet.",
      invalidate: [["messages"]],
      onSuccess: () =>
        setV({ client_id: defaultClient, subject: "", body: "" }),
    },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <PenLine /> Neue Nachricht
        </Button>
      }
      title={
        portal ? "Nachricht an Ihre Kanzlei" : "Sichere Nachricht an Mandanten"
      }
      description="Nachrichten werden verschlüsselt übertragen und nur im Portal angezeigt, nicht per E-Mail."
      submitLabel="Senden"
      onSubmit={() => send.mutateAsync()}
      pending={send.isPending}
      disabled={
        (!portal && !v.client_id) ||
        v.subject.trim().length < 2 ||
        v.body.trim().length < 2
      }
      wide
    >
      {!portal && (
        <Field label="Mandant" htmlFor="ms-c" required>
          <ClientSelect
            id="ms-c"
            value={v.client_id}
            onChange={(c) => setV({ ...v, client_id: c })}
          />
        </Field>
      )}
      <Field label="Betreff" htmlFor="ms-s" required>
        <Input
          id="ms-s"
          value={v.subject}
          onChange={(e) => setV({ ...v, subject: e.target.value })}
          maxLength={200}
        />
      </Field>
      <Field label="Nachricht" htmlFor="ms-b" required>
        <Textarea
          id="ms-b"
          rows={7}
          value={v.body}
          onChange={(e) => setV({ ...v, body: e.target.value })}
        />
      </Field>
    </FormDialog>
  );
}

function MessageItem({ m, portal }: { m: Row; portal?: boolean }) {
  const [open, setOpen] = useState(false);
  const qc = useQueryClient();
  const incoming = portal
    ? m.direction === "to_client"
    : m.direction === "from_client";
  const unread = incoming && !m.read_at;
  const toggle = async () => {
    setOpen(!open);
    if (!open && unread) {
      await api(`/messages/${m.id}/read`, { method: "POST" }).catch(
        () => undefined,
      );
      qc.invalidateQueries({ queryKey: ["messages"] });
      qc.invalidateQueries({ queryKey: ["dashboard"] });
    }
  };
  return (
    <li
      className={cn(
        "rounded-2xl border bg-card shadow-[var(--shadow-card)]",
        unread && "border-primary/40",
      )}
    >
      <button
        type="button"
        onClick={toggle}
        aria-expanded={open}
        className="flex w-full items-start gap-3 p-4 text-left"
      >
        <span
          className={cn(
            "mt-0.5 grid size-8 shrink-0 place-items-center rounded-full",
            incoming
              ? "bg-primary-soft text-primary"
              : "bg-muted text-muted-foreground",
          )}
        >
          {incoming ? (
            <ArrowDownLeft className="size-4" aria-hidden />
          ) : (
            <ArrowUpRight className="size-4" aria-hidden />
          )}
        </span>
        <span className="min-w-0 flex-1">
          <span className="flex flex-wrap items-center gap-2">
            <span
              className={cn(
                "truncate",
                unread ? "font-semibold" : "font-medium",
              )}
            >
              {m.subject}
            </span>
            {unread && <ToneBadge tone="primary">Neu</ToneBadge>}
            {m.letter_id && <ToneBadge tone="neutral">Schreiben</ToneBadge>}
          </span>
          <span className="block truncate text-xs text-muted-foreground">
            {portal
              ? incoming
                ? m.sender_name || "Ihre Kanzlei"
                : "Sie"
              : `${m.client_name} · ${incoming ? "vom Mandanten" : `von ${m.sender_name || "Kanzlei"}`}`}{" "}
            · {relative(m.created_at)}
          </span>
          {!open && (
            <span className="mt-1 line-clamp-1 text-sm text-muted-foreground">
              {m.body}
            </span>
          )}
        </span>
      </button>
      {open && (
        <div className="border-t px-4 py-4 sm:pl-15">
          <p className="text-sm leading-relaxed whitespace-pre-line">
            {m.body}
          </p>
          {m.document_id && (
            <Link
              href={`${portal ? "/portal/belege" : "/belege"}/${m.document_id}`}
              className="mt-3 inline-block text-sm text-primary hover:underline"
            >
              Zugehöriger Beleg
            </Link>
          )}
        </div>
      )}
    </li>
  );
}

export function MessagesView({ portal }: { portal?: boolean }) {
  const lp = useListParams();
  const list = useList<Row>("messages", "/messages", {
    page: lp.page,
    per_page: 20,
    direction: lp.get("direction"),
    client_id: portal ? undefined : lp.get("client_id"),
  });
  return (
    <>
      <Toolbar>
        <FilterSelect
          label="Richtung"
          emptyLabel="Alle Nachrichten"
          value={lp.get("direction")}
          onChange={(v) => lp.set({ direction: v })}
          options={
            portal
              ? [
                  { value: "to_client", label: "Von der Kanzlei" },
                  { value: "from_client", label: "Von mir gesendet" },
                ]
              : [
                  { value: "from_client", label: "Vom Mandanten" },
                  { value: "to_client", label: "An Mandanten" },
                ]
          }
        />
        {!portal && (
          <div className="sm:w-72">
            <ClientSelect
              allowAll
              value={lp.get("client_id")}
              onChange={(v) => lp.set({ client_id: v })}
            />
          </div>
        )}
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={Mail} title="Keine Nachrichten" />}
      >
        {(p) => (
          <>
            <ul className="space-y-3">
              {(p.items ?? []).map((m) => (
                <MessageItem key={m.id} m={m} portal={portal} />
              ))}
            </ul>
            <PagedFooter
              data={p}
              page={lp.page}
              onPage={(n) => lp.set({ page: n }, false)}
            />
          </>
        )}
      </QueryView>
    </>
  );
}
