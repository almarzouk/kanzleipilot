"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useContext, useEffect } from "react";
import { api, ApiError, type S } from "./api";

export type Me = S<"MeDTO">;
export type Role = "berater" | "sachbearbeiter" | "sekretariat" | "mandant";

export const meQueryKey = ["auth", "me"];

export function useMe() {
  return useQuery({
    queryKey: meQueryKey,
    queryFn: () => api<Me>("/auth/me"),
    retry: (n, e) => !(e instanceof ApiError && e.status === 401) && n < 2,
    staleTime: 60_000,
  });
}

const SessionCtx = createContext<Me | null>(null);

export function useSession() {
  const me = useContext(SessionCtx);
  if (!me) throw new Error("useSession außerhalb einer angemeldeten Ansicht");
  return me;
}

export const roleOf = (me: Me) => me.user.role as Role;
const academic = (t: string) =>
  /^(Dr|Prof)/.test(t)
    ? t
        .split(" ")
        .filter((p) => /^(Dr|Prof)/.test(p))
        .join(" ") + " "
    : "";
export const fullName = (me: Me) =>
  `${academic(me.user.title ?? "")}${me.user.first_name} ${me.user.last_name}`.trim();

/** Fähigkeiten spiegeln das Rollenmodell des Backends; die API prüft trotzdem jede Anfrage. */
export function useCan() {
  const me = useSession();
  const caps = new Set(me.capabilities ?? []);
  return (...cs: string[]) => cs.some((c) => caps.has(c));
}

export const homeFor = (me: Me) =>
  me.user.role === "mandant" ? "/portal" : "/uebersicht";

/** Schützt einen Bereich: ohne Anmeldung → Login; falscher Bereich → eigene Startseite. */
export function SessionGate({
  area,
  children,
  fallback,
}: {
  area: "staff" | "portal";
  children: React.ReactNode;
  fallback: React.ReactNode;
}) {
  const me = useMe();
  const router = useRouter();
  const pathname = usePathname();
  const unauthorized = me.error instanceof ApiError && me.error.status === 401;
  const allowed =
    me.data &&
    (area === "portal"
      ? me.data.user.role === "mandant"
      : me.data.user.role !== "mandant");

  useEffect(() => {
    if (unauthorized)
      router.replace(`/login?weiter=${encodeURIComponent(pathname)}`);
    else if (me.data && !allowed) router.replace(homeFor(me.data));
  }, [unauthorized, me.data, allowed, router, pathname]);

  if (!me.data || !allowed) return <>{fallback}</>;
  return <SessionCtx.Provider value={me.data}>{children}</SessionCtx.Provider>;
}

export function useLogout() {
  const qc = useQueryClient();
  const router = useRouter();
  return async () => {
    await api("/auth/logout", { method: "POST" }).catch(() => undefined);
    qc.clear();
    router.replace("/login");
  };
}
