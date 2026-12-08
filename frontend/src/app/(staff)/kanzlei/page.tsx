"use client";

import { useQuery } from "@tanstack/react-query";
import {
  CheckCircle2,
  Plus,
  Save,
  ScrollText,
  ShieldCheck,
  Users,
} from "lucide-react";
import { Suspense, useEffect, useState } from "react";
import {
  DataTable,
  SearchBox,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import {
  ActionDialog,
  Field,
  FormDialog,
  SubmitButton,
  selectClass,
  useAction,
} from "@/components/app/form";
import { PagedFooter } from "@/components/app/kp";
import {
  PageHeader,
  Panel,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import {
  EmptyState,
  ForbiddenState,
  LoadingState,
  QueryView,
} from "@/components/app/states";
import { UrlTabs, useTab } from "@/components/app/url-tabs";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api, type S } from "@/lib/api";
import { centsToInput, fmtDateTime, number, parseEuro } from "@/lib/format";
import { DSGVO_KIND, DSGVO_STATUS, ROLE_LABEL } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan, useSession } from "@/lib/session";

const ALL_TABS = [
  "stammdaten",
  "einstellungen",
  "team",
  "vorlagen",
  "fristvorlagen",
  "datenschutz",
  "protokoll",
] as const;
type Tab = (typeof ALL_TABS)[number];
const LABEL: Record<Tab, string> = {
  stammdaten: "Stammdaten",
  einstellungen: "Einstellungen",
  team: "Team",
  vorlagen: "Briefvorlagen",
  fristvorlagen: "Fristvorlagen",
  datenschutz: "Datenschutz-Anfragen",
  protokoll: "Protokoll",
};

function FirmData() {
  const q = useQuery({
    queryKey: ["firm"],
    queryFn: () => api<S<"Firm">>("/firm"),
  });
  const [v, setV] = useState<S<"FirmInput"> | null>(null);
  useEffect(() => {
    if (q.data)
      setV({
        name: q.data.name,
        street: q.data.street,
        zip: q.data.zip,
        city: q.data.city,
        email: q.data.email,
        phone: q.data.phone,
        vat_id: q.data.vat_id,
        chamber: q.data.chamber,
        datev_consultant_no: q.data.datev_consultant_no,
        default_chart: q.data.default_chart as "SKR03",
      });
  }, [q.data]);
  const save = useAction(() => api("/firm", { method: "PUT", body: v }), {
    success: "Stammdaten gespeichert.",
    invalidate: [["firm"]],
  });
  if (!v) return <LoadingState />;
  const text = (k: keyof S<"FirmInput">, label: string, cls = "") => (
    <Field label={label} htmlFor={`f-${k}`} className={cls}>
      <Input
        id={`f-${k}`}
        value={String(v[k] ?? "")}
        onChange={(e) =>
          setV({
            ...v,
            [k]:
              k === "datev_consultant_no"
                ? Number(e.target.value) || 0
                : e.target.value,
          })
        }
      />
    </Field>
  );
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Panel
        title="Kanzlei"
        description="Erscheint auf Honorarrechnungen, Schreiben und im Impressum."
      >
        <div className="grid gap-4 sm:grid-cols-2">
          {text("name", "Name", "sm:col-span-2")}
          {text("street", "Straße")}
          <div className="grid grid-cols-[7rem_1fr] gap-3">
            {text("zip", "PLZ")}
            {text("city", "Ort")}
          </div>
          {text("email", "E-Mail")}
          {text("phone", "Telefon")}
          {text("vat_id", "USt-IdNr.")}
          {text("chamber", "Steuerberaterkammer")}
          {text("datev_consultant_no", "DATEV-Beraternummer")}
          <Field label="Standard-Kontenrahmen" htmlFor="f-chart">
            <select
              id="f-chart"
              className={selectClass}
              value={v.default_chart}
              onChange={(e) =>
                setV({ ...v, default_chart: e.target.value as "SKR03" })
              }
            >
              <option value="SKR03">SKR03</option>
              <option value="SKR04">SKR04</option>
            </select>
          </Field>
        </div>
        <div className="mt-5 flex justify-end">
          <SubmitButton pending={save.isPending}>
            <Save /> Speichern
          </SubmitButton>
        </div>
      </Panel>
    </form>
  );
}

