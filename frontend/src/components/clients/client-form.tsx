"use client";

import { useState } from "react";
import { Field, SubmitButton, selectClass } from "@/components/app/form";
import { Panel } from "@/components/app/page";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { ApiError, type S } from "@/lib/api";
import { CLIENT_STATUS, LEGAL_FORMS, VAT_PERIOD } from "@/lib/labels";
import { useStaffOptions } from "@/lib/queries";

export type ClientInput = S<"ClientInput">;

export const emptyClient: ClientInput = {
  name: "",
  legal_form: "GmbH",
  industry: "",
  street: "",
  zip: "",
  city: "",
  email: "",
  phone: "",
  tax_number: "",
  vat_id: "",
  iban: "",
  chart: "SKR03",
  vat_period: "monthly",
  permanent_extension: true,
  status: "active",
  notes: "",
};

export function ClientForm({
  initial,
  onSubmit,
  pending,
  error,
  submitLabel,
}: {
  initial: ClientInput;
  onSubmit: (v: ClientInput) => void;
  pending?: boolean;
  error?: unknown;
  submitLabel: string;
}) {
  const [v, setV] = useState<ClientInput>(initial);
  const staff = useStaffOptions();
  const set = <K extends keyof ClientInput>(k: K, val: ClientInput[K]) =>
    setV((s) => ({ ...s, [k]: val }));
  const err = (k: string) =>
    error instanceof ApiError ? error.fieldError(k) : undefined;
  const text = (
    k: keyof ClientInput,
    label: string,
    props: React.ComponentProps<typeof Input> = {},
    required = false,
  ) => (
    <Field label={label} htmlFor={`c-${k}`} error={err(k)} required={required}>
      <Input
        id={`c-${k}`}
        value={String(v[k] ?? "")}
        onChange={(e) => set(k, e.target.value as never)}
        {...props}
      />
    </Field>
  );
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit({ ...v, responsible_id: v.responsible_id || undefined });
      }}
      className="space-y-6"
    >
      <Panel title="Stammdaten">
        <div className="grid gap-4 sm:grid-cols-2">
          {text(
            "name",
            "Name / Firma",
            { required: true, maxLength: 160 },
            true,
          )}
          <Field label="Rechtsform" htmlFor="c-lf">
            <select
              id="c-lf"
              className={selectClass}
              value={v.legal_form}
              onChange={(e) =>
                set("legal_form", e.target.value as ClientInput["legal_form"])
              }
            >
              {LEGAL_FORMS.map((f) => (
                <option key={f}>{f}</option>
              ))}
            </select>
          </Field>
          {text("industry", "Branche")}
          <Field label="Status" htmlFor="c-st">
            <select
              id="c-st"
              className={selectClass}
              value={v.status}
              onChange={(e) =>
                set("status", e.target.value as ClientInput["status"])
              }
            >
              {Object.entries(CLIENT_STATUS).map(([k, s]) => (
                <option key={k} value={k}>
                  {s.label}
                </option>
              ))}
            </select>
          </Field>
          {text("street", "Straße und Hausnummer")}
          <div className="grid grid-cols-[7rem_1fr] gap-3">
            {text("zip", "PLZ", { inputMode: "numeric", maxLength: 5 })}
            {text("city", "Ort")}
          </div>
          {text("email", "E-Mail", { type: "email" })}
          {text("phone", "Telefon", { type: "tel" })}
        </div>
      </Panel>
      <Panel title="Steuern und Buchhaltung">
        <div className="grid gap-4 sm:grid-cols-2">
          {text("tax_number", "Steuernummer", { placeholder: "215/5812/3456" })}
          {text("vat_id", "USt-IdNr.", { placeholder: "DE123456789" })}
          {text("iban", "IBAN", { placeholder: "DE…" })}
          <Field
            label="Kontenrahmen"
            htmlFor="c-chart"
            hint="Bestimmt die Kontonummern in Vorschlägen und im DATEV-Export."
          >
            <select
              id="c-chart"
              className={selectClass}
              value={v.chart}
              onChange={(e) =>
                set("chart", e.target.value as ClientInput["chart"])
              }
            >
              <option value="SKR03">SKR03</option>
              <option value="SKR04">SKR04</option>
            </select>
          </Field>
          <Field label="USt-Voranmeldung" htmlFor="c-vp">
            <select
              id="c-vp"
              className={selectClass}
              value={v.vat_period}
              onChange={(e) =>
                set("vat_period", e.target.value as ClientInput["vat_period"])
              }
            >
              {Object.entries(VAT_PERIOD).map(([k, l]) => (
                <option key={k} value={k}>
                  {l}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Verantwortlich" htmlFor="c-resp">
            <select
              id="c-resp"
              className={selectClass}
              value={v.responsible_id ?? ""}
              onChange={(e) => set("responsible_id", e.target.value)}
            >
              <option value="">– keine Angabe –</option>
              {(staff.data ?? []).map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
          </Field>
          <label className="flex items-center gap-2 text-sm sm:col-span-2">
            <input
              type="checkbox"
              checked={v.permanent_extension}
              onChange={(e) => set("permanent_extension", e.target.checked)}
              className="size-4 accent-[var(--primary)]"
            />
            Dauerfristverlängerung (Voranmeldung einen Monat später)
          </label>
          <Field label="Notizen" htmlFor="c-notes" className="sm:col-span-2">
            <Textarea
              id="c-notes"
              rows={3}
              value={v.notes}
              onChange={(e) => set("notes", e.target.value)}
            />
          </Field>
        </div>
      </Panel>
      <div className="flex justify-end">
        <SubmitButton pending={pending} disabled={!v.name.trim()}>
          {submitLabel}
        </SubmitButton>
      </div>
    </form>
  );
}
