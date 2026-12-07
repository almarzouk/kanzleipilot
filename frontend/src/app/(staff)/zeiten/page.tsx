"use client";

import { Clock, Plus, Trash2 } from "lucide-react";
import { Suspense, useState } from "react";
import {
  DataTable,
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { Field, FormDialog, useAction } from "@/components/app/form";
import { ClientSelect, PagedFooter, minutesLabel } from "@/components/app/kp";
import { PageHeader, ToneBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import { fmtDate, todayIso } from "@/lib/format";
import { useList } from "@/lib/queries";
import { useCan, useSession } from "@/lib/session";

type Row = S<"ListTimeEntriesRow">;

function NewEntry() {
  const [v, setV] = useState({
    client_id: "",
    work_date: todayIso(),
    hours: "0:30",
    activity: "",
    billable: true,
  });
  const minutes = (() => {
    const [h, m] = v.hours.split(":").map((x) => Number(x));
    return (h || 0) * 60 + (m || 0);
  })();
  const create = useAction(
    () =>
      api("/time-entries", {
        method: "POST",
        body: {
          client_id: v.client_id,
          work_date: v.work_date,
          minutes,
          activity: v.activity,
          billable: v.billable,
        },
      }),
    {
      success: "Zeit erfasst.",
      invalidate: [["time"]],
    },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Zeit erfassen
        </Button>
      }
      title="Zeit erfassen"
      submitLabel="Speichern"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={!v.client_id || minutes < 1 || v.activity.trim().length < 3}
    >
      <Field label="Mandant" htmlFor="te-c" required>
        <ClientSelect
          id="te-c"
          value={v.client_id}
          onChange={(c) => setV({ ...v, client_id: c })}
        />
      </Field>
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="Datum" htmlFor="te-d" required>
          <Input
            id="te-d"
            type="date"
            value={v.work_date}
            onChange={(e) => setV({ ...v, work_date: e.target.value })}
          />
        </Field>
        <Field label="Dauer (h:mm)" htmlFor="te-h" required>
          <Input
            id="te-h"
            value={v.hours}
            pattern="[0-9]{1,2}:[0-5][0-9]"
            onChange={(e) => setV({ ...v, hours: e.target.value })}
          />
        </Field>
      </div>
      <Field label="Tätigkeit" htmlFor="te-a" required>
        <Input
          id="te-a"
          value={v.activity}
          onChange={(e) => setV({ ...v, activity: e.target.value })}
          placeholder="z. B. Belegprüfung November"
        />
      </Field>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          className="size-4 accent-[var(--primary)]"
          checked={v.billable}
          onChange={(e) => setV({ ...v, billable: e.target.checked })}
        />
        Abrechenbar
      </label>
    </FormDialog>
  );
}

function Times() {
  const can = useCan();
  const me = useSession();
  const lp = useListParams();
  const all = lp.get("all") === "1" && can("fees.manage");
  const list = useList<Row>("time", "/time-entries", {
    page: lp.page,
    per_page: 25,
    client_id: lp.get("client_id"),
    unbilled: lp.get("unbilled") || undefined,
    user_id: all ? undefined : me.user.id,
  });
  const del = useAction(
    (id: string) => api(`/time-entries/${id}`, { method: "DELETE" }),
    { success: "Eintrag gelöscht.", invalidate: [["time"]] },
  );
  if (!can("time.track")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Zeiterfassung"
        description="Abrechenbare Zeiten fließen in die Honorarrechnung nach StBVV."
        actions={<NewEntry />}
      />
      <Toolbar>
        <div className="sm:w-72">
          <ClientSelect
            allowAll
            value={lp.get("client_id")}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
        <FilterSelect
          label="Abrechnung"
          emptyLabel="Alle Einträge"
          value={lp.get("unbilled")}
          onChange={(v) => lp.set({ unbilled: v })}
          options={[{ value: "true", label: "Nicht abgerechnet" }]}
        />
        {can("fees.manage") && (
          <FilterSelect
            label="Mitarbeiter"
            emptyLabel="Nur meine"
            value={lp.get("all")}
            onChange={(v) => lp.set({ all: v })}
            options={[{ value: "1", label: "Alle Mitarbeiter" }]}
          />
        )}
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={Clock} title="Keine Zeiten" />}
      >
        {(p) => (
          <>
            <p className="mb-3 text-sm text-muted-foreground">
              Summe der Auswahl:{" "}
              <b className="text-foreground tabular">
                {minutesLabel((p as S<"TimePage">).total_minutes)}
              </b>
            </p>
            <DataTable<Row>
              caption="Zeiteinträge"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              columns={[
                {
                  key: "d",
                  header: "Datum",
                  cell: (r) => fmtDate(r.work_date),
                },
                {
                  key: "a",
                  header: "Tätigkeit",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.activity}</span>
                      <span className="text-xs text-muted-foreground">
                        {r.client_name}
                        {all ? ` · ${r.user_name}` : ""}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "m",
                  header: "Dauer",
                  align: "right",
                  cell: (r) => (
                    <span className="tabular">{minutesLabel(r.minutes)}</span>
                  ),
                },
                {
                  key: "b",
                  header: "Status",
                  cell: (r) =>
                    r.invoice_id ? (
                      <ToneBadge tone="success">Abgerechnet</ToneBadge>
                    ) : r.billable ? (
                      <ToneBadge tone="warning">Offen</ToneBadge>
                    ) : (
                      <ToneBadge tone="neutral">Nicht abrechenbar</ToneBadge>
                    ),
                },
                {
                  key: "x",
                  header: <span className="sr-only">Aktion</span>,
                  cell: (r) =>
                    !r.invoice_id &&
                    r.user_id === me.user.id && (
                      <Button
                        variant="ghost"
                        size="sm"
                        aria-label="Eintrag löschen"
                        onClick={() => del.mutate(r.id)}
                      >
                        <Trash2 />
                      </Button>
                    ),
                },
              ]}
            />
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
      <Times />
    </Suspense>
  );
}
