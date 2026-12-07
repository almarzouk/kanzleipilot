"use client";

import { useQueryClient } from "@tanstack/react-query";
import { Briefcase, Calculator, ClipboardList, Store } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { errorMessage } from "@/components/app/form";
import { api } from "@/lib/api";
import { homeFor, meQueryKey, type Me } from "@/lib/session";

export const DEMO_ROLES = [
  {
    role: "berater",
    label: "Steuerberaterin",
    who: "Daniela Wolf",
    text: "Freigaben, Einsprüche, Honorar, Kanzleieinstellungen",
    icon: Briefcase,
  },
  {
    role: "sachbearbeiter",
    label: "Sachbearbeitung",
    who: "Jonas Keller",
    text: "Belegprüfung, Kontierung, DATEV-Export für eigene Mandanten",
    icon: Calculator,
  },
  {
    role: "sekretariat",
    label: "Sekretariat",
    who: "Mira Sommer",
    text: "Fristen, Unterlagenanforderungen, Schreiben und Nachrichten",
    icon: ClipboardList,
  },
  {
    role: "mandant",
    label: "Mandant",
    who: "Tobias Hoffmann, Bäckerei Hoffmann GmbH",
    text: "Mandantenportal: Belege hochladen, Aufgaben, Freigaben",
    icon: Store,
  },
] as const;

export function useDemoLogin() {
  const router = useRouter();
  const qc = useQueryClient();
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  async function demoLogin(role: string) {
    setBusy(role);
    setError(null);
    try {
      const me = await api<Me>("/auth/demo", {
        method: "POST",
        body: { role },
      });
      qc.setQueryData(meQueryKey, me);
      router.replace(homeFor(me));
    } catch (e) {
      setError(errorMessage(e));
      setBusy(null);
    }
  }
  return { demoLogin, busy, error };
}
