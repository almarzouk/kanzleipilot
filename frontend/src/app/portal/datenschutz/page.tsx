"use client";

import { Download, ShieldCheck, Trash2 } from "lucide-react";
import Link from "next/link";
import { ActionDialog, useAction } from "@/components/app/form";
import { PageHeader, Panel } from "@/components/app/page";
import { Button } from "@/components/ui/button";
import { api, fileUrl } from "@/lib/api";

export default function PortalPrivacy() {
  const req = useAction(
    (x: { kind: "export" | "erasure"; note: string }) =>
      api("/dsgvo-requests", { method: "POST", body: x }),
    {
      success:
        "Ihre Anfrage ist eingegangen. Wir melden uns innerhalb eines Monats.",
    },
  );
  return (
    <>
      <PageHeader
        title="Datenschutz"
        description="Ihre Rechte nach der DSGVO. Details in unserer Datenschutzerklärung."
      />
      <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-2">
        <Panel
          title="Meine Daten herunterladen"
          description="Sofortige Kopie Ihrer Stammdaten, Belegliste und Nachrichten als JSON-Datei (Art. 15 und 20 DSGVO)."
        >
          <Button asChild>
            <a href={fileUrl("/portal/my-data")}>
              <Download /> Datenkopie herunterladen
            </a>
          </Button>
        </Panel>
        <Panel
          title="Auskunft oder Löschung beantragen"
          description="Wir bearbeiten Anfragen innerhalb eines Monats. Belege und Buchungen müssen wir nach § 147 AO bis zu zehn Jahre aufbewahren."
        >
          <div className="flex flex-wrap gap-2">
            <ActionDialog
              trigger={
                <Button variant="outline">
                  <ShieldCheck /> Vollständige Auskunft
                </Button>
              }
              title="Auskunft beantragen (Art. 15 DSGVO)"
              confirmLabel="Beantragen"
              reason={{ label: "Anmerkung (optional)" }}
              onConfirm={(note) => req.mutateAsync({ kind: "export", note })}
              pending={req.isPending}
            />
            <ActionDialog
              trigger={
                <Button variant="outline">
                  <Trash2 /> Löschung beantragen
                </Button>
              }
              title="Löschung beantragen (Art. 17 DSGVO)"
              description="Ihre Kanzlei prüft, welche Daten wegen gesetzlicher Aufbewahrungsfristen erhalten bleiben müssen."
              confirmLabel="Beantragen"
              destructive
              reason={{ label: "Anmerkung (optional)" }}
              onConfirm={(note) => req.mutateAsync({ kind: "erasure", note })}
              pending={req.isPending}
            />
          </div>
          <Link
            href="/datenschutz"
            className="mt-4 inline-block text-sm text-primary hover:underline"
          >
            Datenschutzerklärung lesen
          </Link>
        </Panel>
      </div>
    </>
  );
}
