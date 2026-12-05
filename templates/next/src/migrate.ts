import { migrate } from "drizzle-orm/postgres-js/migrator";
import { db, sql } from "./db";

await migrate(db, { migrationsFolder: "drizzle" });
await sql.end();
console.log("migrations applied");
