"use client";

import { useQuery } from "@tanstack/react-query";
import { Download, Lock } from "lucide-react";
import Link from "next/link";
import { use } from "react";
import {
  KeyValues,
  Money,
  PageHeader,
  Panel,
  ToneBadge,
} from "@/components/app/page";
import { QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { api, fileUrl, type S } from "@/lib/api";
import { fmtDate, fmtDateTime, number } from "@/lib/format";

export default function ExportDetail({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const q = useQuery({
    queryKey: ["exports", "one", id],
    queryFn: () => api<S<"ExportDetail">>(`/exports/${id}`),
  });
  return (
    <QueryView query={q}>
      {(d) => {
        const e = d.export;
        return (
          <>
            <PageHeader
              title={`Export ${e.client_name}`}
              back={{ href: "/export", label: "DATEV-Export" }}
              meta={
                <>
                  <ToneBadge tone="primary">
                    <Lock className="size-3" aria-hidden /> Festgeschrieben
                  </ToneBadge>
                  {e.supersedes && (
                    <Link
                      href={`/export/${e.supersedes}`}
                      className="text-sm text-primary hover:underline"
                    >
                      ersetzt früheren Export
                    </Link>
                  )}
                </>
              }
              actions={
                <Button asChild>
                  <a href={fileUrl(`/exports/${id}/download`)}>
                    <Download /> CSV herunterladen
                  </a>
                </Button>
              }
            />
            <Panel title="Angaben" className="mb-6">
              <KeyValues
                items={[
                  ["Mandant", `${e.client_no} · ${e.client_name}`],
                  [
                    "Zeitraum",
                    `${fmtDate(e.period_from)} – ${fmtDate(e.period_to)}`,
                  ],
                  ["Buchungen", number(e.entry_count)],
                  ["Summe", <Money key="s" cents={e.total_cents} />],
                  [
                    "Erstellt",
                    `${e.created_by_name} · ${fmtDateTime(e.created_at)}`,
                  ],
                  [
                    "SHA-256",
                    <code key="h" className="text-xs break-all">
                      {e.sha256}
                    </code>,
                  ],
                ]}
              />
            </Panel>
            <Panel
              title="Inhalt (DATEV-Buchungsstapel)"
              description="Zeilen genau wie in der Datei, Kodierung Windows-1252."
              bodyClassName="p-0"
            >
              <pre className="max-h-[60vh] overflow-auto p-4 text-xs leading-relaxed scrollbar-thin">
                {(d.lines ?? []).map((l) => (
                  <span key={l.line_no} className="block">
                    <span className="mr-3 inline-block w-8 text-right text-muted-foreground select-none">
                      {l.line_no}
                    </span>
                    {l.csv_line}
                  </span>
                ))}
              </pre>
            </Panel>
          </>
        );
      }}
    </QueryView>
  );
}
