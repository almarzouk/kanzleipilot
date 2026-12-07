import { request, type FullConfig } from "@playwright/test";
import { mkdirSync } from "node:fs";
import { ROLES, stateFile } from "./helpers";

/** Meldet jede Demo-Rolle einmal an und speichert die Cookies, damit Tests das Login-Limit nicht ausreizen. */
export default async function globalSetup(config: FullConfig) {
  const baseURL = config.projects[0]!.use.baseURL!;
  mkdirSync("e2e/.auth", { recursive: true });
  for (const role of ROLES) {
    const ctx = await request.newContext({ baseURL });
    const res = await ctx.post("/api/v1/auth/demo", { data: { role }, headers: { origin: new URL(baseURL).origin } });
    if (!res.ok()) throw new Error(`Demo-Anmeldung ${role}: ${res.status()}`);
    await ctx.storageState({ path: stateFile(role) });
    await ctx.dispose();
  }
}
