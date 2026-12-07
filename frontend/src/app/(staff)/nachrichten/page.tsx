"use client";

import { Suspense } from "react";
import { PageHeader } from "@/components/app/page";
import { ForbiddenState } from "@/components/app/states";
import { ComposeMessage, MessagesView } from "@/components/messages/messages";
import { useCan } from "@/lib/session";

function Messages() {
  const can = useCan();
  if (!can("messages.use")) return <ForbiddenState />;
  return (
    <>
      <PageHeader
        title="Nachrichten"
        description="Sichere Kommunikation mit Mandanten über das Portal statt per unverschlüsselter E-Mail."
        actions={<ComposeMessage />}
      />
      <MessagesView />
    </>
  );
}

export default function Page() {
  return (
    <Suspense>
      <Messages />
    </Suspense>
  );
}
