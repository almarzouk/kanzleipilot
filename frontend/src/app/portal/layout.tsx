"use client";

import {
  CheckCheck,
  Home,
  Inbox,
  ListChecks,
  Mail,
  ShieldCheck,
} from "lucide-react";
import { LoadingState } from "@/components/app/states";
import { StaffShell, type NavItem } from "@/components/app/staff-shell";
import { SessionGate, useSession } from "@/lib/session";

const items: NavItem[] = [
  { href: "/portal", label: "Start", icon: Home, exact: true },
  { href: "/portal/belege", label: "Meine Belege", icon: Inbox },
  { href: "/portal/aufgaben", label: "Meine Aufgaben", icon: ListChecks },
  { href: "/portal/nachrichten", label: "Nachrichten", icon: Mail },
  { href: "/portal/freigaben", label: "Freigaben", icon: CheckCheck },
  { href: "/portal/datenschutz", label: "Datenschutz", icon: ShieldCheck },
];

function Shell({ children }: { children: React.ReactNode }) {
  const me = useSession();
  return (
    <StaffShell
      title={me.client_name || "Mandantenportal"}
      home="/portal"
      items={items}
      profileHref="/portal/profil"
    >
      {children}
    </StaffShell>
  );
}

export default function PortalLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <SessionGate
      area="portal"
      fallback={<LoadingState className="mx-auto max-w-5xl p-8" />}
    >
      <Shell>{children}</Shell>
    </SessionGate>
  );
}
