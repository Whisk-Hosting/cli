import { integer, pgTable, serial, text, timestamp } from "drizzle-orm/pg-core";

export const notes = pgTable("notes", {
  id: serial("id").primaryKey(),
  authorId: text("author_id").notNull(),
  authorEmail: text("author_email").notNull(),
  body: text("body").notNull(),
  words: integer("words"),
  createdAt: timestamp("created_at", { withTimezone: true }).notNull().defaultNow(),
});
