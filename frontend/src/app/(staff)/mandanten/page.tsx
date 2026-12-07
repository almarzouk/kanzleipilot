"use client";

import { Plus, Users } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import {
  DataTable,
  FilterSelect,
  SearchBox,
  Toolbar,
  useListParams,
} from "@/components/app/data-table";
import { PagedFooter } from "@/components/app/kp";
import { PageHeader, StatusBadge, ToneBadge } from "@/components/app/page";
import { EmptyState, QueryView } from "@/components/app/states";
import { Button } from "@/components/ui/button";
import type { S } from "@/lib/api";
import { fmtDate } from "@/lib/format";
import { CLIENT_STATUS, LEGAL_FORMS } from "@/lib/labels";
import { useList } from "@/lib/queries";
import { useCan, useSession } from "@/lib/session";

type Row = S<"ListClientsRow">;

function Clients() {
  const lp = useListParams({ sort: "name" });
  const can = useCan();
  const me = useSession();
  const q = {
    page: lp.page,
    per_page: 25,
    q: lp.get("q"),
    status: lp.get("status"),
    legal_form: lp.get("legal_form"),
    sort: lp.get("sort"),
  };
  const list = useList<Row>("clients", "/clients", q);
  return (
    <>
      <PageHeader
        title="Mandanten"
        description={
          me.user.role === "sachbearbeiter"
            ? "Mandanten, die Ihnen zugeordnet sind."
            : "Alle Mandanten der Kanzlei."
        }
        actions={
          can("clients.write") && (
            <Button asChild>
              <Link href="/mandanten/neu">
                <Plus /> Neuer Mandant
              </Link>
            </Button>
          )
        }
      />
      <Toolbar>
        <SearchBox
          value={lp.get("q")}
          onChange={(v) => lp.set({ q: v })}
          placeholder="Name, Nummer oder Ort …"
        />
        <FilterSelect
          label="Status"
          value={lp.get("status")}
          onChange={(v) => lp.set({ status: v })}
          options={Object.entries(CLIENT_STATUS).map(([value, s]) => ({
            value,
            label: s.label,
          }))}
        />
        <FilterSelect
          label="Rechtsform"
          value={lp.get("legal_form")}
          onChange={(v) => lp.set({ legal_form: v })}
          options={LEGAL_FORMS.map((f) => ({ value: f, label: f }))}
        />
        <FilterSelect
          label="Sortierung"
          emptyLabel="Sortierung: Name"
          value={lp.get("sort") === "name" ? "" : lp.get("sort")}
          onChange={(v) => lp.set({ sort: v || "name" })}
          options={[
            { value: "client_no", label: "Mandantennummer" },
            { value: "reviews", label: "Meiste offene Prüfungen" },
          ]}
        />
      </Toolbar>
      <QueryView
        query={list}
        empty={
          <EmptyState
            icon={Users}
            title="Keine Mandanten gefunden"
            hint="Passen Sie Suche oder Filter an."
          />
        }
      >
        {(p) => (
          <>
            <DataTable<Row>
              caption="Mandanten"
              rows={p.items ?? []}
              rowKey={(r) => r.id}
              href={(r) => `/mandanten/${r.id}`}
              columns={[
                {
                  key: "name",
                  header: "Mandant",
                  primary: true,
                  cell: (r) => (
                    <span className="flex flex-col">
                      <span>{r.name}</span>
                      <span className="text-xs font-normal text-muted-foreground">
                        Nr. {r.client_no} · {r.legal_form}
                      </span>
                    </span>
                  ),
                },
                {
                  key: "city",
                  header: "Ort",
                  cell: (r) => r.city,
                  hideOnMobile: true,
                },
                {
                  key: "resp",
                  header: "Verantwortlich",
                  cell: (r) => r.responsible_name || "–",
                  hideOnMobile: true,
                },
                {
                  key: "chart",
                  header: "Kontenrahmen",
                  cell: (r) => <ToneBadge tone="neutral">{r.chart}</ToneBadge>,
                },
                {
                  key: "reviews",
                  header: "Zu prüfen",
                  align: "right",
                  cell: (r) =>
                    r.open_reviews ? (
                      <ToneBadge tone="warning">{r.open_reviews}</ToneBadge>
                    ) : (
                      <span className="text-muted-foreground">–</span>
                    ),
                },
                {
                  key: "deadline",
                  header: "Nächste Frist",
                  cell: (r) =>
                    r.next_deadline ? fmtDate(r.next_deadline) : "–",
                },
                {
                  key: "status",
                  header: "Status",
                  cell: (r) => (
                    <StatusBadge map={CLIENT_STATUS} value={r.status} />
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
      <Clients />
    </Suspense>
  );
}