function Settings() {
  const q = useQuery({
    queryKey: ["firm", "settings"],
    queryFn: () => api<S<"FirmSetting">>("/firm/settings"),
  });
  const [v, setV] = useState({
    auto: true,
    upload: "200",
    rate: "",
    budget: "",
  });
  useEffect(() => {
    if (q.data)
      setV({
        auto: q.data.auto_processing_enabled,
        upload: String(q.data.daily_upload_limit),
        rate: centsToInput(q.data.hourly_rate_cents),
        budget: centsToInput(q.data.llm_daily_budget_cents),
      });
  }, [q.data]);
  const save = useAction(
    () =>
      api("/firm/settings", {
        method: "PUT",
        body: {
          auto_processing_enabled: v.auto,
          daily_upload_limit: Number(v.upload) || 0,
          hourly_rate_cents: parseEuro(v.rate) ?? 0,
          llm_daily_budget_cents: parseEuro(v.budget) ?? 0,
        },
      }),
    {
      success: "Einstellungen gespeichert.",
      invalidate: [["firm"], ["dashboard"]],
    },
  );
  if (!q.data) return <LoadingState />;
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Panel
        title="KI und Verarbeitung"
        description="Der Kill-Switch hält alle Modellaufrufe an. Belegerkennung, Regeln und Export laufen weiter."
      >
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="flex items-start gap-3 rounded-xl border p-3 text-sm sm:col-span-2">
            <input
              type="checkbox"
              className="mt-0.5 size-4 accent-[var(--primary)]"
              checked={v.auto}
              onChange={(e) => setV({ ...v, auto: e.target.checked })}
            />
            <span>
              <span className="font-medium">Automatische KI-Verarbeitung</span>
              <span className="block text-muted-foreground">
                Aus: Belege werden nur mit lokalen Regeln und Heuristiken
                vorkontiert.
              </span>
            </span>
          </label>
          <Field
            label="Tagesbudget Sprachmodelle (€)"
            htmlFor="s-b"
            hint="Danach antwortet der Assistent nur noch mit Textauszügen."
          >
            <Input
              id="s-b"
              inputMode="decimal"
              value={v.budget}
              onChange={(e) => setV({ ...v, budget: e.target.value })}
            />
          </Field>
          <Field label="Uploads pro Mandant und Tag" htmlFor="s-u">
            <Input
              id="s-u"
              type="number"
              min={1}
              value={v.upload}
              onChange={(e) => setV({ ...v, upload: e.target.value })}
            />
          </Field>
          <Field
            label="Stundensatz (€ netto)"
            htmlFor="s-r"
            hint="Für Zeitpositionen auf Honorarrechnungen."
          >
            <Input
              id="s-r"
              inputMode="decimal"
              value={v.rate}
              onChange={(e) => setV({ ...v, rate: e.target.value })}
            />
          </Field>
          <Field label="Aufbewahrung" htmlFor="s-ret">
            <Input
              id="s-ret"
              value={`${q.data.retention_years} Jahre (§ 147 AO)`}
              readOnly
            />
          </Field>
        </div>
        <div className="mt-5 flex justify-end">
          <SubmitButton pending={save.isPending}>
            <Save /> Speichern
          </SubmitButton>
        </div>
      </Panel>
    </form>
  );
}

type Staff = S<"StaffDTO">;
const STAFF_ROLES = ["berater", "sachbearbeiter", "sekretariat"] as const;

function NewStaff() {
  const [v, setV] = useState<S<"CreateUserInput">>({
    first_name: "",
    last_name: "",
    email: "",
    phone: "",
    title: "",
    role: "sachbearbeiter",
    password: "",
  });
  const create = useAction(() => api("/staff", { method: "POST", body: v }), {
    success: "Mitarbeiter angelegt.",
    invalidate: [["staff"]],
  });
  return (
    <FormDialog
      trigger={
        <Button>
          <Plus /> Mitarbeiter
        </Button>
      }
      title="Mitarbeiter anlegen"
      submitLabel="Anlegen"
      onSubmit={() => create.mutateAsync()}
      pending={create.isPending}
      disabled={
        v.password.length < 10 ||
        !v.email.includes("@") ||
        !v.first_name ||
        !v.last_name
      }
      wide
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="Vorname" htmlFor="st-f" required>
          <Input
            id="st-f"
            value={v.first_name}
            onChange={(e) => setV({ ...v, first_name: e.target.value })}
          />
        </Field>
        <Field label="Nachname" htmlFor="st-l" required>
          <Input
            id="st-l"
            value={v.last_name}
            onChange={(e) => setV({ ...v, last_name: e.target.value })}
          />
        </Field>
        <Field label="E-Mail" htmlFor="st-e" required>
          <Input
            id="st-e"
            type="email"
            value={v.email}
            onChange={(e) => setV({ ...v, email: e.target.value })}
          />
        </Field>
        <Field label="Telefon" htmlFor="st-p">
          <Input
            id="st-p"
            value={v.phone}
            onChange={(e) => setV({ ...v, phone: e.target.value })}
          />
        </Field>
        <Field label="Titel / Berufsbezeichnung" htmlFor="st-t">
          <Input
            id="st-t"
            value={v.title}
            onChange={(e) => setV({ ...v, title: e.target.value })}
            placeholder="z. B. Steuerberaterin"
          />
        </Field>
        <Field label="Rolle" htmlFor="st-r">
          <select
            id="st-r"
            className={selectClass}
            value={v.role}
            onChange={(e) => setV({ ...v, role: e.target.value as "berater" })}
          >
            {STAFF_ROLES.map((r) => (
              <option key={r} value={r}>
                {ROLE_LABEL[r]}
              </option>
            ))}
          </select>
        </Field>
        <Field
          label="Startpasswort"
          htmlFor="st-pw"
          required
          hint="Mindestens 10 Zeichen"
          className="sm:col-span-2"
        >
          <Input
            id="st-pw"
            type="password"
            autoComplete="new-password"
            value={v.password}
            onChange={(e) => setV({ ...v, password: e.target.value })}
          />
        </Field>
      </div>
    </FormDialog>
  );
}

