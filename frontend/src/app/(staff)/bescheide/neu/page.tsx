"use client";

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
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import { parseEuro, todayIso } from "@/lib/format";
import { ASSESSMENT_FIELDS, TAX_TYPE } from "@/lib/labels";
import { useCan } from "@/lib/session";

type TaxType = S<"AssessmentInput">["tax_type"];

export default function NewAssessment() {
  const can = useCan();
  const router = useRouter();
  const [client, setClient] = useState("");
  const [type, setType] = useState<TaxType>("est");
  const [year, setYear] = useState(new Date().getFullYear() - 1);
  const [issued, setIssued] = useState(todayIso());
  const [vals, setVals] = useState<Record<string, string>>({});
  const fields = ASSESSMENT_FIELDS[type] ?? [];
  const create = useAction(
    () => {
      const figures: Record<string, number> = {};
      for (const f of fields) {
        const c = parseEuro(vals[f.key] ?? "");
        if (c != null) figures[f.key] = c;
      }
      return api<S<"AssessmentDetail">>("/assessments", {
        method: "POST",
        body: {
          client_id: client,
          tax_type: type,
          tax_year: year,
          issued_on: issued,
          figures,
        },
      });
    },
    {
      success: "Bescheid erfasst und verglichen.",
      invalidate: [["assessments"], ["dashboard"]],
      onSuccess: (d) => router.push(`/bescheide/${d.assessment.id}`),
    },
  );
  if (!can("assessments.manage")) return <ForbiddenState />;
  return (
    <form
      className="mx-auto max-w-3xl"
      onSubmit={(e) => {
        e.preventDefault();
        create.mutate();
      }}
    >
      <PageHeader
        title="Bescheid erfassen"
        back={{ href: "/bescheide", label: "Steuerbescheide" }}
        description="Hochgeladene Bescheide werden automatisch erkannt. Hier erfassen Sie einen Bescheid von Hand."
      />
      <Panel className="mb-6">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field
            label="Mandant"
            htmlFor="as-c"
            required
            className="sm:col-span-2"
          >
            <ClientSelect
              id="as-c"
              value={client}
              onChange={setClient}
              required
            />
          </Field>
          <Field label="Steuerart" htmlFor="as-t" required>
            <select
              id="as-t"
              className={selectClass}
              value={type}
              onChange={(e) => setType(e.target.value as TaxType)}
            >
              {Object.entries(TAX_TYPE).map(([k, l]) => (
                <option key={k} value={k}>
                  {l}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Steuerjahr" htmlFor="as-y" required>
            <Input
              id="as-y"
              type="number"
              min={2015}
              max={2100}
              value={year}
              onChange={(e) => setYear(Number(e.target.value))}
            />
          </Field>
          <Field
            label="Bescheid vom"
            htmlFor="as-i"
            required
            hint="Bekanntgabe gilt nach der Vier-Tage-Regel als erfolgt."
          >
            <Input
              id="as-i"
              type="date"
              value={issued}
              onChange={(e) => setIssued(e.target.value)}
            />
          </Field>
        </div>
      </Panel>
      <Panel
        title="Festgesetzte Werte"
        description="Beträge in Euro, wie im Bescheid. Leere Felder werden nicht verglichen."
      >
        <div className="grid gap-4 sm:grid-cols-2">
          {fields.map((f) => (
            <Field key={f.key} label={f.label} htmlFor={`fg-${f.key}`}>
              <Input
                id={`fg-${f.key}`}
                inputMode="decimal"
                placeholder="0,00"
                value={vals[f.key] ?? ""}
                onChange={(e) => setVals({ ...vals, [f.key]: e.target.value })}
              />
            </Field>
          ))}
        </div>
      </Panel>
      <div className="mt-6 flex justify-end">
        <SubmitButton pending={create.isPending} disabled={!client}>
          Erfassen und vergleichen
        </SubmitButton>
      </div>
    </form>
  );
}
