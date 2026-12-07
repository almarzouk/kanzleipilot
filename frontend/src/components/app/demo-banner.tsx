"use client";

import { FlaskConical } from "lucide-react";
import { useI18n } from "@/lib/i18n";

/** Hinweis auf der Demo-Instanz. Wird über NEXT_PUBLIC_DEMO_MODE beim Build eingeschaltet. */
export function DemoBanner() {
  const { t } = useI18n();
  if (process.env.NEXT_PUBLIC_DEMO_MODE !== "true") return null;
  return (
    <div
      role="note"
      data-demo-banner
      className="no-print sticky top-0 z-40 flex h-7 items-center justify-center gap-2 overflow-hidden bg-[#0f1b2d] px-4 text-center text-xs font-medium text-white"
    >
      <FlaskConical className="size-3.5 shrink-0 text-[#e9c46a]" aria-hidden />
      <span>{t("Demo-Umgebung, keine echten Daten")}</span>
      <span className="hidden text-white/60 sm:inline">
        · {t("Demo-Konten sind schreibgeschützt")} · Reset täglich 3:50 Uhr
      </span>
    </div>
  );
}
