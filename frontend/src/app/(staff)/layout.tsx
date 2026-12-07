"use client";

import { useQuery } from "@tanstack/react-query";
import {
  Activity,
  BookOpenText,
  Bot,
  Building2,
  CalendarClock,
  CheckCheck,
  ClipboardCheck,
  Clock,
  FileInput,
  FileSpreadsheet,
  FileText,
  Inbox,
  LayoutDashboard,
  ListTodo,
  Mail,
  Receipt,
  ScrollText,
  Users,
} from "lucide-react";
import { LoadingState } from "@/components/app/states";
import { StaffShell, type NavItem } from "@/components/app/staff-shell";
import { api, type S } from "@/lib/api";
import { ROLE_LABEL } from "@/lib/labels";
import { SessionGate, useSession } from "@/lib/session";

const ALL: (NavItem & { cap?: string[] })[] = [
  { href: "/uebersicht", label: "Übersicht", icon: LayoutDashboard },
  {
    href: "/mandanten",
    label: "Mandanten",
    icon: Users,
    cap: ["clients.read"],
  },
  {
    href: "/belege",
    label: "Belege",
    icon: Inbox,
    group: "Buchhaltung",
    cap: ["documents.read"],
  },
  {
    href: "/pruefung",
    label: "Prüfung",
    icon: ClipboardCheck,
    group: "Buchhaltung",
    cap: ["review.decide"],
  },
  {
    href: "/export",
    label: "DATEV-Export",
    icon: FileSpreadsheet,
    group: "Buchhaltung",
    cap: ["datev.export"],
  },
  {
    href: "/bescheide",
    label: "Bescheide",
    icon: ScrollText,
    group: "Buchhaltung",
    cap: ["assessments.manage"],
  },
  {
    href: "/fristen",
    label: "Fristen",
    icon: CalendarClock,
    group: "Arbeit",
    cap: ["deadlines.manage"],
  },
  {
    href: "/aufgaben",
    label: "Aufgaben",
    icon: ListTodo,
    group: "Arbeit",
    cap: ["tasks.manage"],
  },
  {
    href: "/anforderungen",
    label: "Anforderungen",
    icon: FileInput,
    group: "Arbeit",
    cap: ["requests.manage"],
  },
  {
    href: "/zeiten",
    label: "Zeiterfassung",
    icon: Clock,
    group: "Arbeit",
    cap: ["time.track"],
  },
  {
    href: "/schreiben",
    label: "Schreiben",
    icon: FileText,
    group: "Kommunikation",
    cap: ["letters.draft"],
  },
  {
    href: "/nachrichten",
    label: "Nachrichten",
    icon: Mail,
    group: "Kommunikation",
    cap: ["messages.use"],
  },
  {
    href: "/freigaben",
    label: "Freigaben",
    icon: CheckCheck,
    group: "Kommunikation",
    cap: ["approvals.request", "letters.approve"],
  },
  {
    href: "/assistent",
    label: "Assistent",
    icon: Bot,
    group: "Wissen",
    cap: ["assistant.use"],
  },
  {
    href: "/wissen",
    label: "Wissensbasis",
    icon: BookOpenText,
    group: "Wissen",
    cap: ["assistant.use"],
  },
  {
    href: "/honorar",
    label: "Honorar",
    icon: Receipt,
    group: "Verwaltung",
    cap: ["fees.manage"],
  },
  {
    href: "/ki-protokoll",
    label: "KI-Protokoll",
    icon: Activity,
    group: "Verwaltung",
    cap: ["ai_audit.read"],
  },
  {
    href: "/kanzlei",
    label: "Kanzlei",
    icon: Building2,
    group: "Verwaltung",
    cap: ["firm.settings", "users.manage"],
  },
];

function Shell({ children }: { children: React.ReactNode }) {
  const me = useSession();
  const caps = new Set(me.capabilities ?? []);
  const dash = useQuery({
    queryKey: ["dashboard"],
    queryFn: () => api<S<"Dashboard">>("/dashboard"),
    staleTime: 60_000,
  });
  const items = ALL.filter((i) => !i.cap || i.cap.some((c) => caps.has(c))).map(
    (i) =>
      i.href === "/pruefung"
        ? { ...i, badge: dash.data?.counts.open_reviews }
        : i.href === "/nachrichten"
          ? { ...i, badge: dash.data?.counts.unread_messages }
          : i,
  );
  return (
    <StaffShell
      title={`${me.firm_name.split(" ")[0]} · ${ROLE_LABEL[me.user.role]}`}
      home="/uebersicht"
      items={items}
      profileHref="/profil"
    >
      {children}
    </StaffShell>
  );
}

export default function StaffLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <SessionGate
      area="staff"
      fallback={<LoadingState className="mx-auto max-w-5xl p-8" />}
    >
      <Shell>{children}</Shell>
    </SessionGate>
  );
}
