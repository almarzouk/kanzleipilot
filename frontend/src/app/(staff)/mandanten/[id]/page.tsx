"use client";

import { useQuery } from "@tanstack/react-query";
import {
  CalendarPlus,
  Download,
  PencilLine,
  Plus,
  ShieldAlert,
  Trash2,
  Undo2,
  UserPlus,
} from "lucide-react";
import { Suspense, use, useState } from "react";
import { DataTable } from "@/components/app/data-table";
import {
  ActionDialog,
  Field,
  FormDialog,
  selectClass,
  useAction,
} from "@/components/app/form";
import { PagedFooter, minutesLabel } from "@/components/app/kp";
import {
  KeyValues,
  Money,
  PageHeader,
  Panel,
  Stat,
  StatusBadge,
  ToneBadge,
} from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { UrlTabs, useTab } from "@/components/app/url-tabs";
import { ClientForm } from "@/components/clients/client-form";
import {
  DocumentsTable,
  UploadBox,
  type DocRow,
} from "@/components/documents/documents";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, fileUrl, type S } from "@/lib/api";
import { fmtDate, fmtDateTime, number, todayIso } from "@/lib/format";
import {
  ASSIGNMENT_ROLE,
  CLIENT_STATUS,
  ENGAGEMENT_KIND,
  TAX_YEAR_STATUS,
  VAT_PERIOD,
} from "@/lib/labels";
import { useList, useStaffOptions } from "@/lib/queries";
import { useCan } from "@/lib/session";

type Detail = S<"ClientDetail">;
const TABS = [
  "uebersicht",
  "belege",
  "buchungen",
  "regeln",
  "kontakte",
  "steuerjahre",
  "team",
  "datenschutz",
] as const;
const LABEL: Record<(typeof TABS)[number], string> = {
  uebersicht: "Übersicht",
  belege: "Belege",
  buchungen: "Buchungen",
  regeln: "Regeln",
  kontakte: "Kontakte & Portal",
  steuerjahre: "Steuerjahre",
  team: "Team",
  datenschutz: "Datenschutz",
};

