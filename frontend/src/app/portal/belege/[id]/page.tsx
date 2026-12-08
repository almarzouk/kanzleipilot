"use client";

import { useQuery } from "@tanstack/react-query";
import { use } from "react";
import {
  KeyValues,
  PageHeader,
  Panel,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { DocumentPreview } from "@/components/documents/preview";
import { api, type S } from "@/lib/api";
import { fmtDateTime } from "@/lib/format";
import { DOC_STATUS, DOC_TYPE } from "@/lib/labels";

const STEP: Record<string, string> = {
  uploaded: "Wir haben Ihren Beleg erhalten.",
  processing: "Der Beleg wird gerade gelesen.",
  needs_review: "Ihre Kanzlei prüft den Beleg.",
  filed: "Abgelegt, keine Buchung nötig.",
  booked: "Geprüft und gebucht.",
  exported: "Gebucht und an DATEV übergeben.",
  rejected: "Abgelehnt. Bitte beachten Sie die Nachricht Ihrer Kanzlei.",
  failed:
    "Der Beleg konnte nicht gelesen werden. Ihre Kanzlei kümmert sich darum.",
  duplicate: "Dieser Beleg liegt uns bereits vor.",
};

export default function PortalDocument({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const q = useQuery({
    queryKey: ["documents", "one", id],
    queryFn: () => api<S<"DocumentDetail">>(`/documents/${id}`),
  });
  return (
    <QueryView query={q}>
      {(d) => {
        const doc = d.document;
        return (
          <>
            <PageHeader
              title={doc.title}
              back={{ href: "/portal/belege", label: "Meine Belege" }}
              meta={
                <>
                  <StatusBadge map={DOC_STATUS} value={doc.status} />
                  <ToneBadge tone="neutral">
                    {DOC_TYPE[doc.doc_type] ?? doc.doc_type}
                  </ToneBadge>
                </>
              }
            />
            <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.4fr_1fr]">
              <DocumentPreview
                path={`/documents/${id}/file`}
                mime={doc.mime_type}
                title={doc.title}
              />
              <Panel title="Stand">
                <p className="mb-4 text-sm">{STEP[doc.status] ?? ""}</p>
                <KeyValues
                  className="sm:grid-cols-1"
                  items={[
                    ["Hochgeladen", fmtDateTime(doc.created_at)],
                    ["Steuerjahr", doc.tax_year ?? "–"],
                    [
                      "Größe",
                      `${Math.max(1, Math.round(doc.size_bytes / 1024))} KB`,
                    ],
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
