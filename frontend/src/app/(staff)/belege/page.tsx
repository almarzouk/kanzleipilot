"use client";

import { useQuery } from "@tanstack/react-query";
import { Inbox, Upload } from "lucide-react";
import { Suspense, useState } from "react";
import {
  FilterSelect,
  SearchBox,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { Field } from "@/components/app/form";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader } from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { UrlTabs } from "@/components/app/url-tabs";
import {
  DocumentsTable,
  UploadBox,
  type DocRow,
} from "@/components/documents/documents";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { api } from "@/lib/api";
import { DOC_STATUS, DOC_TYPE } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan } from "@/lib/session";

const TABS = ["", "needs_review", "processing", "booked", "exported", "failed"];

function UploadDialog() {
  const [client, setClient] = useState("");
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button>
          <Upload /> Belege hochladen
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>Belege für einen Mandanten hochladen</DialogTitle>
          <DialogDescription>
            Die Belege durchlaufen dieselbe Erkennung wie Uploads aus dem
            Portal.
          </DialogDescription>
        </DialogHeader>
        <Field label="Mandant" htmlFor="up-client" required>
          <ClientSelect id="up-client" value={client} onChange={setClient} />
        </Field>
        <UploadBox clientId={client} onDone={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}

function Documents() {
  const lp = useListParams();
  const can = useCan();
  const status = lp.get("status");
  const q = {
    page: lp.page,
    per_page: 25,
    status,
    q: lp.get("q"),
    client_id: lp.get("client_id"),
    doc_type: lp.get("doc_type"),
  };
  const list = useList<DocRow>("documents", "/documents", q);
  const counts = useQuery({
    queryKey: ["documents", "counts", lp.get("client_id")],
    queryFn: () =>
      api<Record<string, number>>("/documents/status-counts", {
        query: { client_id: lp.get("client_id") },
      }),
  });
  const c = counts.data ?? {};
  const all = Object.values(c).reduce((a, b) => a + b, 0);
  return (
    <>
      <PageHeader
        title="Belege"
        description="Alle Belege aus Portal, Kamera, E-Rechnung und Kanzlei-Upload."
        actions={can("documents.upload") && <UploadDialog />}
      />
      <UrlTabs
        param="status"
        current={status}
        tabs={TABS.map((t) => ({
          value: t,
          label: t ? DOC_STATUS[t]!.label : "Alle",
          count: t ? (c[t] ?? 0) : all,
        }))}
      />
      <Toolbar>
        <SearchBox
          value={lp.get("q")}
          onChange={(v) => lp.set({ q: v })}
          placeholder="Lieferant, Titel, Rechnungsnr. …"
        />
        <div className="sm:w-72">
          <ClientSelect
            allowAll
            value={lp.get("client_id")}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
        <FilterSelect
          label="Belegart"
          value={lp.get("doc_type")}
          onChange={(v) => lp.set({ doc_type: v })}
          options={Object.entries(DOC_TYPE).map(([value, label]) => ({
            value,
            label,
          }))}
        />
      </Toolbar>
      <QueryView
        query={list}
        empty={
          <EmptyState
            icon={Inbox}
            title="Keine Belege"
            hint="Für diese Auswahl liegen keine Belege vor."
          />
        }
      >
        {(p) => (
          <>
            <DocumentsTable rows={p.items ?? []} />
            <PagedFooter
              data={p}
              page={lp.page}
              onPage={(n) => lp.set({ page: n }, false)}
            />
          </>
        )}
      </QueryView>
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <Documents />
    </Suspense>
  );
}
