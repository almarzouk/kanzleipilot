"use client";

import { Download, FileWarning } from "lucide-react";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { API_BASE, fileUrl } from "@/lib/api";
import { LoadingState } from "@/components/app/states";

/** Lädt die Datei als Blob und zeigt sie im eigenen Ursprung an (PDF, Bild, XML). */
export function DocumentPreview({
  path,
  mime,
  title,
}: {
  path: string;
  mime: string;
  title: string;
}) {
  const [url, setUrl] = useState<string | null>(null);
  const [text, setText] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let revoked = "";
    const ctrl = new AbortController();
    fetch(API_BASE + path, { credentials: "same-origin", signal: ctrl.signal })
      .then(async (r) => {
        if (!r.ok) throw new Error(String(r.status));
        if (mime.includes("xml")) setText(await r.text());
        else {
          revoked = URL.createObjectURL(
            new Blob([await r.arrayBuffer()], { type: mime }),
          );
          setUrl(revoked);
        }
      })
      .catch((e) => {
        if ((e as Error).name !== "AbortError") setFailed(true);
      });
    return () => {
      ctrl.abort();
      if (revoked) URL.revokeObjectURL(revoked);
    };
  }, [path, mime]);

  const download = (
    <Button variant="outline" size="sm" asChild>
      <a href={fileUrl(path, { download: true })}>
        <Download /> Original herunterladen
      </a>
    </Button>
  );
  if (failed)
    return (
      <div className="flex flex-col items-center gap-3 rounded-2xl border bg-card p-10 text-center text-sm text-muted-foreground">
        <FileWarning className="size-6" aria-hidden /> Vorschau nicht verfügbar.{" "}
        {download}
      </div>
    );
  return (
    <div className="overflow-hidden rounded-2xl border bg-card shadow-[var(--shadow-card)]">
      <div className="flex items-center justify-between gap-2 border-b px-4 py-2">
        <span className="truncate text-sm font-medium">{title}</span>
        {download}
      </div>
      {text !== null ? (
        <pre className="max-h-[70vh] overflow-auto bg-muted/40 p-4 text-xs leading-relaxed whitespace-pre-wrap scrollbar-thin">
          {text}
        </pre>
      ) : !url ? (
        <LoadingState rows={6} className="p-4" />
      ) : mime === "application/pdf" ? (
        <iframe
          src={url}
          title={`Vorschau ${title}`}
          className="h-[70vh] w-full bg-muted"
        />
      ) : (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={url}
          alt={`Beleg ${title}`}
          className="max-h-[70vh] w-full object-contain bg-muted"
        />
      )}
    </div>
  );
}
