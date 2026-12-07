"use client";

import { useQueryClient } from "@tanstack/react-query";
import { FileCode2, FileImage, FileText } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { DataTable } from "@/components/app/data-table";
import { toastError } from "@/components/app/form";
import { DropZone } from "@/components/app/kp";
import { Money, StatusBadge } from "@/components/app/page";
import { api, type S } from "@/lib/api";
import { fmtDate, fmtDateTime } from "@/lib/format";
import { DOC_STATUS, DOC_TYPE } from "@/lib/labels";

export type DocRow = S<"ListDocumentsRow">;

export function MimeIcon({ mime }: { mime: string }) {
  const Icon = mime.includes("xml")
    ? FileCode2
    : mime.startsWith("image/")
      ? FileImage
      : FileText;
  return <Icon className="size-4 shrink-0 text-muted-foreground" aria-hidden />;
}

export function DocumentsTable({
  rows,
  base = "/belege",
  showClient = true,
}: {
  rows: DocRow[];
  base?: string;
  showClient?: boolean;
}) {
  return (
    <DataTable<DocRow>
      caption="Belege"
      rows={rows}
      rowKey={(r) => r.id}
      href={(r) => `${base}/${r.id}`}
      columns={[
        {
          key: "title",
          header: "Beleg",
          primary: true,
          cell: (r) => (
            <span className="flex items-center gap-2">
              <MimeIcon mime={r.mime_type} />
              <span className="flex min-w-0 flex-col">
                <span className="truncate">{r.supplier || r.title}</span>
                <span className="truncate text-xs font-normal text-muted-foreground">
                  {DOC_TYPE[r.doc_type] ?? r.doc_type}
                </span>
              </span>
            </span>
          ),
        },
        ...(showClient
          ? [
              {
                key: "client",
                header: "Mandant",
                cell: (r: DocRow) => r.client_name,
                hideOnMobile: true,
              },
            ]
          : []),
        {
          key: "date",
          header: "Belegdatum",
          cell: (r) => (r.invoice_date ? fmtDate(r.invoice_date) : "–"),
        },
        {
          key: "gross",
          header: "Betrag",
          align: "right",
          cell: (r) =>
            r.gross_cents ? <Money cents={Number(r.gross_cents)} /> : "–",
        },
        {
          key: "created",
          header: "Eingang",
          cell: (r) => fmtDateTime(r.created_at),
          hideOnMobile: true,
        },
        {
          key: "status",
          header: "Status",
          cell: (r) => <StatusBadge map={DOC_STATUS} value={r.status} />,
        },
      ]}
    />
  );
}

/** Upload mit Fortschrittsanzeige; Kanzlei wählt den Mandanten, im Portal kommt er aus der Anmeldung. */
export function UploadBox({
  clientId,
  requestItemId,
  portal,
  onDone,
}: {
  clientId?: string;
  requestItemId?: string;
  portal?: boolean;
  onDone?: (docs: S<"Document">[]) => void;
}) {
  const qc = useQueryClient();
  const [busy, setBusy] = useState(false);
  async function upload(files: File[]) {
    if (!files.length) return;
    if (!portal && !clientId) {
      toast.info("Bitte zuerst einen Mandanten wählen.");
      return;
    }
    if (files.length > 10) {
      toast.error("Höchstens 10 Dateien pro Upload.");
      return;
    }
    const form = new FormData();
    for (const f of files) form.append("files", f);
    if (clientId && !portal) form.append("client_id", clientId);
    if (requestItemId) form.append("request_item_id", requestItemId);
    form.append("channel", portal ? "portal" : "office");
    setBusy(true);
    try {
      const docs = await api<S<"Document">[]>("/documents", {
        method: "POST",
        form,
      });
      toast.success(
        `${docs.length} Beleg${docs.length === 1 ? "" : "e"} hochgeladen. Die Erkennung läuft im Hintergrund.`,
      );
      await qc.invalidateQueries({ queryKey: ["documents"] });
      await qc.invalidateQueries({ queryKey: ["portal"] });
      onDone?.(docs);
    } catch (e) {
      toastError(e);
    } finally {
      setBusy(false);
    }
  }
  return <DropZone onFiles={upload} disabled={busy} camera={portal} />;
}