function Overview({ d }: { d: Detail }) {
  const c = d.client;
  const s = d.stats;
  const can = useCan();
  const [edit, setEdit] = useState(false);
  const save = useAction(
    (v: S<"ClientInput">) =>
      api(`/clients/${c.id}`, { method: "PUT", body: v }),
    {
      success: "Stammdaten gespeichert.",
      invalidate: [["clients"]],
      onSuccess: () => setEdit(false),
    },
  );
  const gen = useAction(
    () =>
      api<S<"GenOut">>(`/clients/${c.id}/deadlines/generate`, {
        method: "POST",
        body: { year: new Date().getFullYear() },
      }),
    {
      success: (r) => `${r.created} Fristen erzeugt.`,
      invalidate: [["clients"], ["deadlines"]],
    },
  );
  if (edit)
    return (
      <ClientForm
        initial={{
          name: c.name,
          legal_form: c.legal_form as S<"ClientInput">["legal_form"],
          industry: c.industry,
          street: c.street,
          zip: c.zip,
          city: c.city,
          email: c.email,
          phone: c.phone,
          tax_number: c.tax_number,
          vat_id: c.vat_id,
          iban: c.iban,
          chart: c.chart as "SKR03" | "SKR04",
          vat_period: c.vat_period as "monthly",
          permanent_extension: c.permanent_extension,
          status: c.status as "active",
          notes: c.notes,
          responsible_id: c.responsible_id ?? undefined,
        }}
        onSubmit={(v) => save.mutate(v)}
        pending={save.isPending}
        error={save.error}
        submitLabel="Speichern"
      />
    );
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label="Belege" value={number(s.documents)} />
        <Stat label="Zu prüfen" value={number(s.open_reviews)} tone="warning" />
        <Stat
          label="Nicht exportiert"
          value={number(s.unexported)}
          hint="freigegebene Buchungen"
        />
        <Stat label="Offene Fristen" value={number(s.open_deadlines)} />
      </div>
      <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.4fr_1fr]">
        <Panel
          title="Stammdaten"
          actions={
            can("clients.write") && (
              <Button variant="outline" size="sm" onClick={() => setEdit(true)}>
                <PencilLine /> Bearbeiten
              </Button>
            )
          }
        >
          <KeyValues
            items={[
              ["Rechtsform", c.legal_form],
              ["Branche", c.industry || "–"],
              ["Anschrift", `${c.street}, ${c.zip} ${c.city}`],
              ["E-Mail", c.email || "–"],
              ["Telefon", c.phone || "–"],
              ["Steuernummer", c.tax_number || "–"],
              ["USt-IdNr.", c.vat_id || "–"],
              ["Kontenrahmen", c.chart],
              [
                "USt-Voranmeldung",
                `${VAT_PERIOD[c.vat_period] ?? c.vat_period}${c.permanent_extension ? " · Dauerfristverlängerung" : ""}`,
              ],
              ["Verantwortlich", c.responsible_name || "–"],
            ]}
          />
          {c.notes && (
            <p className="mt-4 rounded-xl bg-muted/50 p-3 text-sm">{c.notes}</p>
          )}
        </Panel>
        <div className="space-y-6">
          <Panel
            title="Mandatsumfang"
            actions={
              can("deadlines.manage") && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => gen.mutate()}
                  disabled={gen.isPending}
                >
                  <CalendarPlus /> Fristen {new Date().getFullYear()} erzeugen
                </Button>
              )
            }
            bodyClassName="p-0"
          >
            {(d.engagements ?? []).length ? (
              <ul className="divide-y">
                {(d.engagements ?? []).map((e) => (
                  <li
                    key={e.id}
                    className="flex items-center justify-between gap-3 px-5 py-3 text-sm"
                  >
                    <span>
                      <span className="font-medium">
                        {ENGAGEMENT_KIND[e.kind] ?? e.kind}
                      </span>
                      <span className="block text-xs text-muted-foreground">
                        seit {fmtDate(e.starts_on)}
                        {e.ends_on ? ` · bis ${fmtDate(e.ends_on)}` : ""}
                      </span>
                    </span>
                    <span className="text-right">
                      <Money cents={e.monthly_fee_cents} />
                      <span className="block text-xs text-muted-foreground">
                        monatlich
                      </span>
                    </span>
                  </li>
                ))}
              </ul>
            ) : (
              <EmptyState title="Kein Auftrag hinterlegt" className="m-5" />
            )}
          </Panel>
          <Panel title="Zeiterfassung">
            <p className="text-sm">
              Nicht abgerechnete Zeit:{" "}
              <b className="tabular">{minutesLabel(s.unbilled_minutes)}</b>
            </p>
          </Panel>
        </div>
      </div>
    </div>
  );
}

function Documents({ d }: { d: Detail }) {
  const [page, setPage] = useState(1);
  const can = useCan();
  const list = useList<DocRow>("documents", "/documents", {
    client_id: d.client.id,
    page,
    per_page: 20,
  });
  return (
    <div className="space-y-6">
      {can("documents.upload") && <UploadBox clientId={d.client.id} />}
      <QueryView query={list} empty={<EmptyState title="Noch keine Belege" />}>
        {(p) => (
          <>
            <DocumentsTable rows={p.items ?? []} showClient={false} />
            <PagedFooter data={p} page={page} onPage={setPage} />
          </>
        )}
      </QueryView>
    </div>
  );
}

