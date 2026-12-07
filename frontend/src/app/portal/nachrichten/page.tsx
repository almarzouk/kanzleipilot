"use client";

import { Suspense } from "react";
import { PageHeader } from "@/components/app/page";
import { ComposeMessage, MessagesView } from "@/components/messages/messages";

export default function Page() {
  return (
    <Suspense>
      <PageHeader
        title="Nachrichten"
        description="Sichere Nachrichten mit Ihrer Kanzlei. Bitte senden Sie Steuerunterlagen nie per E-Mail."
        actions={<ComposeMessage portal />}
      />
      <MessagesView portal />
    </Suspense>
  );
}