function Team() {
  const me = useSession();
  const q = useQuery({
    queryKey: ["staff"],
    queryFn: () => api<Staff[] | null>("/staff"),
  });
  const update = useAction(
    (x: { u: Staff; patch: Partial<S<"UpdateUserInput">> }) =>
      api(`/staff/${x.u.id}`, {
        method: "PUT",
        body: {
          first_name: x.u.first_name,
          last_name: x.u.last_name,
          phone: x.u.phone,
          title: x.u.title,
          role: x.u.role,
          is_active: x.u.is_active,
          ...x.patch,
        },
      }),
    { success: "Mitarbeiter gespeichert.", invalidate: [["staff"]] },
  );
  return (
    <>
      <div className="mb-4 flex justify-end">
        <NewStaff />
      </div>
      <QueryView
        query={q}
        empty={<EmptyState icon={Users} title="Kein Team" />}
      >
        {(rows) => (
          <DataTable<Staff>
            caption="Team"
            rows={rows ?? []}
            rowKey={(r) => r.id}
            columns={[
              {
                key: "n",
                header: "Name",
                primary: true,
                cell: (r) => (
                  <span className="flex flex-col">
                    <span>
                      {r.first_name} {r.last_name}{" "}
                      {r.is_demo && <ToneBadge tone="promo">Demo</ToneBadge>}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {r.email}
                    </span>
                  </span>
                ),
              },
              {
                key: "r",
                header: "Rolle",
                cell: (r) =>
                  r.id === me.user.id ? (
                    ROLE_LABEL[r.role]
                  ) : (
                    <select
                      aria-label={`Rolle ${r.first_name} ${r.last_name}`}
                      className={selectClass + " h-8 w-40"}
                      value={r.role}
                      onChange={(e) =>
                        update.mutate({
                          u: r,
                          patch: { role: e.target.value as "berater" },
                        })
                      }
                    >
                      {STAFF_ROLES.map((x) => (
                        <option key={x} value={x}>
                          {ROLE_LABEL[x]}
                        </option>
                      ))}
                    </select>
                  ),
              },
              {
                key: "c",
                header: "Mandanten",
                align: "right",
                cell: (r) => number(r.client_count),
              },
              {
                key: "l",
                header: "Letzte Anmeldung",
                hideOnMobile: true,
                cell: (r) =>
                  r.last_login_at ? fmtDateTime(r.last_login_at) : "–",
              },
              {
                key: "a",
                header: "Status",
                cell: (r) =>
                  r.id === me.user.id ? (
                    <ToneBadge tone="success">Aktiv</ToneBadge>
                  ) : (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() =>
                        update.mutate({
                          u: r,
                          patch: { is_active: !r.is_active },
                        })
                      }
                    >
                      {r.is_active ? "Deaktivieren" : "Aktivieren"}
                    </Button>
                  ),
              },
            ]}
          />
        )}
      </QueryView>
    </>
  );
}