function Bookings({ d }: { d: Detail }) {
  const year = new Date().getFullYear();
  const [from, setFrom] = useState(`${year}-01-01`);
  const [to, setTo] = useState(todayIso());
  const [page, setPage] = useState(1);
  const can = useCan();
  const list = useList<S<"ListBookingEntriesRow">>(
    "bookings",
    `/clients/${d.client.id}/bookings`,
    { from, to, page, per_page: 25 },
  );
  const totals = useQuery({
    queryKey: ["bookings", "totals", d.client.id, from, to],
    queryFn: () =>
      api<S<"AccountTotalsRow">[] | null>(
        `/clients/${d.client.id}/account-totals`,
        { query: { from, to } },
      ),
  });
  const reverse = useAction(
    ({ id, reason }: { id: string; reason: string }) =>
      api(`/bookings/${id}/reverse`, { method: "POST", body: { reason } }),
    {
      success: "Storno gebucht.",
      invalidate: [["bookings"]],
    },
  );
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end gap-3">
        <Field label="Von" htmlFor="b-from">
          <Input
            id="b-from"
            type="date"
            value={from}
            onChange={(e) => setFrom(e.target.value)}
          />
        </Field>
        <Field label="Bis" htmlFor="b-to">
          <Input
            id="b-to"
            type="date"
            value={to}
            onChange={(e) => setTo(e.target.value)}
          />
        </Field>
      </div>
      <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 xl:grid-cols-[1fr_22rem]">
        <QueryView
          query={list}
          empty={<EmptyState title="Keine Buchungen im Zeitraum" />}
        >
          {(p) => (
            <div>
              <DataTable<S<"ListBookingEntriesRow">>
                caption="Buchungen"
                dense
                rows={p.items ?? []}
                rowKey={(r) => r.id}
                columns={[
                  {
                    key: "date",
                    header: "Datum",
                    cell: (r) => fmtDate(r.booking_date),
                  },
                  {
                    key: "text",
                    header: "Buchungstext",
                    primary: true,
                    cell: (r) => (
                      <span className="flex flex-col">
                        <span>{r.booking_text}</span>
                        <span className="text-xs text-muted-foreground">
                          {r.account_number} {r.account_name} · Gegenkonto{" "}
                          {r.contra_account} · BU {r.tax_key}
                        </span>
                      </span>
                    ),
                  },
                  {
                    key: "amount",
                    header: "Betrag",
                    align: "right",
                    cell: (r) => <Money cents={r.amount_cents} />,
                  },
                  {
                    key: "state",
                    header: "Status",
                    cell: (r) =>
                      r.reversal_of ? (
                        <ToneBadge tone="danger">Storno</ToneBadge>
                      ) : r.export_id ? (
                        <ToneBadge tone="primary">Exportiert</ToneBadge>
                      ) : (
                        <ToneBadge tone="success">Freigegeben</ToneBadge>
                      ),
                  },
                  {
                    key: "act",
                    header: <span className="sr-only">Aktion</span>,
                    hideOnMobile: true,
                    cell: (r) =>
                      can("review.decide") &&
                      !r.reversal_of && (
                        <ActionDialog
                          trigger={
                            <Button variant="ghost" size="sm">
                              <Undo2 /> Stornieren
                            </Button>
                          }
                          title="Buchung stornieren"
                          description="Buchungen werden nie gelöscht. Es entsteht eine Gegenbuchung (GoBD)."
                          confirmLabel="Storno buchen"
                          destructive
                          reason={{ label: "Grund", required: true }}
                          onConfirm={(reason) =>
                            reverse.mutateAsync({ id: r.id, reason })
                          }
                          pending={reverse.isPending}
                        />
                      ),
                  },
                ]}
              />
              <PagedFooter data={p} page={page} onPage={setPage} />
            </div>
          )}
        </QueryView>
        <Panel title="Summen je Konto" bodyClassName="p-0">
          <QueryView
            query={totals}
            empty={<EmptyState title="Keine Summen" className="m-5" />}
          >
            {(rows) => (
              <ul className="divide-y text-sm">
                {(rows ?? []).map((r) => (
                  <li
                    key={r.account_number}
                    className="flex items-center justify-between gap-3 px-5 py-2.5"
                  >
                    <span className="min-w-0">
                      <span className="font-medium tabular">
                        {r.account_number}
                      </span>{" "}
                      <span className="text-muted-foreground">
                        {r.account_name}
                      </span>
                      <span className="block text-xs text-muted-foreground">
                        {r.entries} Buchungen
                      </span>
                    </span>
                    <Money cents={r.total_cents} />
                  </li>
                ))}
              </ul>
            )}
          </QueryView>
        </Panel>
      </div>
    </div>
  );
}

