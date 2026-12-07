"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ArrowRight } from "lucide-react";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useState } from "react";
import { errorMessage, Field, SubmitButton } from "@/components/app/form";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { useI18n } from "@/lib/i18n";
import { DEMO_ROLES, useDemoLogin } from "@/lib/demo";
import { homeFor, meQueryKey, type Me } from "@/lib/session";

function LoginForm() {
  const router = useRouter();
  const params = useSearchParams();
  const qc = useQueryClient();
  const { t } = useI18n();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);
  const demo = useDemoLogin();

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setPending(true);
    try {
      const me = await api<Me>("/auth/login", {
        method: "POST",
        body: { email: email.trim(), password },
      });
      qc.setQueryData(meQueryKey, me);
      const next = params.get("weiter");
      router.replace(
        next && next.startsWith("/") && !next.startsWith("//")
          ? next
          : homeFor(me),
      );
    } catch (err) {
      setError(errorMessage(err));
      setPending(false);
    }
  }

  return (
    <div className="mx-auto grid max-w-6xl gap-10 px-4 py-10 lg:grid-cols-[1fr_1.1fr] lg:py-16">
      <section className="rounded-2xl border bg-card p-6 shadow-[var(--shadow-card)] sm:p-8">
        <h1 className="text-2xl font-semibold tracking-tight">
          {t("Anmelden")}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Für Mitarbeitende der Kanzlei und Mandanten mit Portalzugang.
        </p>
        <form onSubmit={submit} className="mt-6 space-y-4" noValidate>
          <Field label={t("E-Mail")} htmlFor="email" required>
            <Input
              id="email"
              type="email"
              autoComplete="username"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </Field>
          <Field label={t("Passwort")} htmlFor="password" required>
            <Input
              id="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
          </Field>
          {error && (
            <p
              role="alert"
              className="rounded-xl bg-destructive-soft px-3 py-2 text-sm text-destructive"
            >
              {error}
            </p>
          )}
          <SubmitButton
            pending={pending}
            className="w-full"
            disabled={!email || !password}
          >
            {t("Anmelden")}
          </SubmitButton>
        </form>
        <p className="mt-6 text-xs text-muted-foreground">
          Nach fünf Fehlversuchen wird das Konto für 15 Minuten gesperrt.
          Sitzungen laufen über sichere, HttpOnly-Cookies.
        </p>
      </section>

      <section aria-labelledby="demo-h">
        <h2 id="demo-h" className="text-lg font-semibold">
          {t("Demo ansehen")}
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Ein Klick meldet Sie mit einem schreibgeschützten Demo-Konto an. Alle
          Daten sind erfunden und werden jede Nacht zurückgesetzt.
        </p>
        <ul className="mt-4 grid gap-3 sm:grid-cols-2">
          {DEMO_ROLES.map((r) => (
            <li key={r.role}>
              <button
                type="button"
                onClick={() => demo.demoLogin(r.role)}
                disabled={!!demo.busy}
                className="group flex h-full w-full flex-col rounded-2xl border bg-card p-4 text-left shadow-[var(--shadow-card)] transition-colors hover:border-primary/40 disabled:opacity-60"
              >
                <span className="flex items-center gap-3">
                  <span className="grid size-9 place-items-center rounded-xl bg-primary-soft text-primary">
                    <r.icon className="size-4" aria-hidden />
                  </span>
                  <span className="font-medium">{r.label}</span>
                  <ArrowRight
                    className="ml-auto size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5"
                    aria-hidden
                  />
                </span>
                <span className="mt-2 text-xs text-muted-foreground">
                  {r.who}
                </span>
                <span className="mt-1 text-sm">
                  {demo.busy === r.role ? "Anmeldung läuft …" : r.text}
                </span>
              </button>
            </li>
          ))}
        </ul>
        {demo.error && (
          <p
            role="alert"
            className="mt-3 rounded-xl bg-destructive-soft px-3 py-2 text-sm text-destructive"
          >
            {demo.error}
          </p>
        )}
      </section>
    </div>
  );
}

export default function LoginPage() {
  return (
    <Suspense>
      <LoginForm />
    </Suspense>
  );
}