function TemplateEditor<T extends { id: string; name: string }>({
  item,
  fields,
  onSave,
  pending,
}: {
  item: T;
  fields: {
    key: keyof T & string;
    label: string;
    long?: boolean;
    number?: boolean;
  }[];
  onSave: (v: Record<string, string | number>) => void;
  pending: boolean;
}) {
  const [v, setV] = useState<Record<string, string | number>>(
    Object.fromEntries(
      fields.map((f) => [f.key, item[f.key] as string | number]),
    ),
  );
  return (
    <form
      className="space-y-3"
      onSubmit={(e) => {
        e.preventDefault();
        onSave(v);
      }}
    >
      {fields.map((f) => (
        <Field key={f.key} label={f.label} htmlFor={`${item.id}-${f.key}`}>
          {f.long ? (
            <Textarea
              id={`${item.id}-${f.key}`}
              rows={8}
              value={String(v[f.key] ?? "")}
              onChange={(e) => setV({ ...v, [f.key]: e.target.value })}
            />
          ) : (
            <Input
              id={`${item.id}-${f.key}`}
              type={f.number ? "number" : "text"}
              value={String(v[f.key] ?? "")}
              onChange={(e) =>
                setV({
                  ...v,
                  [f.key]: f.number ? Number(e.target.value) : e.target.value,
                })
              }
            />
          )}
        </Field>
      ))}
      <div className="flex justify-end">
        <SubmitButton size="sm" pending={pending}>
          <Save /> Speichern
        </SubmitButton>
      </div>
    </form>
  );
}

function LetterTemplates() {
  const q = useQuery({
    queryKey: ["letter-templates"],
    queryFn: () => api<S<"LetterTemplate">[] | null>("/letter-templates"),
  });
  const save = useAction(
    ({ id, v }: { id: string; v: Record<string, string | number> }) =>
      api(`/letter-templates/${id}`, { method: "PUT", body: v }),
    {
      success: "Vorlage gespeichert.",
      invalidate: [["letter-templates"]],
    },
  );
  return (
    <QueryView query={q}>
      {(rows) => (
        <div className="space-y-6">
          <p className="max-w-2xl text-sm text-muted-foreground">
            Platzhalter in doppelten geschweiften Klammern, z. B.{" "}
            <code>{"{{mandant}}"}</code>, <code>{"{{frist}}"}</code>,{" "}
            <code>{"{{bearbeiter}}"}</code>, <code>{"{{kanzlei}}"}</code>.
          </p>
          {(rows ?? []).map((t) => (
            <Panel
              key={t.id}
              title={t.name}
              description={<code className="text-xs">{t.key}</code>}
            >
              <TemplateEditor
                item={t}
                fields={[
                  { key: "name", label: "Name" },
                  { key: "subject", label: "Betreff" },
                  { key: "body", label: "Text", long: true },
                ]}
                onSave={(v) => save.mutate({ id: t.id, v })}
                pending={save.isPending}
              />
            </Panel>
          ))}
        </div>
      )}
    </QueryView>
  );
}

function DeadlineTemplates() {
  const q = useQuery({
    queryKey: ["deadline-templates"],
    queryFn: () => api<S<"DeadlineTemplate">[] | null>("/deadline-templates"),
  });
  const save = useAction(
    ({ id, v }: { id: string; v: Record<string, string | number> }) =>
      api(`/deadline-templates/${id}`, { method: "PUT", body: v }),
    {
      success: "Fristvorlage gespeichert.",
      invalidate: [["deadline-templates"]],
    },
  );
  return (
    <QueryView query={q}>
      {(rows) => (
        <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-2">
          {(rows ?? []).map((t) => (
            <Panel
              key={t.id}
              title={t.name}
              description={<code className="text-xs">{t.rule}</code>}
            >
              <TemplateEditor
                item={t}
                fields={[
                  { key: "name", label: "Name" },
                  { key: "description", label: "Beschreibung" },
                  { key: "lead_days", label: "Vorlauf (Tage)", number: true },
                ]}
                onSave={(v) => save.mutate({ id: t.id, v })}
                pending={save.isPending}
              />
            </Panel>
          ))}
        </div>
      )}
    </QueryView>
  );
}

