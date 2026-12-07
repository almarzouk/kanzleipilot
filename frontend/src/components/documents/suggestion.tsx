"use client";

import { Check, PencilLine, X } from "lucide-react";
import { useState } from "react";
import {
  Field,
  SubmitButton,
  selectClass,
  useAction,
} from "@/components/app/form";
import { AiBadge, ConfidenceBadge } from "@/components/app/kp";
import { Money, StatusBadge, ToneBadge } from "@/components/app/page";
import { NoTaxAdvice } from "@/components/app/brand";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { SUGGESTION_SOURCE, SUGGESTION_STATUS } from "@/lib/labels";
import { useAccounts, useTaxKeys } from "@/lib/queries";
import { cn } from "@/lib/utils";

export interface SuggestionLike {
  id: string;
  account_number: string;
  account_name?: string;
  tax_key: string;
  amount_cents: number;
  booking_date: string;
  booking_text: string;
  contra_account: string;
  confidence: number;
  reasoning: string;
  source: string;
  status: string;
}

const INVALIDATE = [["documents"], ["review"], ["dashboard"], ["clients"]];

/** Vorschlag mit Bestätigen / Korrigieren (+ Regel) / Ablehnen. */
export function SuggestionCard({
  s,
  chart,
  canDecide,
  compact,
  onDecided,
}: {
  s: SuggestionLike;
  chart: string;
  canDecide: boolean;
  compact?: boolean;
  onDecided?: () => void;
}) {
  const [mode, setMode] = useState<"view" | "correct" | "reject">("view");
  const accounts = useAccounts(chart);
  const taxKeys = useTaxKeys();
  const name =
    s.account_name ||
    accounts.data?.find((a) => a.number === s.account_number)?.name ||
    "";
  const [account, setAccount] = useState(s.account_number);
  const [taxKey, setTaxKey] = useState(s.tax_key);
  const [text, setText] = useState(s.booking_text);
  const [rule, setRule] = useState(true);
  const [comment, setComment] = useState("");

  const confirm = useAction(
    () =>
      api<S<"DecisionResult">>(`/suggestions/${s.id}/confirm`, {
        method: "POST",
        body: { comment: "" },
      }),
    {
      success: "Buchung freigegeben.",
      invalidate: INVALIDATE,
      onSuccess: onDecided,
    },
  );
  const correct = useAction(
    () =>
      api<S<"DecisionResult">>(`/suggestions/${s.id}/correct`, {
        method: "POST",
        body: {
          account_number: account,
          tax_key: taxKey,
          booking_text: text.slice(0, 60),
          create_rule: rule,
          comment,
        },
      }),
    {
      success: (r) =>
        r.rule
          ? "Korrigiert und Regel für den Mandanten gespeichert."
          : "Korrigiert und gebucht.",
      invalidate: INVALIDATE,
      onSuccess: onDecided,
    },
  );
  const reject = useAction(
    () =>
      api(`/suggestions/${s.id}/reject`, { method: "POST", body: { comment } }),
    {
      success: "Vorschlag abgelehnt.",
      invalidate: INVALIDATE,
      onSuccess: onDecided,
    },
  );

  const open = s.status === "open";
  const src = SUGGESTION_SOURCE[s.source];
  return (
    <div
      className={cn(
        "rounded-2xl border p-4",
        s.source === "model"
          ? "border-ai/25 bg-ai-soft/40"
          : s.source === "rule"
            ? "border-success/25 bg-success-soft/40"
            : "bg-card",
      )}
    >
      <div className="flex flex-wrap items-center gap-2">
        {s.source === "model" ? (
          <AiBadge label="KI-Vorschlag" />
        ) : (
          <StatusBadge map={SUGGESTION_SOURCE} value={s.source} />
        )}
        <ConfidenceBadge value={s.confidence} />
        {!open && <StatusBadge map={SUGGESTION_STATUS} value={s.status} />}
        <span className="ml-auto text-sm text-muted-foreground">
          {fmtDate(s.booking_date)}
        </span>
      </div>
      <div className="mt-3 grid gap-x-6 gap-y-2 text-sm sm:grid-cols-[auto_1fr]">
        <span className="text-muted-foreground">Konto</span>
        <span className="font-medium">
          {s.account_number} {name}
        </span>
        <span className="text-muted-foreground">Gegenkonto</span>
        <span>{s.contra_account}</span>
        <span className="text-muted-foreground">Steuerschlüssel</span>
        <span>
          BU {s.tax_key} {taxKeys.data?.find((k) => k.key === s.tax_key)?.label}
        </span>
        <span className="text-muted-foreground">Betrag</span>
        <Money cents={s.amount_cents} strong />
        {!compact && (
          <>
            <span className="text-muted-foreground">Buchungstext</span>
            <span>{s.booking_text}</span>
          </>
        )}
      </div>
      {s.reasoning && (
        <p className="mt-3 rounded-xl bg-card/70 px-3 py-2 text-sm">
          <span className="font-medium">Begründung: </span>
          {s.reasoning}
        </p>
      )}
      {s.source === "model" && <NoTaxAdvice className="mt-2" />}
      {src && s.source === "rule" && (
        <p className="mt-2 text-xs text-muted-foreground">
          Gelernte Regeln haben Vorrang vor jedem Modellvorschlag.
        </p>
      )}

      {open && canDecide && mode === "view" && (
        <div className="mt-4 flex flex-wrap gap-2">
          <Button onClick={() => confirm.mutate()} disabled={confirm.isPending}>
            <Check /> Bestätigen und buchen
          </Button>
          <Button variant="outline" onClick={() => setMode("correct")}>
            <PencilLine /> Korrigieren
          </Button>
          <Button variant="ghost" onClick={() => setMode("reject")}>
            <X /> Ablehnen
          </Button>
        </div>
      )}

      {open && canDecide && mode === "correct" && (
        <form
          className="mt-4 space-y-3 rounded-xl border bg-card p-3"
          onSubmit={(e) => {
            e.preventDefault();
            correct.mutate();
          }}
        >
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label="Konto" htmlFor={`acc-${s.id}`}>
              <select
                id={`acc-${s.id}`}
                className={selectClass}
                value={account}
                onChange={(e) => setAccount(e.target.value)}
              >
                {(accounts.data ?? []).map((a) => (
                  <option key={a.number} value={a.number}>
                    {a.number} {a.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Steuerschlüssel" htmlFor={`bu-${s.id}`}>
              <select
                id={`bu-${s.id}`}
                className={selectClass}
                value={taxKey}
                onChange={(e) => setTaxKey(e.target.value)}
              >
                {(taxKeys.data ?? []).map((k) => (
                  <option key={k.key} value={k.key}>
                    {k.key} · {k.label}
                  </option>
                ))}
              </select>
            </Field>
            <Field
              label="Buchungstext"
              htmlFor={`txt-${s.id}`}
              className="sm:col-span-2"
            >
              <Input
                id={`txt-${s.id}`}
                value={text}
                maxLength={60}
                onChange={(e) => setText(e.target.value)}
              />
            </Field>
            <Field
              label="Kommentar (optional)"
              htmlFor={`cm-${s.id}`}
              className="sm:col-span-2"
            >
              <Input
                id={`cm-${s.id}`}
                value={comment}
                onChange={(e) => setComment(e.target.value)}
              />
            </Field>
          </div>
          <label className="flex items-start gap-2 text-sm">
            <input
              type="checkbox"
              className="mt-0.5 size-4 accent-[var(--primary)]"
              checked={rule}
              onChange={(e) => setRule(e.target.checked)}
            />
            <span>
              Als Regel für diesen Mandanten merken
              <span className="block text-xs text-muted-foreground">
                Künftige Belege desselben Lieferanten werden dann automatisch so
                vorgeschlagen.
              </span>
            </span>
          </label>
          <div className="flex gap-2">
            <SubmitButton pending={correct.isPending}>
              Korrektur buchen
            </SubmitButton>
            <Button
              type="button"
              variant="ghost"
              onClick={() => setMode("view")}
            >
              Abbrechen
            </Button>
          </div>
        </form>
      )}

      {open && canDecide && mode === "reject" && (
        <form
          className="mt-4 space-y-3 rounded-xl border bg-card p-3"
          onSubmit={(e) => {
            e.preventDefault();
            reject.mutate();
          }}
        >
          <Field label="Grund" htmlFor={`rj-${s.id}`} required>
            <Input
              id={`rj-${s.id}`}
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder="z. B. Privatausgabe, nicht buchen"
            />
          </Field>
          <div className="flex gap-2">
            <SubmitButton
              variant="destructive"
              pending={reject.isPending}
              disabled={comment.trim().length < 3}
            >
              Ablehnen
            </SubmitButton>
            <Button
              type="button"
              variant="ghost"
              onClick={() => setMode("view")}
            >
              Abbrechen
            </Button>
          </div>
        </form>
      )}
      {open && !canDecide && (
        <ToneBadge tone="neutral" className="mt-3">
          Freigabe durch Sachbearbeitung oder Berater
        </ToneBadge>
      )}
    </div>
  );
}
