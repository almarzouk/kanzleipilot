"use client";

import { CalendarClock, Plus } from "lucide-react";
import Link from "next/link";
import { Suspense, useState } from "react";
import {
  DataTable,
  FilterSelect,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import {
  Field,
  FormDialog,
  selectClass,
  useAction,
} from "@/components/app/form";
import { ClientSelect, PagedFooter } from "@/components/app/kp";
import { PageHeader, StatusBadge, ToneBadge } from "@/components/app/page";
import { EmptyState, ForbiddenState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type S } from "@/lib/api";
import { addDaysIso, fmtDate } from "@/lib/format";
import { DEADLINE_STATUS } from "@/lib/labels";
import { useList, useStaffOptions } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Row = S<"ListDeadlinesRow">;

function daysLeft(iso: string) {
  const d = Math.round(
    (new Date(iso.slice(0, 10)).getTime() -
      new Date(new Date().toISOString().slice(0, 10)).getTime()) /
      86400_000,
  );
  return d;
}

function NewDeadline() {
  const [v, setV] = useState({
    client_id: "",
    title: "",
    period_label: "",
    due_on: addDaysIso(14),
  });
  const create = useAction(
    () => api("/deadlines", { method: "POST", body: v }),
    { success: "Frist angelegt.", invalidate: [["deadlines"]] },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Frist
        </Button>
      }
      title="Frist anlegen"
      description="Gesetzliche Fristen erzeugt KanzleiPilot aus den Fristvorlagen. Hier legen Sie zusätzliche an."
      submitLabel="Anlegen"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={!v.client_id || v.title.trim().length < 3}
    >
      <Field label="Mandant" htmlFor="dl-c" required>
        <ClientSelect
          id="dl-c"
          value={v.client_id}
          onChange={(c) => setV({ ...v, client_id: c })}
        />
      </Field>
      <Field label="Bezeichnung" htmlFor="dl-t" required>
        <Input
          id="dl-t"
          value={v.title}
          onChange={(e) => setV({ ...v, title: e.target.value })}
          placeholder="z. B. Lohnsteuer-Anmeldung"
        />
      </Field>
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="Zeitraum" htmlFor="dl-p">
          <Input
            id="dl-p"
            value={v.period_label}
            onChange={(e) => setV({ ...v, period_label: e.target.value })}
            placeholder="z. B. 11/2026"
          />
        </Field>
        <Field label="Fällig am" htmlFor="dl-d" required>
          <Input
            id="dl-d"
            type="date"
            value={v.due_on}
            onChange={(e) => setV({ ...v, due_on: e.target.value })}
          />
        </Field>
      </div>
    </FormDialog>
  );
}

function Deadlines() {
  const can = useCan();
  const lp = useListParams({ status: "open" });
  const staff = useStaffOptions(can("users.manage"));
  const list = useList<Row>("deadlines", "/deadlines", {
    page: lp.page,
    per_page: 25,
    status: lp.get("status"),
    client_id: lp.get("client_id"),
  });
  const update = useAction(
    (x: { r: Row; status: string; assignee_id?: string }) =>
      api(`/deadlines/${x.r.id}`, {
        method: "PUT",
        body: {
          status: x.status,
          due_on: x.r.due_on.slice(0, 10),
          assignee_id: x.assignee_id ?? x.r.assignee_id ?? undefined,
        },
      }),
    {
      success: "Frist aktualisiert.",
      invalidate: [["deadlines"], ["dashboard"]],
    },
  );
  if (!can("deadlines.manage")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Fristen"
        description="USt-Voranmeldungen, Lohnsteuer und Jahreserklärungen aller sichtbaren Mandanten."
        actions={<NewDeadline />}
      />
      <Toolbar>
        <FilterSelect
          label="Status"
          emptyLabel="Alle Status"
          value={lp.get("status")}
          onChange={(v) => lp.set({ status: v })}
          options={Object.entries(DEADLINE_STATUS).map(([value, s]) => ({
            value,
            label: s.label,
          }))}
        />
        <div className="sm:w-72">
          <ClientSelect
            allowAll
            value={lp.get("client_id")}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={CalendarClock} title="Keine Fristen" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="Fristen"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              columns={[
                {
                  key: "due",
                  header: "Fällig",
                  cell: (r) => {
                    const n = daysLeft(r.due_on);
                    return (
                      <span className="flex flex-col">
                        <span className="font-medium tabular">
                          {fmtDate(r.due_on)}
                        </span>
                        {r.status === "open" && (
                          <span
                            className={
                              n < 0
                                ? "text-xs text-destructive"
                                : n <= 7
                                  ? "text-xs text-warning"
                                  : "text-xs text-muted-foreground"
                            }
                          >
                            {n < 0
                              ? `${-n} Tage überfällig`
                              : n === 0
                                ? "heute"
                                : `in ${n} Tagen`}
                          </span>
                        )}
                      </span>
                    );
                  },
                },
                {
                  key: "t",
                  header: "Frist",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.title}</span>
                      <Link
                        href={`/mandanten/${r.client_id}`}
                        className="text-xs text-primary hover:underline"
                      >
                        {r.client_no} · {r.client_name}
                      </Link>
                    </span>
                  ),
                },
                {
                  key: "p",
                  header: "Zeitraum",
                  cell: (r) => r.period_label || "–",
                },
                {
                  key: "a",
                  header: "Zuständig",
                  hideOnMobile: true,
                  cell: (r) =>
                    can("users.manage") ? (
                      <select
                        aria-label={`Zuständig für ${r.title}`}
                        className={selectClass + " h-8 w-44"}
                        value={r.assignee_id ?? ""}
                        onChange={(e) =>
                          update.mutate({
                            r,
                            status: r.status,
                            assignee_id: e.target.value || undefined,
                          })
                        }
                      >
                        <option value="">–</option>
                        {(staff.data ?? []).map((s) => (
                          <option key={s.value} value={s.value}>
                            {s.label}
                          </option>
                        ))}
                      </select>
                    ) : (
                      r.assignee_name || "–"
                    ),
                },
                {
                  key: "s",
                  header: "Status",
                  cell: (r) =>
                    r.status === "open" ? (
                      <span className="flex items-center gap-2">
                        <StatusBadge map={DEADLINE_STATUS} value={r.status} />
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => update.mutate({ r, status: "done" })}
                        >
                          Erledigt
                        </Button>
                      </span>
                    ) : (
                      <span className="flex flex-col gap-1">
                        <StatusBadge map={DEADLINE_STATUS} value={r.status} />
                        {r.done_at && (
                          <ToneBadge tone="neutral">
                            {fmtDate(r.done_at)}
                          </ToneBadge>
                        )}
                      </span>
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
      <Deadlines />
    </Suspense>
  );
}
