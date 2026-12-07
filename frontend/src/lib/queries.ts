"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { api, type Paged, type Query, type S } from "./api";

/** Einheitliche Query-Keys: [Ressource, Parameter] */
export const qk = {
  notifications: ["notifications"],
  me: ["auth", "me"],
  list: (resource: string, q?: Query) =>
    q ? [resource, "list", q] : [resource, "list"],
  one: (resource: string, id: string) => [resource, "one", id],
};

export function useList<T>(
  resource: string,
  path: string,
  q?: Query,
  enabled = true,
) {
  return useQuery({
    queryKey: qk.list(resource, q),
    queryFn: () => api<Paged<T>>(path, { query: q }),
    placeholderData: keepPreviousData,
    enabled,
  });
}

export function useOne<T>(
  resource: string,
  id: string | undefined,
  path: string,
) {
  return useQuery({
    queryKey: qk.one(resource, id ?? ""),
    queryFn: () => api<T>(path),
    enabled: !!id,
  });
}

export function useNotifications() {
  return useQuery({
    queryKey: qk.notifications,
    queryFn: () => api<S<"Notification">[] | null>("/notifications"),
    refetchInterval: 60_000,
  });
}

/** Kleine Mandantenliste für Auswahlfelder (sichtbare Mandanten der Rolle) */
export function useClientOptions() {
  return useQuery({
    queryKey: ["clients", "options"],
    queryFn: async () => {
      const all: S<"ListClientsRow">[] = [];
      for (let page = 1; page <= 10; page++) {
        const p = await api<Paged<S<"ListClientsRow">>>("/clients", {
          query: { per_page: 100, page, sort: "name" },
        });
        all.push(...(p.items ?? []));
        if (all.length >= p.total || !p.items?.length) break;
      }
      return all;
    },
    staleTime: 5 * 60_000,
    select: (rows) =>
      rows.map((c) => ({
        value: c.id,
        label: `${c.client_no} · ${c.name}`,
        chart: c.chart,
      })),
  });
}

export function useStaffOptions(enabled = true) {
  return useQuery({
    queryKey: ["staff", "options"],
    queryFn: () => api<S<"StaffDTO">[] | null>("/staff"),
    staleTime: 5 * 60_000,
    enabled,
    select: (rows) =>
      (rows ?? [])
        .filter((u) => u.is_active)
        .map((u) => ({ value: u.id, label: `${u.first_name} ${u.last_name}` })),
  });
}

export function useAccounts(chart: string | undefined) {
  return useQuery({
    queryKey: ["accounts", chart],
    queryFn: () =>
      api<S<"Account">[] | null>("/accounts", { query: { chart } }),
    enabled: !!chart,
    staleTime: Infinity,
  });
}

export function useTaxKeys() {
  return useQuery({
    queryKey: ["tax-keys"],
    queryFn: () => api<S<"TaxKey">[] | null>("/tax-keys"),
    staleTime: Infinity,
  });
}

export function useMeta() {
  return useQuery({
    queryKey: ["meta"],
    queryFn: () => api<S<"MetaOut">>("/meta"),
    staleTime: Infinity,
  });
}
