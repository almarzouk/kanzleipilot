import Link from "next/link";
import { cn } from "@/lib/utils";

export function BrandMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={cn("size-8", className)} aria-hidden>
      <rect width="32" height="32" rx="8" fill="#1f4e8c" />
      <path
        d="M10 8v16M10 16l8-8M12.5 14.5 20 24"
        fill="none"
        stroke="#fff"
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="23" cy="9" r="2.2" fill="#e9c46a" />
    </svg>
  );
}

export function Brand({
  href = "/",
  light,
  compact,
}: {
  href?: string;
  light?: boolean;
  compact?: boolean;
}) {
  return (
    <Link
      href={href}
      className="flex items-center gap-2.5 rounded-lg"
      aria-label="KanzleiPilot Startseite"
    >
      <BrandMark />
      {!compact && (
        <span className="leading-tight">
          <span
            className={cn(
              "block text-[15px] font-semibold tracking-tight",
              light ? "text-white" : "text-foreground",
            )}
          >
            KanzleiPilot
          </span>
          <span
            className={cn(
              "block text-[11px]",
              light ? "text-sidebar-muted" : "text-muted-foreground",
            )}
          >
            Lindner &amp; Partner Steuerberater
          </span>
        </span>
      )}
    </Link>
  );
}

export function LegalLinks({ className }: { className?: string }) {
  return (
    <nav
      className={cn(
        "flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground",
        className,
      )}
      aria-label="Rechtliches"
    >
      <Link href="/impressum" className="hover:text-foreground">
        Impressum
      </Link>
      <Link href="/datenschutz" className="hover:text-foreground">
        Datenschutz
      </Link>
      <Link href="/barrierefreiheit" className="hover:text-foreground">
        Barrierefreiheit
      </Link>
      <Link href="/ki-hinweise" className="hover:text-foreground">
        KI-Hinweise
      </Link>
    </nav>
  );
}

/** Pflichthinweis unter KI-Ausgaben */
export function NoTaxAdvice({ className }: { className?: string }) {
  return (
    <p className={cn("text-xs text-muted-foreground", className)}>
      KI-gestützter Entwurf, keine Steuerberatung. Verbindlich ist erst die
      Prüfung und Freigabe durch die Kanzlei.
    </p>
  );
}
