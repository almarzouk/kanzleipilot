"use client";

import { Plus, Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Field, SubmitButton, useAction } from "@/components/app/form";
import { ClientSelect } from "@/components/app/kp";
import { PageHeader, Panel } from "@/components/app/page";
import { ForbiddenState } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import { parseEuro } from "@/lib/format";
import { useCan } from "@/lib/session";

function lastMonth() {
  const d = new Date();
  return [
    new Date(Date.UTC(d.getFullYear(), d.getMonth() - 1, 1))
      .toISOString()
      .slice(0, 10),
    new Date(Date.UTC(d.getFullYear(), d.getMonth(), 0))
      .toISOString()
      .slice(0, 10),
  ];
}

export default function NewFee() {
  const can = useCan();
  const router = useRouter();
  const [f0, f1] = lastMonth();
  const [client, setClient] = useState("");
  const [from, setFrom] = useState(f0!);
  const [to, setTo] = useState(f1!);
  const [flat, setFlat] = useState<{ description: string; amount: string }[]>([
    { description: "Finanzbuchhaltung (Pauschale)", amount: "" },
  ]);
  const create = useAction(
    () =>
      api<S<"FeeInvoiceDetail">>("/fee-invoices", {
        method: "POST",
        body: {
          client_id: client,
          period_from: from,
          period_to: to,
          flat_fees: flat
            .filter((x) => x.description.trim() && parseEuro(x.amount))
            .map((x) => ({
              description: x.description.trim(),
              net_cents: parseEuro(x.amount)!,
            })),
        },
      }),
    {
      success: "Rechnung gestellt.",
      invalidate: [["fees"], ["time"]],
      onSuccess: (d) => router.push(`/honorar/${d.invoice.id}`),
    },
  );
  if (!can("fees.manage")) return <ForbiddenState />;
  return (
    <form
      className="mx-auto max-w-3xl"
      onSubmit={(e) => {
        e.preventDefault();
        create.mutate();
      }}
    >
      <PageHeader
        title="Honorarrechnung erstellen"
        back={{ href: "/honorar", label: "Honorar" }}
        description="Abrechenbare, offene Zeiten im Zeitraum werden zum Stundensatz der Kanzlei übernommen."
      />
      <Panel className="mb-6">
        <div className="grid gap-4 sm:grid-cols-3">
          <Field label="Mandant" htmlFor="fe-c" required>
            <ClientSelect
              id="fe-c"
              value={client}
              onChange={setClient}
              required
            />
          </Field>
          <Field label="Leistungszeitraum von" htmlFor="fe-f" required>
            <Input
              id="fe-f"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
            />
          </Field>
          <Field label="bis" htmlFor="fe-t" required>
            <Input
              id="fe-t"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
            />
          </Field>
        </div>
      </Panel>
      <Panel
        title="Pauschalen"
        description="Netto in Euro, zuzüglich 19 % USt."
        actions={
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setFlat([...flat, { description: "", amount: "" }])}
          >
            <Plus /> Position
          </Button>
        }
      >
        <ul className="space-y-3">
          {flat.map((x, i) => (
            <li
              key={i}
              className="grid gap-2 sm:grid-cols-[1fr_9rem_auto] sm:items-end"
            >
              <Field label="Leistung" htmlFor={`ff-d-${i}`}>
                <Input
                  id={`ff-d-${i}`}
                  value={x.description}
                  onChange={(e) =>
                    setFlat(
                      flat.map((y, j) =>
                        j === i ? { ...y, description: e.target.value } : y,
                      ),
                    )
                  }
                />
              </Field>
              <Field label="Netto €" htmlFor={`ff-a-${i}`}>
                <Input
                  id={`ff-a-${i}`}
                  inputMode="decimal"
                  placeholder="0,00"
                  value={x.amount}
                  onChange={(e) =>
                    setFlat(
                      flat.map((y, j) =>
                        j === i ? { ...y, amount: e.target.value } : y,
                      ),
                    )
                  }
                />
              </Field>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label={`Position ${i + 1} entfernen`}
                onClick={() => setFlat(flat.filter((_, j) => j !== i))}
              >
                <Trash2 />
              </Button>
            </li>
          ))}
        </ul>
      </Panel>
      <div className="mt-6 flex justify-end">
        <SubmitButton pending={create.isPending} disabled={!client}>
          Rechnung stellen
        </SubmitButton>
      </div>
    </form>
  );
}
