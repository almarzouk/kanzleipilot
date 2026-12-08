"use client";

import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Download, XCircle } from "lucide-react";
import Link from "next/link";
import { use } from "react";
import { ActionDialog, useAction } from "@/components/app/form";
import {
  KeyValues,
  Money,
  PageHeader,
  Panel,
  StatusBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { api, fileUrl, type S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { FEE_STATUS } from "@/lib/labels";

const qty = (milli: number, unit: string) =>
  `${(milli / 1000).toLocaleString("de-DE", { maximumFractionDigits: 2 })} ${unit}`;

export default function FeeDetail({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const q = useQuery({
    queryKey: ["fees", "one", id],
    queryFn: () => api<S<"FeeInvoiceDetail">>(`/fee-invoices/${id}`),
  });
  const paid = useAction(
    () => api(`/fee-invoices/${id}/paid`, { method: "POST" }),
    { success: "Als bezahlt markiert.", invalidate: [["fees"]] },
  );
  const cancel = useAction(
    () =>
      api<S<"FeeInvoiceDetail">>(`/fee-invoices/${id}/cancel`, {
        method: "POST",
      }),
    {
      success: "Rechnung storniert, Stornorechnung erstellt.",
      invalidate: [["fees"], ["time"]],
    },
  );
  return (
    <QueryView query={q}>
      {(d) => {
        const inv = d.invoice;
        return (
          <>
            <PageHeader
              title={`Rechnung ${inv.invoice_no}`}
              back={{ href: "/honorar", label: "Honorar" }}
              meta={
                <>
                  <StatusBadge map={FEE_STATUS} value={inv.status} />
                  <Link
                    className="text-sm text-primary hover:underline"
                    href={`/mandanten/${inv.client_id}`}
                  >
                    {inv.client_no} · {inv.client_name}
                  </Link>
                  {inv.cancels && (
                    <Link
                      className="text-sm text-primary hover:underline"
                      href={`/honorar/${inv.cancels}`}
                    >
                      storniert Ursprungsrechnung
                    </Link>
                  )}
                </>
              }
              actions={
                <>
                  <Button variant="outline" asChild>
                    <a href={fileUrl(`/fee-invoices/${id}/pdf`)}>
                      <Download /> PDF
                    </a>
                  </Button>
                  {inv.status === "issued" && !inv.cancels && (
                    <>
                      <ActionDialog
                        trigger={
                          <Button variant="ghost">
                            <XCircle /> Stornieren
                          </Button>
                        }
                        title="Rechnung stornieren?"
                        description="Es entsteht eine Stornorechnung mit negativen Beträgen. Die erfassten Zeiten werden wieder frei."
                        confirmLabel="Stornieren"
                        destructive
                        onConfirm={() => cancel.mutateAsync()}
                        pending={cancel.isPending}
                      />
                      <Button
                        onClick={() => paid.mutate()}
                        disabled={paid.isPending}
                      >
                        <CheckCircle2 /> Bezahlt
                      </Button>
                    </>
                  )}
                </>
              }
            />
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.6fr_1fr]">
              <Panel title="Positionen" bodyClassName="p-0">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <caption className="sr-only">Rechnungspositionen</caption>
                    <thead>
                      <tr className="border-b bg-muted/50 text-xs text-muted-foreground uppercase">
                        <th
                          scope="col"
                          className="px-5 py-2 text-left font-medium"
                        >
                          Pos.
                        </th>
                        <th
                          scope="col"
                          className="px-3 py-2 text-left font-medium"
                        >
                          Leistung
                        </th>
                        <th
                          scope="col"
                          className="px-3 py-2 text-right font-medium"
                        >
                          Menge
                        </th>
                        <th
                          scope="col"
                          className="px-5 py-2 text-right font-medium"
                        >
                          Netto
                        </th>
                      </tr>
                    </thead>
                    <tbody className="divide-y">
                      {(d.lines ?? []).map((l) => (
                        <tr key={l.id}>
                          <td className="px-5 py-2.5 tabular">{l.position}</td>
                          <td className="px-3 py-2.5">{l.description}</td>
                          <td className="px-3 py-2.5 text-right tabular">
                            {qty(l.quantity_milli, l.unit)}
                          </td>
                          <td className="px-5 py-2.5 text-right">
                            <Money cents={l.total_cents} />
                          </td>
                        </tr>
                      ))}
                    </tbody>
                    <tfoot className="border-t text-sm">
                      <tr>
                        <td
                          colSpan={3}
                          className="px-5 py-2 text-right text-muted-foreground"
                        >
                          Netto
                        </td>
                        <td className="px-5 py-2 text-right">
                          <Money cents={inv.net_cents} />
                        </td>
                      </tr>
                      <tr>
                        <td
                          colSpan={3}
                          className="px-5 py-2 text-right text-muted-foreground"
                        >
                          USt 19 %
                        </td>
                        <td className="px-5 py-2 text-right">
                          <Money cents={inv.vat_cents} />
                        </td>
                      </tr>
                      <tr>
                        <td
                          colSpan={3}
                          className="px-5 py-2 text-right font-medium"
                        >
                          Gesamt
                        </td>
                        <td className="px-5 py-2 text-right">
                          <Money cents={inv.gross_cents} strong />
                        </td>
                      </tr>
                    </tfoot>
                  </table>
                </div>
              </Panel>
              <Panel title="Angaben">
                <KeyValues
                  className="sm:grid-cols-1"
                  items={[
                    [
                      "Empfänger",
                      `${inv.client_name}, ${inv.street}, ${inv.zip} ${inv.city}`,
                    ],
                    ["Rechnungsdatum", fmtDate(inv.issued_on)],
                    ["Zahlbar bis", fmtDate(inv.due_on)],
                  ]}
                />
              </Panel>
            </div>
          </>
        );
      }}
    </QueryView>
  );
}
