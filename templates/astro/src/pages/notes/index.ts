import type { APIRoute } from "astro";
import { desc, eq } from "drizzle-orm";
import { dbFor, notes } from "../../db.js";
import { enqueue, identity, log, scopeFor } from "../../whisk.js";

const who = (req: Request) => identity((n) => req.headers.get(n) ?? undefined);

export const GET: APIRoute = async ({ request: req }) => {
  const id = who(req);
  const scope = scopeFor(id);
  if (scope.kind === "none") return Response.json([]);
  const mine = scope.kind === "owner" ? eq(notes.authorId, scope.ownerId) : undefined;
  return Response.json(await dbFor(id, (tx) => tx.select().from(notes).where(mine).orderBy(desc(notes.id)).limit(100)));
};

export const POST: APIRoute = async ({ request: req }) => {
  const id = who(req);
  const authorId = id.userId;
  if (!authorId) return Response.json({ error: "a signed-in person is required" }, { status: 403 });
  const text = ((await req.json().catch(() => ({}))) as { body?: string }).body?.trim();
  if (!text) return Response.json({ error: "body is required" }, { status: 400 });
  const [note] = await dbFor(id, (tx) => tx.insert(notes).values({ authorId, authorEmail: id.email ?? "", body: text }).returning());
  if (process.env.WHISK_QUEUE_URL && !(process.env.WHISK_ENV ?? "").startsWith("preview:")) {
    await enqueue("note.added", { note_id: note.id }, `note-${note.id}`).catch((err: unknown) =>
      log.warn({ request_id: id.requestId, note_id: note.id, err: String(err) }, "note.added not sent"),
    );
  }
  return Response.json(note, { status: 201 });
};
