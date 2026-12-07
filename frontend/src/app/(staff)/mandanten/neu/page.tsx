"use client";

import { useRouter } from "next/navigation";
import { useAction } from "@/components/app/form";
import { PageHeader } from "@/components/app/page";
import { ForbiddenState } from "@/components/app/states";
import {
  ClientForm,
  emptyClient,
  type ClientInput,
} from "@/components/clients/client-form";
import { api, type S } from "@/lib/api";
import { useCan } from "@/lib/session";

export default function NewClient() {
  const router = useRouter();
  const can = useCan();
  const create = useAction(
    (v: ClientInput) =>
      api<S<"Client">>("/clients", { method: "POST", body: v }),
    {
      success: "Mandant angelegt.",
      invalidate: [["clients"]],
      onSuccess: (c) => router.push(`/mandanten/${c.id}`),
    },
  );
  if (!can("clients.write")) return <ForbiddenState />;
  return (
    <div className="mx-auto max-w-4xl">
      <PageHeader
        title="Neuer Mandant"
        back={{ href: "/mandanten", label: "Mandanten" }}
        description="Fristen für das laufende Jahr werden danach im Mandanten erzeugt."
      />
      <ClientForm
        initial={emptyClient}
        onSubmit={(v) => create.mutate(v)}
        pending={create.isPending}
        error={create.error}
        submitLabel="Mandant anlegen"
      />
    </div>
  );
}
