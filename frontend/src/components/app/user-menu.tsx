"use client";

import { Bell, CheckCheck, Languages, LogOut, UserRound } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { api } from "@/lib/api";
import { relative } from "@/lib/format";
import { useI18n } from "@/lib/i18n";
import { ROLE_LABEL } from "@/lib/labels";
import { qk, useNotifications } from "@/lib/queries";
import { fullName, useLogout, useSession } from "@/lib/session";
import { cn } from "@/lib/utils";

export function UserMenu({ profileHref }: { profileHref: string }) {
  const me = useSession();
  const logout = useLogout();
  const { t, locale, setLocale } = useI18n();
  const name = fullName(me);
  const initials =
    `${me.user.first_name[0] ?? ""}${me.user.last_name[0] ?? ""}`.toUpperCase();
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button
          type="button"
          className="flex items-center gap-2 rounded-xl px-1.5 py-1 text-left hover:bg-accent"
          aria-label={`Benutzermenü ${name}`}
        >
          <span className="grid size-8 place-items-center rounded-full bg-primary text-xs font-semibold text-primary-foreground">
            {initials}
          </span>
          <span className="hidden leading-tight lg:block">
            <span className="block max-w-44 truncate text-sm font-medium">
              {name}
            </span>
            <span className="block max-w-44 truncate text-xs text-muted-foreground">
              {me.user.role === "mandant"
                ? me.client_name
                : ROLE_LABEL[me.user.role]}
            </span>
          </span>
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-64">
        <DropdownMenuLabel>
          <span className="block truncate">{name}</span>
          <span className="block truncate text-xs font-normal text-muted-foreground">
            {me.user.email}
          </span>
          <span className="block truncate text-xs font-normal text-muted-foreground">
            {me.client_name || me.firm_name}
          </span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link href={profileHref}>
            <UserRound /> {t("Mein Profil")}
          </Link>
        </DropdownMenuItem>
        <DropdownMenuItem
          onSelect={() => setLocale(locale === "de" ? "en" : "de")}
        >
          <Languages /> {t("Sprache")}:{" "}
          {locale === "de" ? "Deutsch → English" : "English → Deutsch"}
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => logout()}>
          <LogOut /> {t("Abmelden")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function NotificationBell() {
  const n = useNotifications();
  const qc = useQueryClient();
  const router = useRouter();
  const { t } = useI18n();
  const all = n.data ?? [];
  const unread = all.filter((i) => !i.read_at).length;
  const items = all.slice(0, 8);
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          className="relative"
          aria-label={`${t("Benachrichtigungen")}, ${unread} ungelesen`}
        >
          <Bell />
          {unread > 0 && (
            <span className="absolute top-1.5 right-1.5 grid min-w-4 place-items-center rounded-full bg-promo px-1 text-[10px] font-semibold text-white">
              {unread > 9 ? "9+" : unread}
            </span>
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-80 p-0">
        <div className="flex items-center justify-between border-b px-4 py-3">
          <p className="text-sm font-semibold">{t("Benachrichtigungen")}</p>
          {unread > 0 && (
            <button
              type="button"
              className="flex items-center gap-1 text-xs text-primary hover:underline"
              onClick={async () => {
                await api("/notifications/read-all", { method: "POST" }).catch(
                  () => undefined,
                );
                qc.invalidateQueries({ queryKey: qk.notifications });
              }}
            >
              <CheckCheck className="size-3.5" aria-hidden />{" "}
              {t("Alle gelesen")}
            </button>
          )}
        </div>
        {items.length === 0 ? (
          <p className="px-4 py-8 text-center text-sm text-muted-foreground">
            {t("Keine Benachrichtigungen")}
          </p>
        ) : (
          <ul className="max-h-96 divide-y overflow-y-auto scrollbar-thin">
            {items.map((i) => (
              <li key={i.id}>
                <button
                  type="button"
                  className="flex w-full gap-3 px-4 py-3 text-left hover:bg-accent"
                  onClick={async () => {
                    if (!i.read_at)
                      api(`/notifications/${i.id}/read`, {
                        method: "POST",
                      }).catch(() => undefined);
                    qc.invalidateQueries({ queryKey: qk.notifications });
                    if (i.link) router.push(i.link);
                  }}
                >
                  <span
                    className={cn(
                      "mt-1.5 size-2 shrink-0 rounded-full",
                      i.read_at ? "bg-transparent" : "bg-primary",
                    )}
                    aria-hidden
                  />
                  <span className="min-w-0">
                    <span className="block text-sm font-medium">{i.title}</span>
                    {i.body && (
                      <span className="block truncate text-xs text-muted-foreground">
                        {i.body}
                      </span>
                    )}
                    <span className="block text-xs text-muted-foreground">
                      {relative(i.created_at)}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </PopoverContent>
    </Popover>
  );
}
