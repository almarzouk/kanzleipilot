"use client";

import { ListTodo, Plus } from "lucide-react";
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
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { PRIORITY, TASK_STATUS } from "@/lib/labels";
import { useList, useStaffOptions } from "@/lib/queries";
import { useCan, useSession } from "@/lib/session";

type Row = S<"ListTasksRow">;

function NewTask() {
  const me = useSession();
  const staff = useStaffOptions();
  const [v, setV] = useState<S<"TaskInput">>({
    title: "",
    description: "",
    audience: "internal",
    priority: "normal",
    client_id: "",
    assignee_id: me.user.id,
    due_on: "",
  });
  const create = useAction(
    () =>
      api("/tasks", {
        method: "POST",
        body: {
          ...v,
          client_id: v.client_id || undefined,
          assignee_id:
            v.audience === "client" ? undefined : v.assignee_id || undefined,
          due_on: v.due_on || undefined,
        },
      }),
    { success: "Aufgabe angelegt.", invalidate: [["tasks"]] },
  );
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Aufgabe
        </Button>
      }
      title="Aufgabe anlegen"
      submitLabel="Anlegen"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={
        v.title.trim().length < 3 || (v.audience === "client" && !v.client_id)
      }
      wide
    >
      <Field label="Titel" htmlFor="tk-t" required>
        <Input
          id="tk-t"
          value={v.title}
          onChange={(e) => setV({ ...v, title: e.target.value })}
        />
      </Field>
      <Field label="Beschreibung" htmlFor="tk-d">
        <Textarea
          id="tk-d"
          rows={3}
          value={v.description}
          onChange={(e) => setV({ ...v, description: e.target.value })}
        />
      </Field>
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="Für" htmlFor="tk-a">
          <select
            id="tk-a"
            className={selectClass}
            value={v.audience}
            onChange={(e) =>
              setV({ ...v, audience: e.target.value as "internal" | "client" })
            }
          >
            <option value="internal">Kanzlei (intern)</option>
            <option value="client">Mandant (im Portal sichtbar)</option>
          </select>
        </Field>
        <Field
          label="Mandant"
          htmlFor="tk-c"
          required={v.audience === "client"}
        >
          <ClientSelect
            id="tk-c"
            allowAll={v.audience === "internal"}
            value={v.client_id ?? ""}
            onChange={(c) => setV({ ...v, client_id: c })}
          />
        </Field>
        {v.audience === "internal" && (
          <Field label="Zuständig" htmlFor="tk-u">
            <select
              id="tk-u"
              className={selectClass}
              value={v.assignee_id ?? ""}
              onChange={(e) => setV({ ...v, assignee_id: e.target.value })}
            >
              <option value="">–</option>
              {(staff.data ?? []).map((s) => (
                <option key={s.value} value={s.value}>
                  {s.label}
                </option>
              ))}
            </select>
          </Field>
        )}
        <Field label="Priorität" htmlFor="tk-p">
          <select
            id="tk-p"
            className={selectClass}
            value={v.priority}
            onChange={(e) =>
              setV({ ...v, priority: e.target.value as "normal" })
            }
          >
            {Object.entries(PRIORITY).map(([k, p]) => (
              <option key={k} value={k}>
                {p.label}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Fällig am" htmlFor="tk-due">
          <Input
            id="tk-due"
            type="date"
            value={v.due_on ?? ""}
            onChange={(e) => setV({ ...v, due_on: e.target.value })}
          />
        </Field>
      </div>
    </FormDialog>
  );
}

function Tasks() {
  const can = useCan();
  const me = useSession();
  const lp = useListParams({ status: "open" });
  const mine = lp.get("mine") === "1";
  const list = useList<Row>("tasks", "/tasks", {
    page: lp.page,
    per_page: 25,
    status: lp.get("status"),
    audience: lp.get("audience"),
    client_id: lp.get("client_id"),
    assignee_id: mine ? me.user.id : undefined,
  });
  const update = useAction(
    (x: { r: Row; status: string }) =>
      api(`/tasks/${x.r.id}`, {
        method: "PUT",
        body: {
          title: x.r.title,
          description: x.r.description,
          priority: x.r.priority,
          status: x.status,
          assignee_id: x.r.assignee_id ?? undefined,
          due_on: x.r.due_on?.slice(0, 10),
        },
      }),
    {
      success: "Aufgabe aktualisiert.",
      invalidate: [["tasks"], ["dashboard"]],
    },
  );
  if (!can("tasks.manage")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Aufgaben"
        description="Interne Aufgaben und Aufgaben, die Mandanten im Portal sehen."
        actions={<NewTask />}
      />
      <Toolbar>
        <FilterSelect
          label="Status"
          emptyLabel="Alle Status"
          value={lp.get("status")}
          onChange={(v) => lp.set({ status: v })}
          options={Object.entries(TASK_STATUS).map(([value, s]) => ({
            value,
            label: s.label,
          }))}
        />
        <FilterSelect
          label="Für"
          emptyLabel="Kanzlei und Mandant"
          value={lp.get("audience")}
          onChange={(v) => lp.set({ audience: v })}
          options={[
            { value: "internal", label: "Nur intern" },
            { value: "client", label: "Nur Mandant" },
          ]}
        />
        <FilterSelect
          label="Zuständig"
          emptyLabel="Alle"
          value={lp.get("mine")}
          onChange={(v) => lp.set({ mine: v })}
          options={[{ value: "1", label: "Nur meine" }]}
        />
        <div className="sm:w-64">
          <ClientSelect
            allowAll
            value={lp.get("client_id")}
            onChange={(v) => lp.set({ client_id: v })}
          />
        </div>
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={ListTodo} title="Keine Aufgaben" />}
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="Aufgaben"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              columns={[
                {
                  key: "t",
                  header: "Aufgabe",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.title}</span>
                      <span className="line-clamp-1 text-xs text-muted-foreground">
                        {[r.client_name, r.description]
                          .filter(Boolean)
                          .join(" · ")}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "aud",
                  header: "Für",
                  cell: (r) =>
                    r.audience === "client" ? (
                      <ToneBadge tone="promo">Mandant</ToneBadge>
                    ) : (
                      <ToneBadge tone="neutral">Intern</ToneBadge>
                    ),
                },
                {
                  key: "who",
                  header: "Zuständig",
                  hideOnMobile: true,
                  cell: (r) => r.assignee_name || "–",
                },
                {
                  key: "pr",
                  header: "Priorität",
                  cell: (r) => (
                    <StatusBadge map={PRIORITY} value={r.priority} />
                  ),
                },
                {
                  key: "due",
                  header: "Fällig",
                  cell: (r) => fmtDate(r.due_on),
                },
                {
                  key: "s",
                  header: "Status",
                  cell: (r) => (
                    <select
                      aria-label={`Status ${r.title}`}
                      className={selectClass + " h-8 w-36"}
                      value={r.status}
                      onChange={(e) =>
                        update.mutate({ r, status: e.target.value })
                      }
                    >
                      {Object.entries(TASK_STATUS).map(([k, s]) => (
                        <option key={k} value={k}>
                          {s.label}
                        </option>
                      ))}
                    </select>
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
      <Tasks />
    </Suspense>
  );
}
