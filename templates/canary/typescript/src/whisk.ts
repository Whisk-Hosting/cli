import { SpanKind, SpanStatusCode, trace } from "@opentelemetry/api";
import { OTLPTraceExporter } from "@opentelemetry/exporter-trace-otlp-proto";
import { UndiciInstrumentation } from "@opentelemetry/instrumentation-undici";
import { defaultResource, detectResources, envDetector } from "@opentelemetry/resources";
import { BatchSpanProcessor, NodeTracerProvider } from "@opentelemetry/sdk-trace-node";
import type { Context } from "hono";
import { Inngest, type GetStepTools } from "inngest";
import { createHmac, timingSafeEqual } from "node:crypto";
import pino from "pino";

export const env = (name: string, fallback?: string): string => {
  const v = process.env[name] ?? fallback;
  if (v === undefined) throw new Error(`${name} is not set`);
  return v;
};

export const log = pino({ level: process.env.LOG_LEVEL ?? "info", base: { app: process.env.WHISK_APP_NAME } });

export const tracing = process.env.OTEL_EXPORTER_OTLP_TRACES_ENDPOINT
  ? new NodeTracerProvider({ resource: defaultResource().merge(detectResources({ detectors: [envDetector] })), spanProcessors: [new BatchSpanProcessor(new OTLPTraceExporter())] })
  : undefined;
if (tracing) {
  tracing.register();
  new UndiciInstrumentation();
}

export const flushSpans = async (): Promise<void> => {
  if (!tracing) return;
  let late: NodeJS.Timeout | undefined;
  try {
    await Promise.race([tracing.shutdown(), new Promise((_, fail) => { late = setTimeout(() => fail(new Error("not sent within 2 seconds")), 2000); })]);
  } catch (err) {
    log.warn({ err: err instanceof Error ? err.message : String(err) }, "spans not sent before the stop");
  } finally {
    clearTimeout(late);
  }
};

type Query = { then: (ok?: (v: unknown) => unknown, fail?: (e: unknown) => unknown) => Promise<unknown> };

export const traceQueries = <T extends { unsafe: (...args: never[]) => unknown }>(sql: T): T => {
  if (!tracing) return sql;
  const unsafe = sql.unsafe.bind(sql) as (query: string, ...rest: unknown[]) => Query;
  const traced = (query: string, ...rest: unknown[]) => {
    const q = unsafe(query, ...rest);
    const run = q.then.bind(q);
    const name = query.trimStart().split(/\s/, 1)[0].toUpperCase();
    q.then = (ok, fail) => trace.getTracer("whisk").startActiveSpan(name, { kind: SpanKind.CLIENT, attributes: { "db.system.name": "postgresql", "db.query.text": query } }, (span) =>
      run((v) => { span.end(); return v; }, (e) => { span.recordException(e as Error); span.setStatus({ code: SpanStatusCode.ERROR }); span.end(); throw e; }).then(ok, fail));
    return q;
  };
  return Object.assign(sql, { unsafe: traced });
};

export type Identity = {
  audience: "anonymous" | "team" | "customer" | "service";
  userId?: string;
  email?: string;
  name?: string;
  org?: string;
  groups: string[];
  roles: string[];
  requestId: string;
  agent?: { id: string; name: string };
};

const list = (v: string | undefined) => (v ?? "").split(",").filter(Boolean);

export const identity = (h: (name: string) => string | undefined): Identity => ({
  audience: (h("x-whisk-audience") as Identity["audience"]) ?? "anonymous",
  userId: h("x-whisk-user-id"),
  email: h("x-whisk-email"),
  name: h("x-whisk-name"),
  org: h("x-whisk-org"),
  groups: list(h("x-whisk-groups")),
  roles: list(h("x-whisk-roles")),
  requestId: h("x-whisk-request-id") ?? "",
  ...(h("x-whisk-agent") ? { agent: { id: h("x-whisk-agent-id") ?? "", name: h("x-whisk-agent")! } } : {}),
});

export const hasRole = (id: Identity, ...roles: string[]) => roles.some((r) => id.roles.includes(r));

export type Scope = { kind: "all" } | { kind: "owner"; ownerId: string } | { kind: "none" };

