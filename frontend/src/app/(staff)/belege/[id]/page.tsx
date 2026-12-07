"use client";

import { use } from "react";
import { DocumentDetailView } from "@/components/documents/detail";

export default function DocumentPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  return <DocumentDetailView id={id} base="/belege" />;
}
