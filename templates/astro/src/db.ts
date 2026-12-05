import { sql as q } from "drizzle-orm";
import { drizzle } from "drizzle-orm/postgres-js";
import postgres from "postgres";
import { notes } from "./schema.js";
import { env, type Identity, traceQueries } from "./whisk.js";

export { notes };

export const sql = traceQueries(postgres(env("DATABASE_URL", "postgres://build.invalid/none"), { prepare: false, max: 5 }));
export const db = drizzle(sql, { schema: { notes } });

export type Tx = Parameters<Parameters<typeof db.transaction>[0]>[0];

export type Caller = { audience: Identity["audience"] | "system"; userId?: string };

export const callerSettings = (c: Caller) => ({ audience: c.audience, userId: c.userId ?? "" });

export const dbFor = <T>(caller: Caller, fn: (tx: Tx) => Promise<T>): Promise<T> =>
  db.transaction(async (tx) => {
    const s = callerSettings(caller);
    await tx.execute(q`select set_config('whisk.audience', ${s.audience}, true), set_config('whisk.user_id', ${s.userId}, true)`);
    return fn(tx);
  });

export const asSystem = <T>(fn: (tx: Tx) => Promise<T>): Promise<T> => dbFor({ audience: "system" }, fn);
