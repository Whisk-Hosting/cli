import { eq } from "drizzle-orm";
import { asSystem, notes } from "./db.js";
import { inngest } from "./whisk.js";

export const noteAdded = inngest.createFunction(
  { id: "note-added", triggers: [{ event: "note.added" }], retries: 3 },
  async ({ event, step }) => {
    const id = Number((event.data as { note_id?: unknown }).note_id);
    const words = await step.run("count-words", async () => {
      const [note] = await asSystem((tx) => tx.select({ body: notes.body }).from(notes).where(eq(notes.id, id)));
      return note ? note.body.split(/\s+/).filter(Boolean).length : null;
    });
    if (words === null) return { note_id: id, found: false };
    await step.run("save-count", () => asSystem((tx) => tx.update(notes).set({ words }).where(eq(notes.id, id))));
    return { note_id: id, words };
  },
);

export const functions = [noteAdded];