function Rules({ d }: { d: Detail }) {
  const can = useCan();
  const q = useQuery({
    queryKey: ["clients", "rules", d.client.id],
    queryFn: () =>
      api<S<"ListBookingRulesRow">[] | null>(`/clients/${d.client.id}/rules`),
  });
  const del = useAction(
    (id: string) =>
      api(`/clients/${d.client.id}/rules/${id}`, { method: "DELETE" }),
    { success: "Regel deaktiviert.", invalidate: [["clients", "rules"]] },
  );
  return (
    <>
      <p className="mb-4 max-w-2xl text-sm text-muted-foreground">
        Regeln entstehen aus Korrekturen in der Prüfung. Sie gelten nur für
        diesen Mandanten und haben Vorrang vor jedem Modellvorschlag.
      </p>
      <QueryView
        query={q}
        empty={
          <EmptyState
            title="Noch keine Regeln"
            hint="Korrigieren Sie einen Vorschlag mit „Als Regel merken“."
          />
        }
      >
        {(rows) => (
          <DataTable<S<"ListBookingRulesRow">>
            caption="Kontierungsregeln"
            rows={rows ?? []}
            rowKey={(r) => r.id}
            columns={[
              {
                key: "match",
                header: "Wenn",
                primary: true,
                cell: (r) => (
                  <span>
                    {r.match_field === "supplier" ? "Lieferant" : r.match_field}{" "}
                    enthält „{r.match_value}“
                  </span>
                ),
              },
              {
                key: "then",
                header: "Dann",
                cell: (r) => `Konto ${r.account_number} · BU ${r.tax_key}`,
              },
              {
                key: "hits",
                header: "Treffer",
                align: "right",
                cell: (r) => number(r.hit_count),
              },
              {
                key: "by",
                header: "Angelegt",
                hideOnMobile: true,
                cell: (r) =>
                  `${r.created_by_name || "System"} · ${fmtDate(r.created_at)}`,
              },
              {
                key: "state",
                header: "Status",
                cell: (r) =>
                  r.is_active ? (
                    <ToneBadge tone="success">Aktiv</ToneBadge>
                  ) : (
                    <ToneBadge tone="neutral">Inaktiv</ToneBadge>
                  ),
              },
              {
                key: "x",
                header: <span className="sr-only">Aktion</span>,
                cell: (r) =>
                  can("rules.manage") &&
                  r.is_active && (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => del.mutate(r.id)}
                      aria-label={`Regel ${r.match_value} deaktivieren`}
                    >
                      <Trash2 />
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

function Contacts({ d }: { d: Detail }) {
  const can = useCan();
  const id = d.client.id;
  const [c, setC] = useState({ name: "", function: "", email: "", phone: "" });
  const [u, setU] = useState({
    first_name: "",
    last_name: "",
    email: "",
    password: "",
  });
  const addC = useAction(
    () => api(`/clients/${id}/contacts`, { method: "POST", body: c }),
    { success: "Kontakt angelegt.", invalidate: [["clients"]] },
  );
  const delC = useAction(
    (cid: string) =>
      api(`/clients/${id}/contacts/${cid}`, { method: "DELETE" }),
    { success: "Kontakt entfernt.", invalidate: [["clients"]] },
  );
  const addU = useAction(
    () => api(`/clients/${id}/portal-users`, { method: "POST", body: u }),
    { success: "Portalzugang angelegt.", invalidate: [["clients"]] },
  );
  return (
    <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-2">
      <Panel
        title="Ansprechpartner"
        bodyClassName="p-0"
        actions={
          can("clients.write") && (
            <FormDialog
              trigger={
                <Button variant="outline" size="sm">
                  <Plus /> Kontakt
                </Button>
              }
              title="Ansprechpartner hinzufügen"
              submitLabel="Speichern"
              onSubmit={() => addC.mutateAsync()}
              pending={addC.isPending}
              disabled={c.name.trim().length < 2}
            >
              {(["name", "function", "email", "phone"] as const).map((k) => (
                <Field
                  key={k}
                  label={
                    {
                      name: "Name",
                      function: "Funktion",
                      email: "E-Mail",
                      phone: "Telefon",
                    }[k]
                  }
                  htmlFor={`ct-${k}`}
                  required={k === "name"}
                >
                  <Input
                    id={`ct-${k}`}
                    type={k === "email" ? "email" : "text"}
                    value={c[k]}
                    onChange={(e) => setC({ ...c, [k]: e.target.value })}
                  />
                </Field>
              ))}
            </FormDialog>
          )
        }
      >
        {(d.contacts ?? []).length ? (
          <ul className="divide-y">
            {(d.contacts ?? []).map((x) => (
              <li
                key={x.id}
                className="flex items-center justify-between gap-3 px-5 py-3 text-sm"
              >
                <span className="min-w-0">
                  <span className="font-medium">{x.name}</span>
                  {x.function && (
                    <span className="text-muted-foreground">
                      {" "}
                      · {x.function}
                    </span>
                  )}
                  <span className="block truncate text-xs text-muted-foreground">
                    {[x.email, x.phone].filter(Boolean).join(" · ")}
                  </span>
                </span>
                {can("clients.write") && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => delC.mutate(x.id)}
                    aria-label={`${x.name} entfernen`}
                  >
                    <Trash2 />
                  </Button>
                )}
              </li>
            ))}
          </ul>
        ) : (
          <EmptyState title="Keine Ansprechpartner" className="m-5" />
        )}
      </Panel>
      <Panel
        title="Portalzugänge"
        description="Mandanten sehen nur ihre eigenen Belege, Anforderungen und Nachrichten."
        bodyClassName="p-0"
        actions={
          can("clients.write") && (
            <FormDialog
              trigger={
                <Button variant="outline" size="sm">
                  <UserPlus /> Zugang
                </Button>
              }
              title="Portalzugang anlegen"
              description="Der Mandant meldet sich mit E-Mail und diesem Startpasswort an."
              submitLabel="Zugang anlegen"
              onSubmit={() => addU.mutateAsync()}
              pending={addU.isPending}
              disabled={u.password.length < 10 || !u.email.includes("@")}
            >
              <div className="grid gap-3 sm:grid-cols-2">
                <Field label="Vorname" htmlFor="pu-f" required>
                  <Input
                    id="pu-f"
                    value={u.first_name}
                    onChange={(e) => setU({ ...u, first_name: e.target.value })}
                  />
                </Field>
                <Field label="Nachname" htmlFor="pu-l" required>
                  <Input
                    id="pu-l"
                    value={u.last_name}
                    onChange={(e) => setU({ ...u, last_name: e.target.value })}
                  />
                </Field>
              </div>
              <Field label="E-Mail" htmlFor="pu-e" required>
                <Input
                  id="pu-e"
                  type="email"
                  value={u.email}
                  onChange={(e) => setU({ ...u, email: e.target.value })}
                />
              </Field>
              <Field
                label="Startpasswort"
                htmlFor="pu-p"
                required
                hint="Mindestens 10 Zeichen"
              >
                <Input
                  id="pu-p"
                  type="password"
                  autoComplete="new-password"
                  value={u.password}
                  onChange={(e) => setU({ ...u, password: e.target.value })}
                />
              </Field>
            </FormDialog>
          )
        }
      >
        {(d.portal_users ?? []).length ? (
          <ul className="divide-y">
            {(d.portal_users ?? []).map((x) => (
              <li
                key={x.id}
                className="flex items-center justify-between gap-3 px-5 py-3 text-sm"
              >
                <span className="min-w-0">
                  <span className="font-medium">
                    {x.first_name} {x.last_name}
                  </span>
                  <span className="block truncate text-xs text-muted-foreground">
                    {x.email}
                  </span>
                </span>
                <span className="flex flex-col items-end gap-1 text-xs text-muted-foreground">
                  {x.is_demo && <ToneBadge tone="promo">Demo</ToneBadge>}
                  {x.last_login_at
                    ? `zuletzt ${fmtDateTime(x.last_login_at)}`
                    : "noch nie angemeldet"}
                </span>
              </li>
            ))}
          </ul>
        ) : (
          <EmptyState title="Kein Portalzugang" className="m-5" />
        )}
      </Panel>
    </div>
  );
}

function TaxYears({ d }: { d: Detail }) {
  const can = useCan();
  const save = useAction(
    ({
      year,
      status,
      notes,
    }: {
      year: number;
      status: string;
      notes: string;
    }) =>
      api(`/clients/${d.client.id}/tax-years/${year}`, {
        method: "PUT",
        body: { status, notes, declared: {} },
      }),
    { success: "Steuerjahr gespeichert.", invalidate: [["clients"]] },
  );
  const rows = d.tax_years ?? [];
  if (!rows.length) return <EmptyState title="Keine Steuerjahre" />;
  return (
    <DataTable<S<"ListTaxYearsRow">>
      caption="Steuerjahre"
      rows={rows}
      rowKey={(r) => r.id}
      columns={[
        {
          key: "y",
          header: "Jahr",
          primary: true,
          cell: (r) => <span className="font-semibold tabular">{r.year}</span>,
        },
        {
          key: "docs",
          header: "Belege",
          align: "right",
          cell: (r) => number(r.document_count),
        },
        {
          key: "filed",
          header: "Erklärt am",
          cell: (r) => fmtDate(r.filed_at),
        },
        {
          key: "notes",
          header: "Notiz",
          hideOnMobile: true,
          cell: (r) => (
            <span className="text-muted-foreground">{r.notes || "–"}</span>
          ),
        },
        {
          key: "s",
          header: "Status",
          cell: (r) =>
            can("clients.write") || can("assessments.manage") ? (
              <select
                aria-label={`Status ${r.year}`}
                className={selectClass + " h-8 w-40"}
                value={r.status}
                onChange={(e) =>
                  save.mutate({
                    year: r.year,
                    status: e.target.value,
                    notes: r.notes,
                  })
                }
              >
                {Object.entries(TAX_YEAR_STATUS).map(([v, s]) => (
                  <option key={v} value={v}>
                    {s.label}
                  </option>
                ))}
              </select>
            ) : (
              <StatusBadge map={TAX_YEAR_STATUS} value={r.status} />
            ),
        },
      ]}
    />
  );
}

function Team({ d }: { d: Detail }) {
  const can = useCan();
  const manage = can("assignments.manage");
  const staff = useStaffOptions(manage);
  const [user, setUser] = useState("");
  const [role, setRole] = useState<"bearbeitung" | "vertretung" | "leitung">(
    "bearbeitung",
  );
  const add = useAction(
    () =>
      api(`/clients/${d.client.id}/assignments`, {
        method: "PUT",
        body: { user_id: user, role },
      }),
    {
      success: "Zuordnung gespeichert.",
      invalidate: [["clients"]],
      onSuccess: () => setUser(""),
    },
  );
  const del = useAction(
    (uid: string) =>
      api(`/clients/${d.client.id}/assignments/${uid}`, { method: "DELETE" }),
    { success: "Zuordnung entfernt.", invalidate: [["clients"]] },
  );
  return (
    <Panel
      title="Zugeordnetes Team"
      description="Sachbearbeiter sehen nur Mandanten, denen sie hier zugeordnet sind."
      bodyClassName="p-0"
    >
      <ul className="divide-y">
        {(d.assignments ?? []).map((a) => (
          <li
            key={a.user_id}
            className="flex items-center justify-between gap-3 px-5 py-3 text-sm"
          >
            <span>
              <span className="font-medium">
                {a.first_name} {a.last_name}
              </span>
              <span className="block text-xs text-muted-foreground">
                {ASSIGNMENT_ROLE[a.role] ?? a.role}
              </span>
            </span>
            {manage && (
              <Button
                variant="ghost"
                size="sm"
                onClick={() => del.mutate(a.user_id)}
                aria-label={`${a.first_name} ${a.last_name} entfernen`}
              >
                <Trash2 />
              </Button>
            )}
          </li>
        ))}
      </ul>
      {manage && (
        <form
          className="flex flex-col gap-3 border-t p-5 sm:flex-row sm:items-end"
          onSubmit={(e) => {
            e.preventDefault();
            add.mutate();
          }}
        >
          <Field label="Mitarbeiter" htmlFor="as-u" className="flex-1">
            <select
              id="as-u"
              className={selectClass}
              value={user}
              onChange={(e) => setUser(e.target.value)}
            >
              <option value="">Auswählen …</option>
              {(staff.data ?? []).map((s) => (
                <option key={s.value} value={s.value}>
                  {s.label}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Rolle" htmlFor="as-r">
            <select
              id="as-r"
              className={selectClass}
              value={role}
              onChange={(e) => setRole(e.target.value as typeof role)}
            >
              {Object.entries(ASSIGNMENT_ROLE).map(([v, l]) => (
                <option key={v} value={v}>
                  {l}
                </option>
              ))}
            </select>
          </Field>
          <Button type="submit" disabled={!user || add.isPending}>
            <Plus /> Zuordnen
          </Button>
        </form>
      )}
    </Panel>
  );
}

function Privacy({ d }: { d: Detail }) {
  const can = useCan();
  const [name, setName] = useState("");
  const erase = useAction(
    () =>
      api<S<"ErasureResult">>(`/clients/${d.client.id}/erase`, {
        method: "POST",
        body: { confirm_name: name },
      }),
    {
      success: (r) => `Personenbezogene Daten anonymisiert. ${r.note}`,
      invalidate: [["clients"]],
    },
  );
  if (!can("dsgvo.manage"))
    return (
      <EmptyState
        title="Nur für Berater"
        hint="Auskunft und Löschung werden von der Mandatsleitung bearbeitet."
      />
    );
  return (
    <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-2">
      <Panel
        title="Auskunft (Art. 15 DSGVO)"
        description="Alle gespeicherten Daten des Mandanten als JSON-Datei."
      >
        <Button variant="outline" asChild>
          <a href={fileUrl(`/clients/${d.client.id}/dsgvo-export`)}>
            <Download /> Datenauskunft herunterladen
          </a>
        </Button>
      </Panel>
      <Panel
        title="Löschung (Art. 17 DSGVO)"
        description="Personenbezogene Daten werden anonymisiert. Buchungen und Belege bleiben wegen der gesetzlichen Aufbewahrung (§ 147 AO) erhalten."
      >
        {d.client.anonymized_at ? (
          <ToneBadge tone="neutral">
            Anonymisiert am {fmtDate(d.client.anonymized_at)}
          </ToneBadge>
        ) : (
          <form
            className="space-y-3"
            onSubmit={(e) => {
              e.preventDefault();
              erase.mutate();
            }}
          >
            <Field
              label={`Zur Bestätigung den Namen eingeben: ${d.client.name}`}
              htmlFor="er-n"
            >
              <Input
                id="er-n"
                value={name}
                onChange={(e) => setName(e.target.value)}
                autoComplete="off"
              />
            </Field>
            <Button
              type="submit"
              variant="destructive"
              disabled={name !== d.client.name || erase.isPending}
            >
              <ShieldAlert /> Daten anonymisieren
            </Button>
          </form>
        )}
      </Panel>
    </div>
  );
}

function ClientView({ id }: { id: string }) {
  const tab = useTab(TABS);
  const can = useCan();
  const q = useQuery({
    queryKey: ["clients", "one", id],
    queryFn: () => api<Detail>(`/clients/${id}`),
  });
  const visible = TABS.filter((t) =>
    t === "buchungen"
      ? can("bookings.read")
      : t === "regeln"
        ? can("bookings.read")
        : t === "datenschutz"
          ? can("dsgvo.manage")
          : true,
  );
  return (
    <QueryView query={q}>
      {(d) => (
        <>
          <PageHeader
            title={d.client.name}
            back={{ href: "/mandanten", label: "Mandanten" }}
            meta={
              <>
                <StatusBadge map={CLIENT_STATUS} value={d.client.status} />
                <ToneBadge tone="neutral">Nr. {d.client.client_no}</ToneBadge>
                <ToneBadge tone="neutral">{d.client.chart}</ToneBadge>
              </>
            }
          />
          <UrlTabs
            current={tab}
            tabs={visible.map((t) => ({ value: t, label: LABEL[t] }))}
          />
          {tab === "uebersicht" && <Overview d={d} />}
          {tab === "belege" && <Documents d={d} />}
          {tab === "buchungen" && <Bookings d={d} />}
          {tab === "regeln" && <Rules d={d} />}
          {tab === "kontakte" && <Contacts d={d} />}
          {tab === "steuerjahre" && <TaxYears d={d} />}
          {tab === "team" && <Team d={d} />}
          {tab === "datenschutz" && <Privacy d={d} />}
        </>
      )}
    </QueryView>
  );
}

export default function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  return (
    <Suspense>
      <ClientView id={id} />
    </Suspense>
  );
}