export const scopeFor = (id: Identity): Scope => {
  if (!id.userId) return { kind: "none" };
  if (id.audience === "team") return { kind: "all" };
  if (id.audience === "customer") return { kind: "owner", ownerId: id.userId };
  return { kind: "none" };
};

export const inScope = (scope: Scope, ownerId: string) =>
  scope.kind === "all" || (scope.kind === "owner" && ownerId !== "" && scope.ownerId === ownerId);

export const canSee = (id: Identity, ownerId: string) => inScope(scopeFor(id), ownerId);

export const canChange = (id: Identity, ownerId: string) =>
  canSee(id, ownerId) && (id.audience !== "team" || ownerId === id.userId || hasRole(id, "owner", "admin"));

export const inngest = new Inngest({
  id: env("WHISK_APP_NAME", "whisk-typescript"),
  eventKey: process.env.WHISK_INNGEST_EVENT_KEY,
  signingKey: process.env.WHISK_INNGEST_SIGNING_KEY,
  baseUrl: process.env.WHISK_INNGEST_URL,
  isDev: process.env.WHISK_DEV === "1",
  logger: log,
});

export type Step = GetStepTools<typeof inngest>;

export type Decision = {
  approval_id: string;
  decision: "approved" | "rejected" | "expired";
  actor?: { user_id: string; email: string; name: string };
  at?: string;
  note?: string;
};

export const approval = async (
  step: Step,
  runId: string,
  name: string,
  req: { to: string; title: string; data?: unknown; timeout?: string },
): Promise<Decision> => {
  const approvalId = `${runId}:${name}`;
  await step.sendEvent(`${name}/request`, {
    name: "whisk/approval.requested",
    data: { approval_id: approvalId, to: req.to, title: req.title, data: req.data ?? null, run_id: runId },
  });
  const decided = await step.waitForEvent(name, {
    event: "whisk/approval.decided",
    if: `async.data.approval_id == "${approvalId}"`,
    timeout: req.timeout ?? "7d",
  });
  return decided ? (decided.data as Decision) : { approval_id: approvalId, decision: "expired" };
};

export const enqueue = async (name: string, data: unknown, dedupeKey?: string): Promise<{ id: string }> => {
  const res = await fetch(env("WHISK_QUEUE_URL"), {
    method: "POST",
    headers: { "content-type": "application/json", authorization: `Bearer ${env("WHISK_SERVICE_TOKEN")}` },
    body: JSON.stringify({ name, data, dedupe_key: dedupeKey }),
  });
  if (!res.ok) throw new Error(`enqueue ${name}: ${res.status} ${await res.text()}`);
  return (await res.json()) as { id: string };
};

export type MediaLinks = { expiresAt: string; links: { id: string; path: string; url?: string }[] };

export const signMedia = async (paths: string[], expiresIn?: number): Promise<MediaLinks> => {
  const url = env("WHISK_QUEUE_URL").replace(/\/events$/, "/uploads/links");
  const res = await fetch(url, {
    method: "POST",
    headers: { "content-type": "application/json", authorization: `Bearer ${env("WHISK_SERVICE_TOKEN")}` },
    body: JSON.stringify({ paths, expires_in: expiresIn }),
    signal: AbortSignal.timeout(10_000),
  });
  if (!res.ok) throw new Error(`signMedia: ${res.status} ${await res.text()}`);
  const out = (await res.json()) as { expires_at: string; links: { id: string; path: string; url?: string }[] };
  return { expiresAt: out.expires_at, links: out.links };
};

const platformUrl = () => env("WHISK_QUEUE_URL").replace(/\/events$/, "");

export class PlatformError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fix: string;
  readonly details: Record<string, unknown>;
  constructor(status: number, code: string, message: string, fix: string, details: Record<string, unknown> = {}) {
    super(message);
    this.name = "PlatformError";
    this.status = status;
    this.code = code;
    this.fix = fix;
    this.details = details;
  }
}

