"use client";

import { Menu } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { BrandMark } from "@/components/app/brand";
import { NotificationBell, UserMenu } from "@/components/app/user-menu";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { useI18n } from "@/lib/i18n";
import { cn } from "@/lib/utils";

export interface NavItem {
  href: string;
  label: string;
  icon: React.ComponentType<{ className?: string }>;
  exact?: boolean;
  group?: string;
  badge?: number;
}

function SideNav({
  items,
  onNavigate,
}: {
  items: NavItem[];
  onNavigate?: () => void;
}) {
  const pathname = usePathname();
  const { t } = useI18n();
  let lastGroup: string | undefined;
  return (
    <nav aria-label="Hauptnavigation" className="flex flex-col gap-0.5">
      {items.map((i) => {
        const active = i.exact
          ? pathname === i.href
          : pathname === i.href || pathname.startsWith(i.href + "/");
        const heading = i.group && i.group !== lastGroup ? i.group : null;
        lastGroup = i.group;
        return (
          <div key={i.href}>
            {heading && (
              <p className="mt-4 mb-1 px-3 text-[11px] font-semibold tracking-wider text-sidebar-muted uppercase">
                {t(heading)}
              </p>
            )}
            <Link
              href={i.href}
              onClick={onNavigate}
              aria-current={active ? "page" : undefined}
              className={cn(
                "flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors",
                active
                  ? "bg-sidebar-active font-medium text-white"
                  : "text-sidebar-foreground hover:bg-sidebar-active/60 hover:text-white",
              )}
            >
              <i.icon className="size-4 shrink-0 opacity-80" aria-hidden />
              <span className="flex-1">{t(i.label)}</span>
              {i.badge ? (
                <span className="rounded-full bg-promo px-1.5 text-[10px] font-semibold text-white tabular">
                  {i.badge}
                </span>
              ) : null}
            </Link>
          </div>
        );
      })}
    </nav>
  );
}

function SideBrand({ title, home }: { title: string; home: string }) {
  return (
    <Link href={home} className="flex items-center gap-2.5 px-2">
      <BrandMark className="size-8" />
      <span className="leading-tight">
        <span className="block text-sm font-semibold text-white">
          KanzleiPilot
        </span>
        <span className="block text-xs text-sidebar-muted">{title}</span>
      </span>
    </Link>
  );
}

/** Rahmen für Kanzlei und Portal: dunkle Seitenleiste, mobil als Menü */
export function StaffShell({
  title,
  home,
  items,
  profileHref,
  children,
}: {
  title: string;
  home: string;
  items: NavItem[];
  profileHref: string;
  children: React.ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const { t } = useI18n();
  return (
    <div className="min-h-[calc(100dvh-var(--banner-h))] lg:grid lg:grid-cols-[248px_1fr]">
      <div className="hidden bg-sidebar lg:block">
        <aside className="sticky top-[var(--banner-h)] flex h-[calc(100dvh-var(--banner-h))] flex-col overflow-y-auto px-3 py-5 scrollbar-thin">
          <SideBrand title={title} home={home} />
          <div className="mt-6 flex-1">
            <SideNav items={items} />
          </div>
        </aside>
      </div>
      <div className="min-w-0">
        <header className="sticky top-[var(--banner-h)] z-30 flex h-14 items-center gap-2 border-b bg-background/90 px-4 backdrop-blur lg:px-8">
          <Sheet open={open} onOpenChange={setOpen}>
            <SheetTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="lg:hidden"
                aria-label={t("Menü öffnen")}
              >
                <Menu />
              </Button>
            </SheetTrigger>
            <SheetContent
              side="left"
              className="w-72 border-none bg-sidebar p-4 text-sidebar-foreground"
            >
              <SheetHeader className="p-0">
                <SheetTitle className="sr-only">Navigation</SheetTitle>
                <SideBrand title={title} home={home} />
              </SheetHeader>
              <div className="mt-4 overflow-y-auto">
                <SideNav items={items} onNavigate={() => setOpen(false)} />
              </div>
            </SheetContent>
          </Sheet>
          <span className="font-semibold lg:hidden">{title}</span>
          <div className="ml-auto flex items-center gap-2">
            <NotificationBell />
            <UserMenu profileHref={profileHref} />
          </div>
        </header>
        <main
          id="inhalt"
          className="mx-auto w-full max-w-7xl px-4 py-6 lg:px-8 lg:py-8"
        >
          {children}
        </main>
      </div>
    </div>
  );
}
