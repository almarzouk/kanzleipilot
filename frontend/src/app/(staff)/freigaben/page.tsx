"use client";

import { useQuery } from "@tanstack/react-query";
import { CheckCheck, Plus } from "lucide-react";
import { Suspense, useState } from "react";
import { DataTable, useListParams } from "@/components/app/data-table";
import { Field, FormDialog, useAction } from "@/components/app/form";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader, StatusBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { UrlTabs, useTab } from "@/components/app/url-tabs";
import { LettersTable, type LetterRow } from "@/components/messages/letters";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { fmtDateTime } from "@/lib/format";
import { APPROVAL_STATUS } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan, useSession } from "@/lib/session";

function RequestApproval({ client }: { client: string }) {
  const [v, setV] = useState({ client_id: client, title: "", description: "" });
  const create = useAction(
    () => api("/approvals", { method: "POST", body: v }),
    {
      success: "Freigabe beim Mandanten angefragt.",
      invalidate: [["approvals"]],
    },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Freigabe anfragen
        </Button>
      }
      title="Freigabe beim Mandanten anfragen"
      description="Zum Beispiel für eine Steuererklärung vor der Übermittlung. Der Mandant bestätigt oder lehnt im Portal ab."
      submitLabel="Anfragen"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={!v.client_id || v.title.trim().length < 3}
    >
      <Field label="Mandant" htmlFor="ap-c" required>
        <ClientSelect
          id="ap-c"
          value={v.client_id}
          onChange={(c) => setV({ ...v, client_id: c })}
        />
      </Field>
      <Field label="Titel" htmlFor="ap-t" required>
        <Input
          id="ap-t"
          value={v.title}
          onChange={(e) => setV({ ...v, title: e.target.value })}
          placeholder="z. B. Freigabe Umsatzsteuererklärung 2025"
        />
      </Field>
      <Field label="Beschreibung" htmlFor="ap-d">
        <Textarea
          id="ap-d"
          rows={4}
          value={v.description}
          onChange={(e) => setV({ ...v, description: e.target.value })}
        />
      </Field>
    </FormDialog>
  );
}

function ClientApprovals() {
  const lp = useListParams();
  const client = lp.get("client_id");
  const me = useSession();
  const needsClient = me.user.role === "sachbearbeiter" && !client;
  const q = useQuery({
    queryKey: ["approvals", client],
    queryFn: () =>
      api<S<"ListApprovalsRow">[] | null>("/approvals", {
        query: { client_id: client || undefined },
      }),
    enabled: !needsClient,
  });
  return (
    <>
      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="sm:w-72">
          <ClientSelect
            allowAll
            value={client}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
        <RequestApproval client={client} />
      </div>
      {needsClient ? (
        <EmptyState
          icon={CheckCheck}
          title="Mandant wählen"
          hint="Freigaben werden je Mandant angezeigt."
        />
      ) : (
        <QueryView
          query={q}
          empty={
            <EmptyState
              icon={CheckCheck}
              title="Keine Freigaben"
              hint="Wählen Sie einen Mandanten oder fragen Sie eine Freigabe an."
            />
          }
        >
          {(rows) => (
            <DataTable<S<"ListApprovalsRow">>
              caption="Mandanten-Freigaben"
              rows={rows ?? []}
              rowKey={(r) => r.id}
              columns={[
                {
                  key: "t",
                  header: "Freigabe",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.title}</span>
                      <span className="text-xs text-muted-foreground">
                        {r.client_name}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "c",
                  header: "Angefragt",
                  cell: (r) => fmtDateTime(r.created_at),
                },
                {
                  key: "d",
                  header: "Entschieden",
                  cell: (r) => (r.decided_at ? fmtDateTime(r.decided_at) : "–"),
                },
                {
                  key: "k",
                  header: "Kommentar",
                  hideOnMobile: true,
                  cell: (r) => r.comment || "–",
                },
                {
                  key: "s",
                  header: "Status",
                  cell: (r) => (
                    <StatusBadge map={APPROVAL_STATUS} value={r.status} />
                  ),
                },
              ]}
            />
          )}
        </QueryView>
      )}
    </>
  );
}

function LetterApprovals() {
  const lp = useListParams();
  const list = useList<LetterRow>("letters", "/letters", {
    page: lp.page,
    per_page: 25,
    status: "draft",
  });
  return (
    <QueryView
      query={list}
      empty={
        <EmptyState
          icon={CheckCheck}
          title="Nichts freizugeben"
          hint="Alle Entwürfe sind erledigt."
        />
      }
    >
      {(p) => (
        <>
          <LettersTable rows={p.items ?? []} />
          <PagedFooter
            data={p}
            page={lp.page}
            onPage={(n) => lp.set({ page: n }, false)}
          />
        </>
      )}
    </QueryView>
  );
}

function Approvals() {
  const can = useCan();
  const tabs = [
    ...(can("letters.approve") ? ["schreiben"] : []),
    ...(can("approvals.request") ? ["mandanten"] : []),
  ];
  const tab = useTab(tabs.length ? tabs : ["schreiben"]);
  if (!tabs.length) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Freigaben"
        description="Kein Text verlässt die Kanzlei ohne menschliche Freigabe. Mandanten bestätigen Erklärungen im Portal."
      />
      <UrlTabs
        current={tab}
        tabs={tabs.map((t) => ({
          value: t,
          label:
            t === "schreiben"
              ? "Schreiben zur Freigabe"
              : "Freigaben durch Mandanten",
        }))}
      />
      {tab === "schreiben" ? <LetterApprovals /> : <ClientApprovals />}
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <Approvals />
    </Suspense>
  );
}