function PrivacyRequests() {
  const q = useQuery({
    queryKey: ["dsgvo"],
    queryFn: () => api<S<"ListDSGVORequestsRow">[] | null>("/dsgvo-requests"),
  });
  const close = useAction(
    ({ id, status, note }: { id: string; status: string; note: string }) =>
      api(`/dsgvo-requests/${id}/close`, {
        method: "POST",
        body: { status, note },
      }),
    {
      success: "Anfrage abgeschlossen.",
      invalidate: [["dsgvo"]],
    },
  );
  return (
    <QueryView
      query={q}
      empty={
        <EmptyState
          icon={ShieldCheck}
          title="Keine Anfragen"
          hint="Mandanten stellen Auskunfts- und Löschanfragen im Portal."
        />
      }
    >
      {(rows) => (
        <DataTable<S<"ListDSGVORequestsRow">>
          caption="Datenschutz-Anfragen"
          rows={rows ?? []}
          rowKey={(r) => r.id}
          columns={[
            {
              key: "k",
              header: "Anfrage",
              primary: true,
              cell: (r) => (
                <span className="flex flex-col">
                  <span>{DSGVO_KIND[r.kind] ?? r.kind}</span>
                  <span className="text-xs text-muted-foreground">
                    {r.client_name}
                  </span>
                </span>
              ),
            },
            {
              key: "c",
              header: "Eingang",
              cell: (r) => fmtDateTime(r.created_at),
            },
            {
              key: "n",
              header: "Notiz",
              hideOnMobile: true,
              cell: (r) => r.note || "–",
            },
            {
              key: "s",
              header: "Status",
              cell: (r) => <StatusBadge map={DSGVO_STATUS} value={r.status} />,
            },
            {
              key: "x",
              header: <span className="sr-only">Aktion</span>,
              cell: (r) =>
                r.status === "open" && (
                  <ActionDialog
                    trigger={
                      <Button variant="outline" size="sm">
                        <CheckCircle2 /> Abschließen
                      </Button>
                    }
                    title="Anfrage abschließen"
                    description={
                      r.kind === "erasure"
                        ? "Die Löschung führen Sie im Mandanten unter „Datenschutz“ aus."
                        : "Die Auskunft laden Sie im Mandanten unter „Datenschutz“ herunter."
                    }
                    confirmLabel="Als erledigt markieren"
                    reason={{ label: "Vermerk", required: true }}
                    onConfirm={(note) =>
                      close.mutateAsync({ id: r.id, status: "completed", note })
                    }
                    pending={close.isPending}
                  />
                ),
            },
          ]}
        />
      )}
    </QueryView>
  );
}

function AuditLog() {
  const lp = useListParams();
  const list = useList<S<"ListAuditEventsRow">>("audit", "/audit-events", {
    page: lp.page,
    per_page: 30,
    q: lp.get("q"),
  });
  return (
    <>
      <Toolbar>
        <SearchBox
          value={lp.get("q")}
          onChange={(v) => lp.set({ q: v })}
          placeholder="Aktion oder Objekt …"
        />
      </Toolbar>
      <QueryView
        query={list}
        empty={<EmptyState icon={ScrollText} title="Keine Einträge" />}
      >
        {(p) => (
          <>
            <DataTable<S<"ListAuditEventsRow">>
              caption="Protokoll"
              dense
              rows={p.items ?? []}
              rowKey={(r) => String(r.id)}
              columns={[
                {
                  key: "t",
                  header: "Zeit",
                  cell: (r) => (
                    <span className="tabular">{fmtDateTime(r.created_at)}</span>
                  ),
                },
                {
                  key: "a",
                  header: "Aktion",
                  primary: true,
                  cell: (r) => <code className="text-xs">{r.action}</code>,
                },
                {
                  key: "w",
                  header: "Wer",
                  cell: (r) => r.actor_name || "System",
                },
                {
                  key: "o",
                  header: "Objekt",
                  hideOnMobile: true,
                  cell: (r) => (
                    <span className="text-xs text-muted-foreground">
                      {r.entity_type}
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

function Firm() {
  const can = useCan();
  const tabs = ALL_TABS.filter((t) =>
    t === "team"
      ? can("users.manage")
      : t === "protokoll"
        ? can("audit.read")
        : t === "datenschutz"
          ? can("dsgvo.manage")
          : can("firm.settings"),
  );
  const tab = useTab(tabs.length ? tabs : ["stammdaten"]) as Tab;
  if (!tabs.length) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Kanzlei"
        description="Stammdaten, Team, Vorlagen und Protokolle. Nur für die Mandatsleitung."
      />
      <UrlTabs
        current={tab}
        tabs={tabs.map((t) => ({ value: t, label: LABEL[t] }))}
      />
      {tab === "stammdaten" && <FirmData />}
      {tab === "einstellungen" && <Settings />}
      {tab === "team" && <Team />}
      {tab === "vorlagen" && <LetterTemplates />}
      {tab === "fristvorlagen" && <DeadlineTemplates />}
      {tab === "datenschutz" && <PrivacyRequests />}
      {tab === "protokoll" && <AuditLog />}
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <Firm />
    </Suspense>
  );
}
