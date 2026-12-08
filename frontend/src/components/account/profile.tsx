"use client";

import { useState } from "react";
import {
  Field,
  SubmitButton,
  selectClass,
  useAction,
} from "@/components/app/form";
import { KeyValues, PageHeader, Panel, ToneBadge } from "@/components/app/page";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { fmtDateTime } from "@/lib/format";
import { useI18n, type Locale } from "@/lib/i18n";
import { ROLE_LABEL } from "@/lib/labels";
import { meQueryKey, useSession } from "@/lib/session";

export function ProfileView() {
  const me = useSession();
  const u = me.user;
  const { setLocale } = useI18n();
  const [v, setV] = useState({
    first_name: u.first_name,
    last_name: u.last_name,
    phone: u.phone,
    locale: (u.locale || "de") as Locale,
  });
  const [pw, setPw] = useState({ current: "", next: "", repeat: "" });
  const save = useAction(() => api("/auth/me", { method: "PATCH", body: v }), {
    success: "Profil gespeichert.",
    invalidate: [meQueryKey],
    onSuccess: () => setLocale(v.locale),
  });
  const change = useAction(
    () =>
      api("/auth/password", {
        method: "POST",
        body: { current: pw.current, new: pw.next },
      }),
    {
      success: "Passwort geändert. Andere Sitzungen wurden abgemeldet.",
      onSuccess: () => setPw({ current: "", next: "", repeat: "" }),
    },
  );
  return (
    <div className="mx-auto max-w-4xl">
      <PageHeader
        title="Mein Profil"
        meta={
          <>
            {u.is_demo && (
              <ToneBadge tone="promo">Demo-Konto, schreibgeschützt</ToneBadge>
            )}
          </>
        }
      />
      <div className="grid grid-cols-1 gap-6 [&>*]:min-w-0 lg:grid-cols-[1.4fr_1fr]">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate();
          }}
        >
          <Panel title="Persönliche Angaben">
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Vorname" htmlFor="p-f">
                <Input
                  id="p-f"
                  autoComplete="given-name"
                  value={v.first_name}
                  onChange={(e) => setV({ ...v, first_name: e.target.value })}
                />
              </Field>
              <Field label="Nachname" htmlFor="p-l">
                <Input
                  id="p-l"
                  autoComplete="family-name"
                  value={v.last_name}
                  onChange={(e) => setV({ ...v, last_name: e.target.value })}
                />
              </Field>
              <Field label="Telefon" htmlFor="p-p">
                <Input
                  id="p-p"
                  autoComplete="tel"
                  value={v.phone}
                  onChange={(e) => setV({ ...v, phone: e.target.value })}
                />
              </Field>
              <Field label="Sprache / Language" htmlFor="p-loc">
                <select
                  id="p-loc"
                  className={selectClass}
                  value={v.locale}
                  onChange={(e) =>
                    setV({ ...v, locale: e.target.value as Locale })
                  }
                >
                  <option value="de">Deutsch</option>
                  <option value="en">English</option>
                </select>
              </Field>
            </div>
            <div className="mt-5 flex justify-end">
              <SubmitButton pending={save.isPending}>Speichern</SubmitButton>
            </div>
          </Panel>
        </form>
        <div className="space-y-6">
          <Panel title="Konto">
            <KeyValues
              className="sm:grid-cols-1"
              items={[
                ["E-Mail", u.email],
                ["Rolle", ROLE_LABEL[u.role] ?? u.role],
                [
                  me.client_name ? "Mandant" : "Kanzlei",
                  me.client_name || me.firm_name,
                ],
                ["Letzte Anmeldung", fmtDateTime(u.last_login_at)],
              ]}
            />
          </Panel>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              change.mutate();
            }}
          >
            <Panel title="Passwort ändern">
              <div className="space-y-3">
                <Field label="Aktuelles Passwort" htmlFor="pw-c">
                  <Input
                    id="pw-c"
                    type="password"
                    autoComplete="current-password"
                    value={pw.current}
                    onChange={(e) => setPw({ ...pw, current: e.target.value })}
                  />
                </Field>
                <Field
                  label="Neues Passwort"
                  htmlFor="pw-n"
                  hint="Mindestens 10 Zeichen"
                >
                  <Input
                    id="pw-n"
                    type="password"
                    autoComplete="new-password"
                    value={pw.next}
                    onChange={(e) => setPw({ ...pw, next: e.target.value })}
                  />
                </Field>
                <Field
                  label="Wiederholen"
                  htmlFor="pw-r"
                  error={
                    pw.repeat && pw.repeat !== pw.next
                      ? "Die Passwörter stimmen nicht überein."
                      : undefined
                  }
                >
                  <Input
                    id="pw-r"
                    type="password"
                    autoComplete="new-password"
                    value={pw.repeat}
                    onChange={(e) => setPw({ ...pw, repeat: e.target.value })}
                  />
                </Field>
              </div>
              <div className="mt-5 flex justify-end">
                <SubmitButton
                  pending={change.isPending}
                  disabled={
                    !pw.current || pw.next.length < 10 || pw.next !== pw.repeat
                  }
                >
                  Passwort ändern
                </SubmitButton>
              </div>
            </Panel>
          </form>
        </div>
      </div>
    </div>
  );
}
