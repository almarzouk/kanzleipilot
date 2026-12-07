import { Brand, LegalLinks } from "@/components/app/brand";

export default function PublicLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="flex min-h-[calc(100dvh-var(--banner-h))] flex-col">
      <header className="border-b bg-card">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4">
          <Brand href="/" />
          <a
            href="/login"
            className="rounded-xl border px-3 py-1.5 text-sm font-medium hover:bg-accent"
          >
            Anmelden
          </a>
        </div>
      </header>
      <main id="inhalt" className="flex-1">
        {children}
      </main>
      <footer className="border-t bg-card">
        <div className="mx-auto flex max-w-6xl flex-col gap-2 px-4 py-6 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-xs text-muted-foreground">
            © 2026 Lindner &amp; Partner Steuerberater mbB (fiktive Kanzlei) ·
            Portfolio-Demo, keine echten Daten
          </p>
          <LegalLinks />
        </div>
      </footer>
    </div>
  );
}