const platformCall = async <T>(method: string, path: string, waitMs: number, body?: unknown): Promise<T> => {
  const res = await fetch(platformUrl() + path, {
    method,
    headers: { "content-type": "application/json", authorization: `Bearer ${env("WHISK_SERVICE_TOKEN")}` },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(waitMs),
  });
  const text = await res.text();
  if (!res.ok) {
    const e = ((): { code?: string; message?: string; fix?: string; details?: Record<string, unknown> } => {
      try { return (JSON.parse(text) as { error?: object }).error ?? {}; } catch { return {}; }
    })();
    if (!e.code) throw new Error(`${method} ${path}: ${res.status} ${text}`);
    throw new PlatformError(res.status, e.code, e.message ?? "", e.fix ?? "", e.details ?? {});
  }
  return (text ? JSON.parse(text) : undefined) as T;
};

export type DNSRecord = { type: string; name: string; value: string };
export type Domain = {
  id: string;
  hostname: string;
  kind: string;
  verified: boolean;
  cert_status: string;
  status: "pending_dns" | "pending_certificate" | "active";
  added_by?: "app" | "team";
  records?: DNSRecord[];
  created_at: string;
};

export const domains = {
  list: async (): Promise<Domain[]> => (await platformCall<{ items: Domain[] }>("GET", "/domains", 15_000)).items,
  add: (hostname: string): Promise<Domain> => platformCall<Domain>("POST", "/domains", 15_000, { hostname }),
  verify: (id: string): Promise<Domain> => platformCall<Domain>("POST", `/domains/${encodeURIComponent(id)}/verify`, 60_000),
  remove: async (id: string): Promise<void> => { await platformCall<void>("DELETE", `/domains/${encodeURIComponent(id)}`, 15_000); },
};

export type Delivery = {
  id: string;
  source: string;
  receivedAt: string;
  body: Uint8Array;
  headers: Record<string, string>;
};

export type RecordFn = (id: string, kind: string, payload: unknown, verified: boolean) => Promise<{ id: string; kind: string; duplicate: boolean }>;

const deliverySignature = (key: Buffer, id: string, receivedAt: string, body: Uint8Array) =>
  "v1=" + createHmac("sha256", key).update(`${id}\n${receivedAt}\n`).update(body).digest("hex");

const constantTimeEqual = (a: string, b: string) => {
  const x = Buffer.from(a);
  const y = Buffer.from(b);
  return x.length === y.length && timingSafeEqual(x, y);
};

export const deliveries = {
  verify: (header: (name: string) => string | undefined, body: Uint8Array): string => {
    const key = Buffer.from(process.env.WHISK_DELIVERY_KEY ?? "", "base64");
    const id = header("x-whisk-webhook-id") ?? "";
    const receivedAt = header("x-whisk-webhook-received-at") ?? "";
    const sig = header("x-whisk-delivery-signature") ?? "";
    if (key.length === 0) return "no_key";
    if (header("x-whisk-service-app")) return "service_app";
    if (!id || !receivedAt || !sig.startsWith("v1=")) return "missing";
    return constantTimeEqual(sig, deliverySignature(key, id, receivedAt, body)) ? "" : "mismatch";
  },
  handle: (record: RecordFn, fn: (delivery: Delivery, c: Context) => Promise<void> | void) => async (c: Context) => {
    const body = new Uint8Array(await c.req.arrayBuffer());
    const why = deliveries.verify((n) => c.req.header(n), body);
    if (why) {
      return c.json({ error: { code: "DELIVERY_UNVERIFIED", message: `This request is not a signed platform delivery (${why}).`, fix: "Only the platform delivers to a webhook handler, signing each delivery under WHISK_DELIVERY_KEY. Send the webhook through the source URL, not to the handler directly." } }, 401);
    }
    const headers = Object.fromEntries([...c.req.raw.headers.entries()].filter(([k]) => k.startsWith("x-whisk-webhook-orig-")).map(([k, v]) => [k.slice("x-whisk-webhook-orig-".length), v]));
    const delivery: Delivery = { id: c.req.header("x-whisk-webhook-id")!, source: c.req.header("x-whisk-webhook-source") ?? "", receivedAt: c.req.header("x-whisk-webhook-received-at")!, body, headers };
    const text = Buffer.from(body).toString("utf8");
    const payload = ((): unknown => { try { return JSON.parse(text); } catch { return { raw: "not json" }; } })();
    const rec = await record(delivery.id, "webhook", { source: delivery.source, payload }, true);
    if (!rec.duplicate) await fn(delivery, c);
    return c.json(rec);
  },
};
